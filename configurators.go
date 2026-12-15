package main

// Configurator overrides: X.AddResourceConfigurator sites under
// config/cluster/ that assign to r.ExternalName after the external-name map
// has configured the resource.

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// configSite is one AddResourceConfigurator call that assigns to
// r.ExternalName.
type configSite struct {
	tfType   string
	location string          // provider-relative path:line of the call
	whole    string          // constructor name when r.ExternalName was reassigned wholesale
	fields   map[string]bool // ExternalName fields assigned (set, deduplicated)
}

// fnOverrideFields are the ExternalName fields whose presence, alongside a
// wholesale reassignment, turns the identity into a custom one.
var fnOverrideFields = map[string]bool{
	"GetIDFn":                 true,
	"GetExternalNameFn":       true,
	"SetIdentifierArgumentFn": true,
	"DisableNameInitializer":  true,
}

// scanConfigurators parses every non-test Go file under <root>/config/cluster
// and returns the AddResourceConfigurator sites that assign to
// r.ExternalName, keyed by terraform type. Assignments rooted at
// r.MetaResource.ExternalName are ignored. A missing config/cluster directory
// yields an empty map.
func scanConfigurators(root, dir string) (map[string]configSite, error) {
	base := filepath.Join(root, dir, "config", "cluster")
	if _, err := os.Stat(base); err != nil {
		if os.IsNotExist(err) {
			return map[string]configSite{}, nil
		}
		return nil, err
	}
	sites := map[string]configSite{}
	err := filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		for _, site := range externalNameSites(fset, path, root, dir, f) {
			if prev, ok := sites[site.tfType]; ok {
				for k, v := range site.fields {
					prev.fields[k] = v
				}
				if prev.whole == "" {
					prev.whole = site.whole
				}
				continue
			}
			sites[site.tfType] = site
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return sites, nil
}

// externalNameSites finds the AddResourceConfigurator calls in f that assign
// to r.ExternalName. location is rendered relative to the provider directory.
func externalNameSites(fset *token.FileSet, path, root, dir string, f *ast.File) []configSite {
	rel, relErr := filepath.Rel(filepath.Join(root, dir), path)
	if relErr != nil {
		rel = path
	}
	var sites []configSite
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "AddResourceConfigurator" || len(call.Args) != 2 {
			return true
		}
		tfType, ok := literalString(call.Args[0])
		if !ok {
			return true
		}
		lit, ok := call.Args[1].(*ast.FuncLit)
		if !ok || lit.Body == nil || lit.Type == nil || lit.Type.Params == nil ||
			len(lit.Type.Params.List) == 0 || len(lit.Type.Params.List[0].Names) == 0 {
			return true
		}
		resVar := lit.Type.Params.List[0].Names[0].Name

		site := configSite{
			tfType:   tfType,
			location: fmt.Sprintf("%s:%d", filepath.ToSlash(rel), fset.Position(call.Pos()).Line),
			fields:   map[string]bool{},
		}
		ast.Inspect(lit.Body, func(n ast.Node) bool {
			as, ok := n.(*ast.AssignStmt)
			if !ok || len(as.Lhs) != 1 {
				return true
			}
			lhs, ok := as.Lhs[0].(*ast.SelectorExpr)
			if !ok {
				return true
			}
			switch x := lhs.X.(type) {
			case *ast.Ident:
				// r.ExternalName = <expr>  (whole assignment)
				if x.Name == resVar && lhs.Sel.Name == "ExternalName" {
					site.fields["ExternalName"] = true
					if rhs, ok := as.Rhs[0].(*ast.SelectorExpr); ok {
						if pkg, ok := rhs.X.(*ast.Ident); ok && pkg.Name == "config" {
							site.whole = rhs.Sel.Name
						}
					}
				}
			case *ast.SelectorExpr:
				// r.ExternalName.<Field> = <expr>
				if id, ok := x.X.(*ast.Ident); ok && id.Name == resVar && x.Sel.Name == "ExternalName" {
					site.fields[lhs.Sel.Name] = true
				}
			}
			return true
		})
		if len(site.fields) > 0 {
			sites = append(sites, site)
		}
		return true
	})
	return sites
}

// applyConfigurator merges one configurator site into a record. A wholesale
// reassignment reclassifies the record via the constructor; identifier- and
// function-field overrides alone leave the identity class unchanged. Override
// fields already recorded from a helper are merged, not replaced. A wholesale
// reassignment also replaces the template check, which belongs to the template
// it describes.
func (pp *providerParse) applyConfigurator(rec *Record, site configSite, idx *apiIndex) {
	fields := make([]string, 0, len(site.fields))
	for f := range site.fields {
		fields = append(fields, f)
	}
	rec.Overrides = mergeFields(rec.Overrides, fields)
	rec.OverriddenIn = site.location
	if site.whole == "" {
		return
	}
	base := pp.classifyConstructor(site.whole, nil)
	rec.UpstreamFunc = site.whole
	rec.UpstreamArgs = []string{}
	for _, f := range fields {
		if fnOverrideFields[f] {
			// The provider wraps the constructor in its own code.
			rec.Identity = "custom"
			rec.BaseClass = base.identity
			rec.ExternalNameIs = ""
			rec.IDTemplate = ""
			rec.TemplateProblems = nil
			rec.Pinnable = false
			rec.WedgeRisk = "medium"
			rec.WedgeReason = ""
			return
		}
	}
	rec.Identity = base.identity
	rec.BaseClass = ""
	rec.ExternalNameIs = base.externalNameIs
	rec.IDTemplate = base.idTemplate
	rec.TemplateProblems = templateProblems(base.rawTemplate, idx.paramNames(rec.TerraformType))
	rec.Pinnable = base.pinnable
	rec.WedgeRisk = base.wedgeRisk
	rec.WedgeReason = base.wedgeReason
}

// mergeFields returns the union of two field lists, sorted and deduplicated.
func mergeFields(a, b []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(a)+len(b))
	for _, f := range append(append([]string(nil), a...), b...) {
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	sort.Strings(out)
	return out
}
