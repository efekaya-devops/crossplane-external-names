// altai generates a dataset of Crossplane identity rules from the upstream
// upjet provider source trees (.upstream/provider-upjet-<cloud>).
//
// It parses the config/externalname*.go files of each provider with go/ast,
// classifies every entry's external-name configuration into an identity class,
// and writes one JSON document per provider. Standard library only.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// krRef is a Kubernetes reference to a generated resource kind.
type krRef struct {
	Group    string   `json:"group"`
	Kind     string   `json:"kind"`
	Versions []string `json:"versions"`
}

// Record is one identity rule, one per Terraform resource type.
type Record struct {
	Provider          string   `json:"provider"`
	ProviderVersion   string   `json:"providerVersion"`
	TerraformType     string   `json:"terraformType"`
	UpstreamFunc      string   `json:"upstreamFunc"`
	UpstreamArgs      []string `json:"upstreamArgs"`
	Identity          string   `json:"identity"`
	ExternalNameIs    string   `json:"externalNameIs"`
	IDTemplate        string   `json:"idTemplate"`
	Pinnable          bool     `json:"pinnable"`
	WedgeRisk         string   `json:"wedgeRisk"`
	WedgeReason       string   `json:"wedgeReason"`
	Tested            bool     `json:"tested"`
	CloudResourceType string   `json:"cloudResourceType"`
	Cluster           *krRef   `json:"cluster,omitempty"`
	Namespaced        *krRef   `json:"namespaced,omitempty"`
}

// providers in fixed order.
var providers = []struct {
	short  string
	dir    string
	prefix string
}{
	{"azure", "provider-upjet-azure", "azurerm"},
	{"aws", "provider-upjet-aws", "aws"},
	{"gcp", "provider-upjet-gcp", "google"},
}

const wedgeReasonProvider = "the cloud assigns the ID; if the provider loses it the resource wedges and must be looked up in the cloud"

