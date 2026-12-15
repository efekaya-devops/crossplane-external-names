package main

// Static check of the raw upstream ID template: which roots it reads and, for
// .parameters.X, whether X is a field of the kind's parameter structs. Upstream
// typos are reported, not corrected: idTemplate keeps rendering what upstream
// renders, so an unresolvable field becomes {<no value>}.

import (
	"fmt"
	"go/ast"
	"go/token"
	"sort"
	"strconv"
	"strings"
	"text/template/parse"
)

// templateRoots are the roots the upstream template data provides. A template
// reading any other root renders <no value> for it.
var templateRoots = map[string]bool{
	"external_name": true,
	"parameters":    true,
	"setup":         true,
}

// paramStructSuffixes are the generated structs a template reads
// .parameters.X from.
var paramStructSuffixes = []string{"Parameters", "InitParameters", "Observation"}

// walkFields calls fn for every field reference in a parsed template.
func walkFields(n parse.Node, fn func(*parse.FieldNode)) {
	switch n := n.(type) {
	case *parse.ListNode:
		for _, c := range n.Nodes {
			walkFields(c, fn)
		}
	case *parse.ActionNode:
		walkFields(n.Pipe, fn)
	case *parse.IfNode:
		walkBranch(&n.BranchNode, fn)
	case *parse.RangeNode:
		walkBranch(&n.BranchNode, fn)
	case *parse.WithNode:
		walkBranch(&n.BranchNode, fn)
	case *parse.TemplateNode:
		walkFields(n.Pipe, fn)
	case *parse.PipeNode:
		for _, c := range n.Cmds {
			walkFields(c, fn)
		}
	case *parse.CommandNode:
		for _, a := range n.Args {
			walkFields(a, fn)
		}
	case *parse.FieldNode:
		fn(n)
	}
}

func walkBranch(b *parse.BranchNode, fn func(*parse.FieldNode)) {
	walkFields(b.Pipe, fn)
	walkFields(b.List, fn)
	walkFields(b.ElseList, fn)
}

// templateProblems lists the template fields upstream cannot resolve, in
// template order and without duplicates. params holds the field names of the
// kind's parameter structs; when nil (kind unknown) the parameter check is
// skipped and only roots are reported. A template that does not parse yields
// nothing: there is no source to decide from.
func templateProblems(raw string, params map[string]bool) []string {
	trees, err := parse.Parse("id", raw, "", "", nil)
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(trees))
	for n := range trees {
		names = append(names, n)
	}
	sort.Strings(names)
	var out []string
	seen := map[string]bool{}
	add := func(s string) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, n := range names {
		walkFields(trees[n].Root, func(f *parse.FieldNode) {
			if len(f.Ident) == 0 {
				return
			}
			root := f.Ident[0]
			if !templateRoots[root] {
				add(fmt.Sprintf("unknown root %q (renders as <no value>)", "."+root))
				return
			}
			if root == "parameters" && len(f.Ident) > 1 && params != nil && !params[f.Ident[1]] {
				add(fmt.Sprintf("unknown parameter %q", "."+strings.Join(f.Ident[:2], ".")))
			}
		})
	}
	return out
}

// structParams indexes the field names of one file's parameter structs by kind:
// <Kind>Parameters, <Kind>InitParameters and <Kind>Observation. Templates read
// parameters under the Go field name while tf:"" keeps the Terraform name, so
// a field matches either tag.
func structParams(f *ast.File) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			suffix := ""
			name := unnumber(ts.Name.Name)
			for _, s := range paramStructSuffixes {
				if strings.HasSuffix(name, s) && len(name) > len(s) {
					suffix = s
					break
				}
			}
			if suffix == "" {
				continue
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				continue
			}
			kind := strings.TrimSuffix(name, suffix)
			for _, field := range st.Fields.List {
				for _, name := range tagNames(field.Tag) {
					set := out[kind]
					if set == nil {
						set = map[string]bool{}
						out[kind] = set
					}
					set[name] = true
				}
			}
		}
	}
	return out
}

// unnumber drops the suffix upjet adds to a duplicated struct name:
// SecurityRuleParameters_2 -> SecurityRuleParameters.
func unnumber(name string) string {
	i := strings.LastIndexByte(name, '_')
	if i < 0 {
		return name
	}
	if tail := name[i+1:]; tail != "" && strings.Trim(tail, "0123456789") == "" {
		return name[:i]
	}
	return name
}

// tagNames returns the values of a struct tag's key:"value" parts.
func tagNames(e ast.Expr) []string {
	if e == nil {
		return nil
	}
	bl, ok := e.(*ast.BasicLit)
	if !ok {
		return nil
	}
	s, err := strconv.Unquote(bl.Value)
	if err != nil {
		return nil
	}
	var out []string
	for _, part := range strings.Split(s, " ") {
		_, rest, ok := strings.Cut(part, ":")
		if !ok {
			continue
		}
		name, _, _ := strings.Cut(strings.Trim(rest, `"`), ",")
		if name != "" && name != "-" {
			out = append(out, name)
		}
	}
	return out
}
