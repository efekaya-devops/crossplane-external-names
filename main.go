// crossplane-external-names generates a dataset of Crossplane identity rules
// from the upstream upjet provider source trees
// (.upstream/provider-upjet-<cloud>).
//
// It parses the config/externalname*.go files of each provider with go/ast,
// classifies every entry's external-name configuration into an identity class,
// and writes one JSON document per provider. Standard library only.
package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// defaultVersions is the VERSIONS file: the provider tags the shipped data was
// generated from, one key=value pair per line. update.sh reads the same file.
//
//go:embed VERSIONS
var defaultVersions string

// krRef is a Kubernetes reference to a generated resource kind.
type krRef struct {
	Group    string   `json:"group"`
	Kind     string   `json:"kind"`
	Versions []string `json:"versions"`
}

// Record is one identity rule, one per Terraform resource type.
type Record struct {
	Provider          string         `json:"provider"`
	ProviderVersion   string         `json:"providerVersion"`
	TerraformType     string         `json:"terraformType"`
	UpstreamFunc      string         `json:"upstreamFunc"`
	UpstreamArgs      []string       `json:"upstreamArgs"`
	Identity          string         `json:"identity"`
	BaseClass         string         `json:"baseClass,omitempty"`
	ExternalNameIs    string         `json:"externalNameIs"`
	IDTemplate        string         `json:"idTemplate"`
	ExternalNameFrom  string         `json:"externalNameFrom"`
	ObserveFields     []ObserveField `json:"observeFields,omitempty"`
	Pinnable          bool           `json:"pinnable"`
	WedgeRisk         string         `json:"wedgeRisk"`
	WedgeReason       string         `json:"wedgeReason"`
	Overrides         []string       `json:"overrides,omitempty"`
	OverriddenIn      string         `json:"overriddenIn,omitempty"`
	KnownIssues       []KnownIssue   `json:"knownIssues,omitempty"`
	TemplateProblems  []string       `json:"templateProblems,omitempty"`
	CloudResourceType string         `json:"cloudResourceType"`
	Cluster           *krRef         `json:"cluster,omitempty"`
	Namespaced        *krRef         `json:"namespaced,omitempty"`
}

// KnownIssue is one upstream GitHub issue linked to a record.
type KnownIssue struct {
	URL     string `json:"url"`
	State   string `json:"state"`
	FixedIn string `json:"fixedIn,omitempty"`
	Note    string `json:"note"`
}

// loadKnownIssues reads a known-issues file keyed by terraform type. A
// missing file yields an empty map (no known issues).
func loadKnownIssues(path string) (map[string][]KnownIssue, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return map[string][]KnownIssue{}, nil
	}
	if err != nil {
		return nil, err
	}
	var known map[string][]KnownIssue
	if err := json.Unmarshal(data, &known); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return known, nil
}