// parseVersions converts the -versions flag value into a short->version map.
func parseVersions(s string) (map[string]string, error) {
	out := map[string]string{}
	for _, pair := range strings.Split(s, ",") {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		kv := strings.SplitN(pair, "=", 2)
		if len(kv) != 2 || strings.TrimSpace(kv[0]) == "" || strings.TrimSpace(kv[1]) == "" {
			return nil, fmt.Errorf("bad -versions pair %q, want key=value", pair)
		}
		out[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// upstream parsing
// ---------------------------------------------------------------------------

// extEntry is one entry of a config.ExternalName map.
type extEntry struct {
	tfType string
	value  ast.Expr
	// inNotTested records whether the key also appears in externalnamenottested.go.
	inNotTested bool
}

// providerParse holds everything discovered from one provider tree.
type providerParse struct {
	fset    *token.FileSet
	entries []extEntry
	// helperFns maps a local function name to its declaration, so helper
	// values can be resolved to the config.* constructor they return.
	helperFns map[string]*ast.FuncDecl
}

// scanProvider walks <upstream>/<dir> and finds every package-level
// map[string]config.ExternalName composite literal in the config directory.
func scanProvider(upstreamRoot, dir string) (*providerParse, error) {
	cfgDir := filepath.Join(upstreamRoot, dir, "config")
	if _, err := os.Stat(cfgDir); err != nil {
		return nil, fmt.Errorf("no config directory: %w", err)
	}
	pp := &providerParse{
		fset:      token.NewFileSet(),
		helperFns: map[string]*ast.FuncDecl{},
	}

	seen := map[string]bool{} // keys already seen from the main file(s)
	notTestedOnly := []extEntry{}
	notTested := map[string]bool{}

	files, err := filepath.Glob(filepath.Join(cfgDir, "*.go"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)

	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(pp.fset, file, nil, 0)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", file, err)
		}
		isNotTested := strings.Contains(filepath.Base(file), "nottested")

		// Collect local helper functions in this file.
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if ok && fd.Recv == nil && fd.Name != nil && fd.Body != nil {
				pp.helperFns[fd.Name.Name] = fd
			}
		}

		for _, entry := range mapEntries(pp.fset, f) {
			if isNotTested {
				if seen[entry.tfType] {
					// Duplicate: the main file wins; mark tested=false.
					notTested[entry.tfType] = true
					continue
				}
				notTestedOnly = append(notTestedOnly, entry)
				seen[entry.tfType] = true
				continue
			}
			// Main file: mark any existing nottested-only entry as seen.
			for i := range notTestedOnly {
				if notTestedOnly[i].tfType == entry.tfType {
					notTestedOnly[i].inNotTested = true
				}
			}
			seen[entry.tfType] = true
			pp.entries = append(pp.entries, entry)
		}
	}

	for _, e := range notTestedOnly {
		e.inNotTested = true
		pp.entries = append(pp.entries, e)
	}
	return pp, nil
}

// isExternalNameMapType reports whether a type expression is
// map[string]config.ExternalName (or a local alias resolving to it; we only
// see the raw source, so we match the selector shape).
func isExternalNameMapType(e ast.Expr) bool {
	mt, ok := e.(*ast.MapType)
	if !ok {
		return false
	}
	sel, ok := mt.Value.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "config" && sel.Sel.Name == "ExternalName"
}

// mapEntries returns entries of every package-level composite literal whose
// declared type is map[string]config.ExternalName. Variable names are not
// hard-coded.
func mapEntries(fset *token.FileSet, f *ast.File) []extEntry {
	var out []extEntry
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for _, value := range vs.Values {
				cl, ok := value.(*ast.CompositeLit)
				if !ok {
					continue
				}
				// The map type may be declared on the ValueSpec or carried
				// by the composite literal ("var x = map[string]config.ExternalName{...}").
				typ := vs.Type
				if typ == nil {
					typ = cl.Type
				}
				if typ == nil || !isExternalNameMapType(typ) {
					continue
				}
				for _, el := range cl.Elts {
					kv, ok := el.(*ast.KeyValueExpr)
					if !ok {
						continue
					}
					key, ok := kv.Key.(*ast.BasicLit)
					if !ok || key.Kind != token.STRING {
						continue
					}
					tfType, err := strconv.Unquote(key.Value)
					if err != nil {
						continue
					}
					out = append(out, extEntry{tfType: tfType, value: kv.Value})
				}
			}
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// classification
// ---------------------------------------------------------------------------

// class is the outcome of classifying one map value.
type class struct {
	upstreamFunc   string
	upstreamArgs   []string
	identity       string
	externalNameIs string
	idTemplate     string
	pinnable       bool
	wedgeRisk      string
	wedgeReason    string
}

// srcText renders an expression back to Go source text.
func srcText(fset *token.FileSet, e ast.Expr) string {
	var b strings.Builder
	_ = printer.Fprint(&b, fset, e)
	return b.String()
}

// literalString returns the value of e if it is a string literal.
func literalString(e ast.Expr) (string, bool) {
	bl, ok := e.(*ast.BasicLit)
	if !ok || bl.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(bl.Value)
	if err != nil {
		return "", false
	}
	return s, true
}

// argTexts returns the string-literal value of each argument, or the source
// text of the argument when it is not a literal.
func argTexts(fset *token.FileSet, args []ast.Expr) []string {
	out := make([]string, 0, len(args))
	for _, a := range args {
		if s, ok := literalString(a); ok {
			out = append(out, s)
		} else {
			out = append(out, srcText(fset, a))
		}
	}
	return out
}

// classify inspects one map value expression. pp is used to resolve helper
// function calls; callArgs are the call-site arguments when the value is a
// helper call (needed to substitute helper parameters).
func (pp *providerParse) classify(value ast.Expr) class {
	return pp.classifyArgs(value, nil)
}

func (pp *providerParse) classifyArgs(value ast.Expr, callArgs []ast.Expr) class {
	switch v := value.(type) {
	case *ast.Ident:
		// Bare identifier: config.IdentifierFromProvider / config.NameAsIdentifier
		// may appear without a call in some providers; treat as such.
		switch v.Name {
		case "NameAsIdentifier":
			return nameClass()
		case "IdentifierFromProvider":
			return providerClass()
		}
		return pp.customClass(srcText(pp.fset, v), nil)

	case *ast.SelectorExpr:
		// config.<X> as a bare value (no call).
		if pkg, ok := v.X.(*ast.Ident); ok && pkg.Name == "config" {
			switch v.Sel.Name {
			case "NameAsIdentifier":
				return nameClass()
			case "IdentifierFromProvider":
				return providerClass()
			}
		}
		return pp.customClass(srcText(pp.fset, v), nil)

	case *ast.CompositeLit:
		fn := "config.ExternalName"
		if sel, ok := v.Type.(*ast.SelectorExpr); ok {
			fn = srcText(pp.fset, sel)
		}
		return pp.customClass(fn, nil)

	case *ast.FuncLit:
		return pp.customClass("(anonymous function)", nil)

	case *ast.CallExpr:
		return pp.classifyCall(v, callArgs)
	}
	return pp.customClass(srcText(pp.fset, value), nil)
}

func (pp *providerParse) classifyCall(call *ast.CallExpr, callArgs []ast.Expr) class {
	switch fn := call.Fun.(type) {
	case *ast.SelectorExpr:
		pkg, ok := fn.X.(*ast.Ident)
		if !ok || pkg.Name != "config" {
			return pp.customClass(srcText(pp.fset, call.Fun), argTexts(pp.fset, call.Args))
		}
		name := fn.Sel.Name
		args := argTexts(pp.fset, call.Args)
		return pp.classifyConstructor(name, args)

	case *ast.Ident:
		// Local helper function.
		name := fn.Name
		args := argTexts(pp.fset, call.Args)
		if resolved, ok := pp.resolveHelper(name, call.Args); ok {
			return resolved
		}
		_ = callArgs
		return pp.customClass(name, args)

	case *ast.FuncLit:
		// Immediately-invoked function literal: custom, no args.
		return pp.customClass("(anonymous function)", nil)
	}
	return pp.customClass(srcText(pp.fset, call.Fun), argTexts(pp.fset, call.Args))
}

// resolveHelper tries to resolve a local helper call to a known config.*
// constructor: this only succeeds when the helper body is a single return of
// a known constructor call with literal arguments. Helper parameters are
// substituted with the call-site argument source text.
func (pp *providerParse) resolveHelper(name string, callArgs []ast.Expr) (class, bool) {
	fd, ok := pp.helperFns[name]
	if !ok || fd.Body == nil || len(fd.Body.List) != 1 {
		return class{}, false
	}
	ret, ok := fd.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return class{}, false
	}
	call, ok := ret.Results[0].(*ast.CallExpr)
	if !ok {
		return class{}, false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return class{}, false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || pkg.Name != "config" {
		return class{}, false
	}
	ctor := sel.Sel.Name
	if !knownConstructor(ctor) {
		return class{}, false
	}

	// Helper parameter names, in order.
	paramNames := map[string]int{}
	if fd.Type != nil && fd.Type.Params != nil {
		for i, field := range fd.Type.Params.List {
			for _, id := range field.Names {
				paramNames[id.Name] = i
			}
		}
	}

	// Build resolved arguments: an argument that is a bare parameter
	// identifier takes the call-site argument. Every resolved argument must
	// be a string literal; otherwise the helper stays custom.
	resolved := make([]string, 0, len(call.Args))
	for _, a := range call.Args {
		expr := a
		if id, ok := a.(*ast.Ident); ok {
			if idx, ok := paramNames[id.Name]; ok && idx < len(callArgs) {
				expr = callArgs[idx]
			}
		}
		s, ok := literalString(expr)
		if !ok {
			return class{}, false
		}
		resolved = append(resolved, s)
	}
	return pp.classifyConstructor(ctor, resolved), true
}

func knownConstructor(name string) bool {
	switch name {
	case "NameAsIdentifier", "ParameterAsIdentifier", "TemplatedStringAsIdentifier",
		"IdentifierFromProvider", "FrameworkResourceWithComputedIdentifier":
		return true
	}
	return false
}

// classifyConstructor builds a class from a known constructor name and its
// (string-literal) arguments.
func (pp *providerParse) classifyConstructor(name string, args []string) class {
	switch name {
	case "NameAsIdentifier":
		return nameClass()
	case "ParameterAsIdentifier":
		p := ""
		if len(args) > 0 {
			p = args[0]
		}
		return class{
			upstreamFunc: name, upstreamArgs: args,
			identity: "parameter", externalNameIs: p,
			idTemplate: "", pinnable: true,
			wedgeRisk: "low", wedgeReason: "",
		}
	case "TemplatedStringAsIdentifier":
		field, tmpl := "", ""
		if len(args) > 0 {
			field = args[0]
		}
		if len(args) > 1 {
			tmpl = args[1]
		}
		externalNameIs := field
		if field == "name" {
			externalNameIs = "name"
		}
		return class{
			upstreamFunc: name, upstreamArgs: args,
			identity: "templated", externalNameIs: externalNameIs,
			idTemplate: rewriteTemplate(tmpl), pinnable: true,
			wedgeRisk: "low", wedgeReason: "",
		}
	case "IdentifierFromProvider":
		return providerClass()
	case "FrameworkResourceWithComputedIdentifier":
		first := ""
		if len(args) > 0 {
			first = args[0]
		}
		return class{
			upstreamFunc: name, upstreamArgs: args,
			identity: "computed", externalNameIs: first,
			idTemplate: "", pinnable: false,
			wedgeRisk: "medium", wedgeReason: "",
		}
	}
	return pp.customClass(name, args)
}

func nameClass() class {
	return class{
		upstreamFunc: "NameAsIdentifier",
		identity:     "name", externalNameIs: "name",
		idTemplate: "", pinnable: true,
		wedgeRisk: "low", wedgeReason: "",
	}
}

func providerClass() class {
	return class{
		upstreamFunc: "IdentifierFromProvider",
		identity:     "provider-generated", externalNameIs: "cloud-generated ID",
		idTemplate: "", pinnable: false,
		wedgeRisk: "high", wedgeReason: wedgeReasonProvider,
	}
}

func (pp *providerParse) customClass(fn string, args []string) class {
	return class{
		upstreamFunc: fn, upstreamArgs: args,
		identity: "custom", externalNameIs: "",
		idTemplate: "", pinnable: false,
		wedgeRisk: "medium", wedgeReason: "",
	}
}

// ---------------------------------------------------------------------------
// template rewriting
// ---------------------------------------------------------------------------

// rewriteTemplate rewrites an upjet Go template into a placeholder form:
//
//	{{ .external_name }}                          -> {name}
//	{{ .setup.configuration.subscription_id }}     -> {subscriptionId}
//	{{ .setup.configuration.project }}             -> {project}
//	{{ .parameters.X }}                            -> {X}
//	{{ .a.b }}                                     -> {b}
//	{{ if ... }}, {{ else }}, {{ end }} are kept as-is.
func rewriteTemplate(tmpl string) string {
	var b strings.Builder
	i := 0
	for i < len(tmpl) {
		j := strings.Index(tmpl[i:], "{{")
		if j < 0 {
			b.WriteString(tmpl[i:])
			break
		}
		b.WriteString(tmpl[i : i+j])
		rest := tmpl[i+j:]
		end := strings.Index(rest, "}}")
		if end < 0 {
			b.WriteString(rest)
			break
		}
		tok := rest[:end+2]
		b.WriteString(rewriteToken(tok))
		i += j + end + 2
	}
	return b.String()
}

func rewriteToken(tok string) string {
	inner := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(tok, "{{"), "}}"))
	inner = strings.TrimPrefix(inner, "-") // {{- ... }}
	inner = strings.TrimSpace(inner)
	if inner == ".external_name" {
		return "{name}"
	}
	if !strings.HasPrefix(inner, ".") {
		// if/else/end and anything else: keep verbatim.
		return tok
	}
	parts := strings.Split(strings.TrimPrefix(inner, "."), ".")
	if len(parts) == 3 && parts[0] == "setup" && parts[1] == "configuration" {
		switch parts[2] {
		case "subscription_id":
			return "{subscriptionId}"
		case "project":
			return "{project}"
		}
	}
	if parts[0] == "parameters" && len(parts) == 2 {
		return "{" + parts[1] + "}"
	}
	// Other dotted paths: last segment.
	return "{" + parts[len(parts)-1] + "}"
}

