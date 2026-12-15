package main

// Static resolution of provider-local helper functions called from a
// config.ExternalName map: which config.* base constructor the helper wraps,
// which ExternalName fields it overrides, and — for the few helpers that
// assemble an ID from literal arguments — the resulting ID template.

import (
	"go/ast"
	"sort"
	"strings"
)

// baseClasses maps a config.* constructor to the identity class it builds.
var baseClasses = map[string]string{
	"NameAsIdentifier":                        "name",
	"ParameterAsIdentifier":                   "parameter",
	"TemplatedStringAsIdentifier":             "templated",
	"IdentifierFromProvider":                  "provider-generated",
	"FrameworkResourceWithComputedIdentifier": "computed",
}

// helperOverrideFields are the ExternalName fields a helper may assign.
var helperOverrideFields = map[string]bool{
	"GetIDFn":                 true,
	"GetExternalNameFn":       true,
	"SetIdentifierArgumentFn": true,
	"DisableNameInitializer":  true,
	"IdentifierFields":        true,
	"OmittedFields":           true,
	"IsNotFoundDiagnosticFn":  true,
}

// withCallFields maps config.With* option calls to the field they set.
var withCallFields = map[string]string{
	"WithGetIDFn":                  "GetIDFn",
	"WithGetExternalNameFn":        "GetExternalNameFn",
	"WithSetIdentifierArgumentsFn": "SetIdentifierArgumentFn",
}

// analyseHelper walks one helper body once and reports the first config.*
// constructor selector it finds (the base) and the ExternalName fields the
// helper overrides: by assignment, by a config.With* option, or by calling
// another local helper. visited guards helper recursion cycles.
func (pp *providerParse) analyseHelper(name string, visited map[string]bool) (string, []string, bool) {
	fd, ok := pp.helperFns[name]
	if !ok || fd.Body == nil || visited[name] {
		return "", nil, false
	}
	visited[name] = true
	return pp.analyseBody(fd.Body, visited)
}

// analyseBody is analyseHelper for a function body (a declared helper or an
// immediately-invoked function literal).
func (pp *providerParse) analyseBody(body *ast.BlockStmt, visited map[string]bool) (string, []string, bool) {
	base := ""
	overrides := map[string]bool{}
	var recurse []string
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.KeyValueExpr:
			// config.ExternalName{GetIDFn: ...} struct literal.
			if id, ok := n.Key.(*ast.Ident); ok && helperOverrideFields[id.Name] {
				overrides[id.Name] = true
			}
		case *ast.SelectorExpr:
			if base == "" {
				if pkg, ok := n.X.(*ast.Ident); ok && pkg.Name == "config" && baseClasses[n.Sel.Name] != "" {
					base = n.Sel.Name
				}
			}
		case *ast.AssignStmt:
			if len(n.Lhs) != 1 {
				return true
			}
			lhs, ok := n.Lhs[0].(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if id, ok := lhs.X.(*ast.Ident); ok && id.Name != "config" && helperOverrideFields[lhs.Sel.Name] {
				overrides[lhs.Sel.Name] = true
			}
		case *ast.CallExpr:
			if sel, ok := n.Fun.(*ast.SelectorExpr); ok {
				if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "config" {
					if field, ok := withCallFields[sel.Sel.Name]; ok {
						overrides[field] = true
					}
				}
				return true
			}
			if id, ok := n.Fun.(*ast.Ident); ok {
				if _, ok := pp.helperFns[id.Name]; ok {
					recurse = append(recurse, id.Name)
				}
			}
		}
		return true
	})
	for _, sub := range recurse {
		subBase, subOverrides, ok := pp.analyseHelper(sub, visited)
		if !ok {
			continue
		}
		for _, f := range subOverrides {
			overrides[f] = true
		}
		if base == "" {
			base = subBase
		}
	}
	if base == "" && len(overrides) == 0 {
		return "", nil, false
	}
	fields := make([]string, 0, len(overrides))
	for f := range overrides {
		fields = append(fields, f)
	}
	sort.Strings(fields)
	return base, fields, true
}

// resolveHelper statically resolves a local helper call: the base constructor,
// the overridden ExternalName fields, and — for the four helpers that build a
// literal ID template — the rewritten template and parameter name. A helper
// with no overrides whose base is name or provider-generated is promoted to
// that class; everything else stays custom with a baseClass.
func (pp *providerParse) resolveHelper(name string, callArgs []ast.Expr) (class, bool) {
	base, overrides, ok := pp.analyseHelper(name, map[string]bool{})
	if !ok {
		return class{}, false
	}
	return pp.helperClass(name, callArgs, base, overrides), true
}