// issueProvider returns the provider directory named by an issue URL, or "".
func issueProvider(url string) string {
	for _, p := range providers {
		if strings.Contains(url, "/"+p.dir+"/issues/") {
			return p.dir
		}
	}
	return ""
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
// Maps whose variable name contains "NotTested" (case-insensitive) are not
// wired into any provider and are skipped. One entry per key: a key in two
// wired maps is an error.
func scanProvider(upstreamRoot, dir string) (*providerParse, error) {
	cfgDir := filepath.Join(upstreamRoot, dir, "config")
	if _, err := os.Stat(cfgDir); err != nil {
		return nil, fmt.Errorf("no config directory: %w", err)
	}
	pp := &providerParse{
		fset:      token.NewFileSet(),
		helperFns: map[string]*ast.FuncDecl{},
	}

	files, err := filepath.Glob(filepath.Join(cfgDir, "*.go"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)

	seen := map[string]bool{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(pp.fset, file, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", file, err)
		}

		// Collect local helper functions in this file.
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if ok && fd.Recv == nil && fd.Name != nil && fd.Body != nil {
				pp.helperFns[fd.Name.Name] = fd
			}
		}

		for _, entry := range mapEntries(pp.fset, f) {
			if seen[entry.tfType] {
				return nil, fmt.Errorf("external-name key %q in more than one wired map (%s)", entry.tfType, filepath.Base(file))
			}
			seen[entry.tfType] = true
			pp.entries = append(pp.entries, entry)
		}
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
			// Skip maps that are not wired into any provider.
			skip := false
			for _, n := range vs.Names {
				if strings.Contains(strings.ToLower(n.Name), "nottested") {
					skip = true
					break
				}
			}
			if skip {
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
	baseClass      string
	externalNameIs string
	idTemplate     string
	rawTemplate    string // upstream template text behind idTemplate
	pinnable       bool
	wedgeRisk      string
	wedgeReason    string
	overrides      []string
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
		if name == "TemplatedStringAsIdentifier" && len(call.Args) >= 2 {
			// The template argument may be a call to an ARN helper; evaluate
			// it as upstream would while upstreamArgs keeps the source text.
			if tmpl, ok := templateArg(call.Args[1]); ok {
				return pp.classifyConstructorTmpl(name, args, tmpl)
			}
		}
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
		// Immediately-invoked function literal.
		if resolved, ok := pp.resolveFuncLit(fn); ok {
			return resolved
		}
		return pp.customClass("(anonymous function)", nil)
	}
	return pp.customClass(srcText(pp.fset, call.Fun), argTexts(pp.fset, call.Args))
}

// classifyConstructor builds a class from a known constructor name and its
// (string-literal) arguments.
func (pp *providerParse) classifyConstructor(name string, args []string) class {
	return pp.classifyConstructorTmpl(name, args, "")
}

// classifyConstructorTmpl is classifyConstructor with tmplEval: the evaluated
// raw Go template for TemplatedStringAsIdentifier when the source passes an
// ARN-helper call instead of a literal. upstreamArgs still records the
// original source text; only idTemplate changes.
func (pp *providerParse) classifyConstructorTmpl(name string, args []string, tmplEval string) class {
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
		if tmplEval != "" {
			tmpl = tmplEval
		}
		// A template that never mentions the external name cannot be pinned:
		// the annotation does not change the ID.
		pinnable := externalNameTokenRe.MatchString(tmpl)
		wedgeReason := ""
		if !pinnable {
			wedgeReason = "the ID template does not use the external name; the annotation does not change the ID"
		}
		return class{
			upstreamFunc: name, upstreamArgs: args,
			identity: "templated", externalNameIs: field,
			idTemplate: rewriteTemplate(tmpl), pinnable: pinnable,
			rawTemplate: tmpl,
			wedgeRisk:   "low", wedgeReason: wedgeReason,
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

// externalNameTokenRe matches the canonical external-name template token.
var externalNameTokenRe = regexp.MustCompile(`\{\{-?\s*\.external_name\s*-?\}\}`)

// projectFallbackRe matches the GCP "use the parameter project, else the
// configuration project" block; upstream always ends up with the configured
// project when the parameter is set.
var projectFallbackRe = regexp.MustCompile(`(?s)\{\{ if \.parameters\.project \}\}.*?\{\{ end \}\}`)

// indexExprRe matches "(index .parameters.X N)" with an optional trailing
// field, as used in connect/ssoadmin templates.
var indexExprRe = regexp.MustCompile(`^\(index\s+\.parameters\.(\w+)\s+(\d+)\)(\.\w+)?$`)

// orDefaultRe matches a value with a literal fallback: or <X> "default".
var orDefaultRe = regexp.MustCompile(`^or (.+) "[^"]*"$`)

// templateArg returns the raw Go template text for an external-name template
// argument: a string literal as-is, or an ARN-helper call evaluated the way
// upstream evaluates it. It reports false for anything else.
func templateArg(e ast.Expr) (string, bool) {
	if s, ok := literalString(e); ok {
		return s, true
	}
	if call, ok := e.(*ast.CallExpr); ok {
		return arnTemplate(call)
	}
	return "", false
}

// arnTemplate evaluates a call to fullARNTemplate, regionlessARNTemplate or
// genericARNTemplate with literal arguments into the raw Go template text the
// upstream helper builds with fmt.Sprintf.
func arnTemplate(call *ast.CallExpr) (string, bool) {
	var fname string
	switch fn := call.Fun.(type) {
	case *ast.SelectorExpr:
		fname = fn.Sel.Name
	case *ast.Ident:
		fname = fn.Name
	default:
		return "", false
	}
	var elide bool
	switch fname {
	case "fullARNTemplate", "regionlessARNTemplate":
		if len(call.Args) != 2 {
			return "", false
		}
		elide = fname == "regionlessARNTemplate"
	case "genericARNTemplate":
		if len(call.Args) != 3 {
			return "", false
		}
		bl, ok := call.Args[2].(*ast.BasicLit)
		if !ok || (bl.Value != "true" && bl.Value != "false") {
			return "", false
		}
		elide = bl.Value == "true"
	default:
		return "", false
	}
	service, ok := literalString(call.Args[0])
	if !ok {
		return "", false
	}
	resource, ok := literalString(call.Args[1])
	if !ok {
		return "", false
	}
	region := "{{ .setup.configuration.region }}"
	if elide {
		region = ""
	}
	return fmt.Sprintf("arn:{{ .setup.client_metadata.partition }}:%s:%s:{{ .setup.client_metadata.account_id }}:%s", service, region, resource), true
}

// rewriteTemplate rewrites an upjet Go template into a placeholder form:
//
//	{{ .external_name }}                          -> {name}
//	{{ .setup.configuration.subscription_id }}     -> {subscriptionId}
//	{{ .setup.configuration.project }}             -> {project}
//	{{ .setup.configuration.region }}              -> {region}
//	{{ .setup.client_metadata.partition }}        -> {partition}
//	{{ .setup.client_metadata.account_id }}       -> {accountId}
//	{{ .parameters.X }}                            -> {X}
//	{{ .parameters.name }}                         -> {param.name}
//	{{ (index .parameters.X N).field }}            -> {X[N].field}
//	{{ or <X> "default" }}                         -> placeholder of X
//	{{ .a.b }}                                     -> {b}
//	{{ .<unknown> }}                               -> {<no value>}
//	{{ if ... }}, {{ else }}, {{ end }} are kept as-is, except the GCP
//	project-fallback block, which collapses to {{ .setup.configuration.project }}.
func rewriteTemplate(tmpl string) string {
	tmpl = projectFallbackRe.ReplaceAllString(tmpl, "{{ .setup.configuration.project }}")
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
	if m := indexExprRe.FindStringSubmatch(inner); m != nil {
		out := "{" + m[1] + "[" + m[2] + "]"
		if m[3] != "" {
			out += m[3]
		}
		return out + "}"
	}
	if m := orDefaultRe.FindStringSubmatch(inner); m != nil {
		return rewriteToken("{{ " + m[1] + " }}")
	}
	if !strings.HasPrefix(inner, ".") {
		// if/else/end and anything else: keep verbatim.
		return tok
	}
	parts := strings.Split(strings.TrimPrefix(inner, "."), ".")
	if len(parts) == 3 && parts[0] == "setup" {
		switch parts[1] + "." + parts[2] {
		case "configuration.subscription_id":
			return "{subscriptionId}"
		case "configuration.project":
			return "{project}"
		case "configuration.region":
			return "{region}"
		case "client_metadata.partition":
			return "{partition}"
		case "client_metadata.account_id":
			return "{accountId}"
		}
	}
	if parts[0] == "parameters" && len(parts) == 2 {
		if parts[1] == "name" {
			// A parameter called "name", not the external name.
			return "{param.name}"
		}
		return "{" + parts[1] + "}"
	}
	if !templateRoots[parts[0]] {
		// Upstream reads a key the template data does not have: it renders
		// <no value>, so the placeholder says the same.
		return "{<no value>}"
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

// apiIndex maps terraform type -> kind reference, per scope, and -> the
// parameter field names of that kind's parameter structs.
type apiIndex struct {
	cluster    map[string]krRef
	namespaced map[string]krRef

	clusterParams    map[string]map[string]bool
	namespacedParams map[string]map[string]bool

	// fields holds the newest version's spec.forProvider fields.
	fields map[string][]paramField
}

// paramNames returns the union of the parameter field names of every kind of
// one terraform type, or nil when no kind declares any (nothing to check
// against).
func (idx *apiIndex) paramNames(tfType string) map[string]bool {
	out := map[string]bool{}
	for _, set := range []map[string]bool{idx.clusterParams[tfType], idx.namespacedParams[tfType]} {
		for f := range set {
			out[f] = true
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// kindHit pairs a Go kind name with its Terraform resource type.
type kindHit struct {
	kind, tf string
}

// buildAPIIndex walks <upstream>/<dir>/apis/{cluster,namespaced} and indexes
// every zz_*_terraformed.go GetTerraformResourceType receiver.
func buildAPIIndex(upstreamRoot, dir string) (*apiIndex, error) {
	idx := &apiIndex{
		cluster:          map[string]krRef{},
		namespaced:       map[string]krRef{},
		clusterParams:    map[string]map[string]bool{},
		namespacedParams: map[string]map[string]bool{},
		fields:           map[string][]paramField{},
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
				params := map[string]map[string]bool{}
				fields := map[string][]paramField{}
				for _, en := range entries {
					name := en.Name()
					if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
						continue
					}
					// Decide by file name before parsing: only these three
					// kinds can carry the group const, a kind hit or the
					// parameter structs.
					isGV := strings.HasSuffix(name, "_groupversion_info.go")
					isTZ := strings.Contains(name, "_terraformed.go")
					isTP := strings.HasPrefix(name, "zz_") && strings.HasSuffix(name, "_types.go")
					if !isGV && !isTZ && !isTP {
						continue
					}
					f, err := parser.ParseFile(fset, filepath.Join(vDir, name), nil, parser.SkipObjectResolution|parser.ParseComments)
					if err != nil {
						continue
					}
					if isGV {
						group = findGroupConst(fset, f)
						if v := findConst(f, "CRDVersion"); v != "" {
							version = v
						}
						if version == "" {
							version = vd.Name()
						}
						continue
					}
					hits = append(hits, terraformedKinds(f)...)
					if isTP {
						for kind, set := range structParams(f) {
							params[kind] = set
						}
						for kind, fl := range parameterFields(f) {
							fields[kind] = fl
						}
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
				// Parameter field names per terraform type, for the template
				// check; a kind without parameter structs is left unchecked.
				ptarget := idx.clusterParams
				if scope == "namespaced" {
					ptarget = idx.namespacedParams
				}
				for _, h := range hits {
					if set, ok := params[h.kind]; ok && len(set) > 0 {
						ptarget[h.tf] = set
					}
					if fl := fields[h.kind]; len(fl) > 0 {
						idx.fields[h.tf] = fl
					}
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

// generate builds all records for one provider. known maps terraform types
// to known issues; issues whose URLs name another provider are ignored, and
// a key of this provider that matches no record is an error.
func generate(upstreamRoot, dir, provider, version string, known map[string][]KnownIssue) ([]Record, error) {
	pp, err := scanProvider(upstreamRoot, dir)
	if err != nil {
		return nil, err
	}
	idx, err := buildAPIIndex(upstreamRoot, dir)
	if err != nil {
		return nil, err
	}
	sites, err := scanConfigurators(upstreamRoot, dir)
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
			BaseClass:       c.baseClass,
			ExternalNameIs:  c.externalNameIs,
			IDTemplate:      c.idTemplate,
			Pinnable:        c.pinnable,
			WedgeRisk:       c.wedgeRisk,
			WedgeReason:     c.wedgeReason,
			Overrides:       c.overrides,
		}
		if rec.UpstreamArgs == nil {
			rec.UpstreamArgs = []string{}
		}
		rec.TemplateProblems = templateProblems(c.rawTemplate, idx.paramNames(e.tfType))
		if site, ok := sites[e.tfType]; ok {
			pp.applyConfigurator(&rec, site, idx) // may replace the template
		}
		rec.ExternalNameFrom = externalNameFrom(&rec)
		rec.ObserveFields = pp.observeFields(&rec, idx.fields[e.tfType])
		if dir == "provider-upjet-azure" {
			rec.CloudResourceType = azureCloudResourceType(rec.IDTemplate)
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

	// Attach known issues; a key naming this provider must match a record.
	byType := make(map[string]bool, len(records))
	for _, rec := range records {
		byType[rec.TerraformType] = true
	}
	for tfType, issues := range known {
		mine := false
		for _, iss := range issues {
			if issueProvider(iss.URL) == provider {
				mine = true
				break
			}
		}
		if mine && !byType[tfType] {
			return nil, fmt.Errorf("known-issues: %q matches no %s record", tfType, dir)
		}
	}
	for i := range records {
		issues, ok := known[records[i].TerraformType]
		if !ok {
			continue
		}
		sorted := append([]KnownIssue(nil), issues...)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].URL < sorted[j].URL })
		records[i].KnownIssues = sorted
	}
	return records, nil
}

// writeJSON writes records as a 2-space-indented JSON array. HTML escaping is
// off so {<no value>} reads as itself.
func writeJSON(path string, records []Record) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(records); err != nil {
		return err
	}
	return os.WriteFile(path, b.Bytes(), 0o644)
}

func main() {
	upstream := flag.String("upstream", ".upstream", "directory containing provider-upjet-* trees")
	out := flag.String("out", "data", "output directory for JSON files")
	versionsFlag := flag.String("versions", strings.Join(strings.Fields(defaultVersions), ","),
		"provider versions, comma-separated key=value pairs")
	knownFlag := flag.String("known-issues", "testdata/known-issues.json",
		"path to the known-issues JSON file (missing file means no known issues)")
	markdownDir := flag.String("markdown", "", "output directory for markdown tables (empty disables)")
	flag.Parse()

	versions, err := parseVersions(*versionsFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	known, err := loadKnownIssues(*knownFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	all := map[string][]Record{}
	for _, p := range providers {
		version, ok := versions[p.short]
		if !ok {
			fmt.Fprintf(os.Stderr, "error: no version for %q in -versions\n", p.short)
			os.Exit(1)
		}
		records, err := generate(*upstream, p.dir, p.dir, version, known)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %s: %v\n", p.short, err)
			os.Exit(1)
		}
		path := filepath.Join(*out, p.short+".json")
		if err := writeJSON(path, records); err != nil {
			fmt.Fprintf(os.Stderr, "error: write %s: %v\n", path, err)
			os.Exit(1)
		}
		all[p.short] = records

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
		problems := 0
		for _, r := range records {
			problems += len(r.TemplateProblems)
		}
		fmt.Printf("  %-20s %d\n", "templateProblems", problems)
	}

	// Every record whose upstream template reads a field it cannot resolve.
	for _, p := range providers {
		for _, r := range all[p.short] {
			for _, prob := range r.TemplateProblems {
				fmt.Printf("template problem: %s/%s: %s\n", p.short, r.TerraformType, prob)
			}
		}
	}

	if *markdownDir != "" {
		if err := writeMarkdown(*markdownDir, all, versions); err != nil {
			fmt.Fprintf(os.Stderr, "error: markdown: %v\n", err)
			os.Exit(1)
		}
	}
}