// ---------------------------------------------------------------------------
// cloud resource type (azure only)
// ---------------------------------------------------------------------------

// azureCloudResourceType extracts the ARM resource type from an idTemplate:
// the "Microsoft.X/a/b" type after "/providers/" minus {placeholder} segments.
func azureCloudResourceType(idTemplate string) string {
	const marker = "/providers/"
	i := strings.Index(idTemplate, marker)
	if i < 0 {
		return ""
	}
	rest := idTemplate[i+len(marker):]
	var segs []string
	for _, s := range strings.Split(rest, "/") {
		if s == "" || strings.HasPrefix(s, "{") {
			continue
		}
		segs = append(segs, s)
	}
	return strings.Join(segs, "/")
}

// ---------------------------------------------------------------------------
// API kind index
// ---------------------------------------------------------------------------

// apiIndex maps terraform type -> kind reference, per scope.
type apiIndex struct {
	cluster    map[string]krRef
	namespaced map[string]krRef
}

// kindHit pairs a Go kind name with its Terraform resource type.
type kindHit struct {
	kind, tf string
}

// buildAPIIndex walks <upstream>/<dir>/apis/{cluster,namespaced} and indexes
// every zz_*_terraformed.go GetTerraformResourceType receiver.
func buildAPIIndex(upstreamRoot, dir string) (*apiIndex, error) {
	idx := &apiIndex{
		cluster:    map[string]krRef{},
		namespaced: map[string]krRef{},
	}
	for _, scope := range []string{"cluster", "namespaced"} {
		scopeDir := filepath.Join(upstreamRoot, dir, "apis", scope)
		groupDirs, err := os.ReadDir(scopeDir)
		if err != nil {
			continue // provider may lack a scope; not fatal
		}
		for _, gd := range groupDirs {
			if !gd.IsDir() {
				continue
			}
			verDirs, err := os.ReadDir(filepath.Join(scopeDir, gd.Name()))
			if err != nil {
				continue
			}
			for _, vd := range verDirs {
				if !vd.IsDir() {
					continue
				}
				vDir := filepath.Join(scopeDir, gd.Name(), vd.Name())
				entries, err := os.ReadDir(vDir)
				if err != nil {
					continue
				}
				fset := token.NewFileSet()
				group, version := "", ""
				var hits []kindHit
				for _, en := range entries {
					name := en.Name()
					if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
						continue
					}
					f, err := parser.ParseFile(fset, filepath.Join(vDir, name), nil, 0)
					if err != nil {
						continue
					}
					if strings.HasSuffix(name, "_groupversion_info.go") {
						group = findGroupConst(fset, f)
						if v := findConst(f, "CRDVersion"); v != "" {
							version = v
						}
						if version == "" {
							version = vd.Name()
						}
						continue
					}
					if strings.Contains(name, "_terraformed.go") {
						hits = append(hits, terraformedKinds(f)...)
					}
				}
				if group == "" || version == "" {
					continue
				}
				for _, h := range hits {
					ref := krRef{Group: group, Kind: h.kind, Versions: []string{version}}
					target := idx.cluster
					if scope == "namespaced" {
						target = idx.namespaced
					}
					if existing, ok := target[h.tf]; ok {
						// Same (group, kind) across versions: append.
						if existing.Group == group && existing.Kind == h.kind {
							existing.Versions = append(existing.Versions, version)
							target[h.tf] = existing
							continue
						}
						// Conflicting group/kind for one terraform type: keep
						// the first, sorted by version for determinism.
						continue
					}
					target[h.tf] = ref
				}
			}
		}
	}
	// Sort versions within each reference.
	for _, target := range []map[string]krRef{idx.cluster, idx.namespaced} {
		for tf, ref := range target {
			sort.Strings(ref.Versions)
			target[tf] = ref
		}
	}
	return idx, nil
}