// resolveFuncLit resolves an immediately-invoked func() config.ExternalName {...}().
func (pp *providerParse) resolveFuncLit(lit *ast.FuncLit) (class, bool) {
	base, overrides, ok := pp.analyseBody(lit.Body, map[string]bool{})
	if !ok {
		return class{}, false
	}
	return pp.helperClass("(anonymous function)", nil, base, overrides), true
}

func (pp *providerParse) helperClass(name string, callArgs []ast.Expr, base string, overrides []string) class {
	c := class{
		upstreamFunc: name,
		upstreamArgs: argTexts(pp.fset, callArgs),
		baseClass:    baseClasses[base],
		overrides:    overrides,
	}
	c.idTemplate, c.externalNameIs, c.rawTemplate = pp.literalTemplate(name, callArgs)
	if name == "FormattedIdentifierUserDefinedNameLast" {
		// GetIDFn puts the external name in the last ID component, so the
		// annotation does take effect whatever the rest of the ID is.
		c.pinnable = true
	}
	if name == "frameworkParameterAsIdentifier" && len(callArgs) == 1 {
		// The external name is written into base[param] and read back from
		// tfState[param]: the parameter is the identity, and pinning it works.
		if p, ok := literalString(callArgs[0]); ok {
			c.identity, c.externalNameIs = "parameter", p
			c.pinnable, c.wedgeRisk = true, "low"
			c.baseClass = ""
			return c
		}
	}
	if identityPreserved(overrides) && (c.baseClass == "name" || c.baseClass == "provider-generated") {
		// No overrides: the helper only picks the base class.
		if c.baseClass == "name" {
			c.identity, c.externalNameIs = "name", "name"
			c.pinnable, c.wedgeRisk = true, "low"
		} else {
			c.identity, c.externalNameIs = "provider-generated", "cloud-generated ID"
			c.pinnable, c.wedgeRisk, c.wedgeReason = false, "high", wedgeReasonProvider
		}
		c.baseClass = ""
		c.idTemplate = ""
		return c
	}
	c.identity = "custom"
	c.wedgeRisk = "medium"
	return c
}

// identityPreserved reports whether the overrides leave the identity class
// alone: none at all, or only the not-found diagnostic hook.
func identityPreserved(overrides []string) bool {
	return len(overrides) == 0 || (len(overrides) == 1 && overrides[0] == "IsNotFoundDiagnosticFn")
}

// literalTemplate builds the ID template (and, for
// FormattedIdentifierUserDefinedNameLast, the parameter name) for the helpers
// that assemble one from literal arguments, plus the raw template text when
// there is one. It returns ("", "", "") for every other helper or when an
// argument is not a string literal.
func (pp *providerParse) literalTemplate(name string, args []ast.Expr) (string, string, string) {
	lit := func(i int) (string, bool) {
		if i < 0 || i >= len(args) {
			return "", false
		}
		return literalString(args[i])
	}
	// joinKeys wraps each part in braces. A key literally named "name" is a
	// parameter here, not the external name, so it is spelled {param.name}.
	joinKeys := func(parts []string, sep string) string {
		for i := range parts {
			if parts[i] == "name" {
				parts[i] = "{param.name}"
				continue
			}
			parts[i] = "{" + parts[i] + "}"
		}
		return strings.Join(parts, sep)
	}
	switch name {
	case "FormattedIdentifierFromProvider":
		sep, ok := lit(0)
		if !ok {
			return "", "", ""
		}
		keys := make([]string, 0, len(args)-1)
		for i := 1; i < len(args); i++ {
			k, ok := lit(i)
			if !ok {
				return "", "", ""
			}
			keys = append(keys, k)
		}
		return joinKeys(keys, sep), "", ""
	case "FormattedIdentifierUserDefinedNameLast":
		param, ok := lit(0)
		if !ok {
			return "", "", ""
		}
		sep, ok := lit(1)
		if !ok {
			return "", "", ""
		}
		keys := make([]string, 0, len(args)-2)
		for i := 2; i < len(args); i++ {
			k, ok := lit(i)
			if !ok {
				return "", "", ""
			}
			keys = append(keys, k)
		}
		// GetIDFn ends the ID with the external name, so the last component is
		// the annotation and not a parameter that happens to be called "name".
		tmpl := joinKeys(keys, sep)
		if tmpl != "" {
			tmpl += sep
		}
		return tmpl + "{name}", param, ""
	case "TemplatedStringAsProviderDefinedIdentifier", "TemplatedStringAsIdentifierWithNoName":
		tmpl, ok := lit(0)
		if !ok {
			return "", "", ""
		}
		return rewriteTemplate(tmpl), "", tmpl
	}
	return "", "", ""
}