// findGroupConst returns the value of the package's CRD group constant.
func findGroupConst(fset *token.FileSet, f *ast.File) string {
	if v := findConst(f, "CRDGroup"); v != "" {
		return v
	}
	// Fallback: any const whose name contains "Group".
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.CONST {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, n := range vs.Names {
				if strings.Contains(n.Name, "Group") && i < len(vs.Values) {
					if s, ok := literalString(vs.Values[i]); ok {
						return s
					}
				}
			}
		}
	}
	return ""
}

// findConst returns the string value of a named constant.
func findConst(f *ast.File, name string) string {
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.CONST {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok || len(vs.Values) != len(vs.Names) {
				continue
			}
			for i, n := range vs.Names {
				if n.Name == name {
					if s, ok := literalString(vs.Values[i]); ok {
						return s
					}
				}
			}
		}
	}
	return ""
}

// terraformedKinds finds GetTerraformResourceType methods and their receiver
// kind names.
func terraformedKinds(f *ast.File) []kindHit {
	var out []kindHit
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Name == nil || fd.Name.Name != "GetTerraformResourceType" {
			continue
		}
		kind := ""
		if fd.Recv != nil && len(fd.Recv.List) > 0 {
			switch t := fd.Recv.List[0].Type.(type) {
			case *ast.Ident:
				kind = t.Name
			case *ast.StarExpr:
				if id, ok := t.X.(*ast.Ident); ok {
					kind = id.Name
				}
			}
		}
		if kind == "" || fd.Body == nil {
			continue
		}
		for _, stmt := range fd.Body.List {
			ret, ok := stmt.(*ast.ReturnStmt)
			if !ok || len(ret.Results) != 1 {
				continue
			}
			if s, ok := literalString(ret.Results[0]); ok {
				out = append(out, kindHit{kind: kind, tf: s})
			}
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// generation
// ---------------------------------------------------------------------------

// generate builds all records for one provider.
func generate(upstreamRoot, dir, provider, version string) ([]Record, error) {
	pp, err := scanProvider(upstreamRoot, dir)
	if err != nil {
		return nil, err
	}
	idx, err := buildAPIIndex(upstreamRoot, dir)
	if err != nil {
		return nil, err
	}

	sort.Slice(pp.entries, func(i, j int) bool {
		return pp.entries[i].tfType < pp.entries[j].tfType
	})

	var records []Record
	for _, e := range pp.entries {
		c := pp.classify(e.value)
		rec := Record{
			Provider:        provider,
			ProviderVersion: version,
			TerraformType:   e.tfType,
			UpstreamFunc:    c.upstreamFunc,
			UpstreamArgs:    c.upstreamArgs,
			Identity:        c.identity,
			ExternalNameIs:  c.externalNameIs,
			IDTemplate:      c.idTemplate,
			Pinnable:        c.pinnable,
			WedgeRisk:       c.wedgeRisk,
			WedgeReason:     c.wedgeReason,
			Tested:          !e.inNotTested,
		}
		if rec.UpstreamArgs == nil {
			rec.UpstreamArgs = []string{}
		}
		if dir == "provider-upjet-azure" {
			rec.CloudResourceType = azureCloudResourceType(c.idTemplate)
		}
		if ref, ok := idx.cluster[e.tfType]; ok {
			r := ref
			rec.Cluster = &r
		}
		if ref, ok := idx.namespaced[e.tfType]; ok {
			r := ref
			rec.Namespaced = &r
		}
		records = append(records, rec)
	}
	return records, nil
}

// writeJSON writes records as a 2-space-indented JSON array.
func writeJSON(path string, records []Record) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func main() {
	upstream := flag.String("upstream", ".upstream", "directory containing provider-upjet-* trees")
	out := flag.String("out", "data", "output directory for JSON files")
	versionsFlag := flag.String("versions", "azure=v3.0.0,aws=v2.10.0,gcp=v3.2.0",
		"provider versions, comma-separated key=value pairs")
	flag.Parse()

	versions, err := parseVersions(*versionsFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	for _, p := range providers {
		version, ok := versions[p.short]
		if !ok {
			fmt.Fprintf(os.Stderr, "error: no version for %q in -versions\n", p.short)
			os.Exit(1)
		}
		records, err := generate(*upstream, p.dir, p.dir, version)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %s: %v\n", p.short, err)
			os.Exit(1)
		}
		path := filepath.Join(*out, p.short+".json")
		if err := writeJSON(path, records); err != nil {
			fmt.Fprintf(os.Stderr, "error: write %s: %v\n", path, err)
			os.Exit(1)
		}

		// Per-class counts.
		counts := map[string]int{}
		for _, r := range records {
			counts[r.Identity]++
		}
		classes := make([]string, 0, len(counts))
		for k := range counts {
			classes = append(classes, k)
		}
		sort.Strings(classes)

		fmt.Printf("%s (%s %s): %d entries\n", p.short, p.dir, version, len(records))
		for _, c := range classes {
			fmt.Printf("  %-20s %d\n", c, counts[c])
		}
	}
}
