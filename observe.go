package main

// What an Observe-only resource needs: where the external name is found in a
// Terraform state, and which spec.forProvider fields identify the resource.

import (
	"go/ast"
	"go/token"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// ObserveField is one spec.forProvider field and its Terraform attribute.
type ObserveField struct {
	Field     string `json:"field"`
	Terraform string `json:"terraform"`
}

// paramField is one top-level field of a kind's Parameters struct.
type paramField struct {
	ObserveField
	required bool
}

// externalNameFromFunc says how the provider's own helpers read the external
// name from a state. The values are described in schema/record.schema.json;
// {args} stands for the literal arguments of the call.
var externalNameFromFunc = map[string]string{
	// aws
	"identifierFromProviderWithDefaultStub":       "id",
	"iamPolicy":                                   "id:last:1",
	"kmsAlias":                                    "id:trim:alias/",
	"s3BucketIdentifier":                          "attributes:bucket",
	"frameworkNameAsIdentifier":                   "attributes:name",
	"cloudfrontKeyValueStore":                     "attributes:name",
	"frameworkParameterAsIdentifier":              "attributes:{args}",
	"frameworkComputedIdentifierWithStubRead":     "attributes:{args}",
	"frameworkComputedIdentifierReadByParameters": "attributes:{args}",
	"FrameworkResourceWithComputedIdentifier":     "attributes:{args}",
	"bedrockAgentCoreTokenVaultCMK":               "attributes:token_vault_id",
	"vpcEndpointAssociationIdentifier":            "attributes:vpc_endpoint_id,{args}",
	"FormattedIdentifierUserDefinedNameLast":      "template",
	// azure
	"keyVaultURLIDConf":                             "id:last:2",
	"keyVaultURLIDWithoutVersionConfFn":             "id:last:1",
	"managedHSMKeyExternalName":                     "id:last:1",
	"managedHSMAuthorizationExternalName":           "id:last:1",
	"policyDefinitionExternalName":                  "id:last:1",
	"storageBlob":                                   "id:last:1",
	"storageDataLakeGen2Filesystem":                 "id:last:1",
	"aiFoundryProjectExternalName":                  "id:last:1",
	"mssqlManagedInstanceFailoverGroupExternalName": "id:last:1",
	"apiManagementSubscription":                     "id:last:1",
	"networkSecurityPerimeterAssociation":           "id:last:1",
	"redisLinkedServer":                             "id",
	"keyVaultAccessPolicy":                          "attributes:object_id,application_id",
	// gcp
	"serviceAccount":                    "attributes:account_id",
	"managedKafkaACL":                   "attributes:acl_id",
	"apigeeKeystoresAliasesKeyCertFile": "id:last:1",
}

// externalNameFromType is for the types whose configurator, not a named
// helper, reads the external name.
var externalNameFromType = map[string]string{
	"aws_ecs_cluster": "id:last:1",
	"google_sql_user": "attributes:name",
}

// observeFieldsOfType are identifying fields only a configurator reads.
var observeFieldsOfType = map[string][]string{
	"google_sql_user":                      {"instance", "host"},
	"aws_securityhub_product_subscription": {"product_arn"},
}

// externalNameFrom returns how to read the external name from a Terraform
// state, or "" when this dataset does not know.
func externalNameFrom(r *Record) string {
	if v, ok := externalNameFromType[r.TerraformType]; ok {
		return v
	}
	if r.UpstreamFunc == "apiGatewayFormattedIdentifier" && len(r.UpstreamArgs) > 1 {
		return "attributes:" + strings.Join(r.UpstreamArgs[1:], ",")
	}
	if v, ok := externalNameFromFunc[r.UpstreamFunc]; ok && r.OverriddenIn == "" {
		if strings.Contains(v, "{args}") {
			if len(r.UpstreamArgs) == 0 {
				return ""
			}
			v = strings.ReplaceAll(v, "{args}", r.UpstreamArgs[0])
		}
		return v
	}
	for _, o := range r.Overrides {
		if o == "GetExternalNameFn" || o == "ExternalName" {
			return ""
		}
	}
	class := r.Identity
	if class == "custom" {
		class = r.BaseClass
	}
	switch class {
	case "name", "parameter", "provider-generated":
		return "id"
	case "templated":
		switch {
		case r.IDTemplate == "":
			return ""
		case strings.Contains(r.IDTemplate, "{name}"):
			return "template"
		}
		return "id" // the template does not use the external name
	}
	return ""
}

var (
	placeholderRe = regexp.MustCompile(`\{(?:param\.)?(\w+)[^}]*\}`)
	paramReadRe   = regexp.MustCompile(`\.parameters\.(\w+)`)
)

// observeFields lists the forProvider fields that identify a resource: what
// the API requires, and what the provider reads to build the cloud ID.
func (pp *providerParse) observeFields(r *Record, fields []paramField) []ObserveField {
	read := map[string]bool{}
	for _, f := range observeFieldsOfType[r.TerraformType] {
		read[f] = true
	}
	for _, m := range placeholderRe.FindAllStringSubmatch(strings.ReplaceAll(r.IDTemplate, "{name}", ""), -1) {
		read[m[1]] = true
	}
	if list, ok := strings.CutPrefix(r.ExternalNameFrom, "attributes:"); ok {
		for _, f := range strings.Split(list, ",") {
			read[f] = true
		}
	}
	if _, ok := pp.helperFns[r.UpstreamFunc]; ok {
		for _, a := range r.UpstreamArgs {
			read[a] = true
		}
		pp.helperReads(r.UpstreamFunc, read, map[string]bool{})
	}
	var out []ObserveField
	for _, f := range fields {
		if f.required || read[f.Terraform] {
			out = append(out, f.ObserveField)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Field < out[j].Field })
	return out
}

// helperReads collects the parameters a helper and the helpers it calls read:
// parameters["x"], .parameters.x in a template, and IdentifierFields.
func (pp *providerParse) helperReads(name string, read, visited map[string]bool) {
	fd, ok := pp.helperFns[name]
	if !ok || visited[name] {
		return
	}
	visited[name] = true
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.IndexExpr:
			if id, ok := n.X.(*ast.Ident); ok && id.Name != "base" && id.Name != "tfstate" && id.Name != "tfState" {
				if s, ok := literalString(n.Index); ok {
					read[s] = true
				}
			}
		case *ast.AssignStmt:
			if sel, ok := n.Lhs[0].(*ast.SelectorExpr); ok && sel.Sel.Name == "IdentifierFields" {
				if cl, ok := n.Rhs[0].(*ast.CompositeLit); ok {
					for _, e := range cl.Elts {
						if s, ok := literalString(e); ok {
							read[s] = true
						}
					}
				}
			}
		case *ast.BasicLit:
			if n.Kind == token.STRING {
				for _, m := range paramReadRe.FindAllStringSubmatch(n.Value, -1) {
					read[m[1]] = true
				}
			}
		case *ast.CallExpr:
			if id, ok := n.Fun.(*ast.Ident); ok {
				pp.helperReads(id.Name, read, visited)
			}
		}
		return true
	})
}

// parameterFields returns the top-level spec.forProvider fields per kind in a
// types file. The file must be parsed with comments. The struct is found
// through <Kind>Spec.ForProvider, because upjet numbers clashing names.
func parameterFields(f *ast.File) map[string][]paramField {
	structs := map[string]*ast.StructType{}
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			if ts, ok := spec.(*ast.TypeSpec); ok {
				if st, ok := ts.Type.(*ast.StructType); ok {
					structs[ts.Name.Name] = st
				}
			}
		}
	}
	out := map[string][]paramField{}
	for name, st := range structs {
		kind, ok := strings.CutSuffix(name, "Spec")
		if !ok {
			continue
		}
		for _, fl := range st.Fields.List {
			if len(fl.Names) != 1 || fl.Names[0].Name != "ForProvider" {
				continue
			}
			if id, ok := fl.Type.(*ast.Ident); ok && structs[id.Name] != nil {
				out[kind] = structFields(structs[id.Name])
			}
		}
	}
	return out
}

func structFields(st *ast.StructType) []paramField {
	var out []paramField
	for _, fl := range st.Fields.List {
		if fl.Tag == nil {
			continue
		}
		raw, err := strconv.Unquote(fl.Tag.Value)
		if err != nil {
			continue
		}
		tag := reflect.StructTag(raw)
		field, _, _ := strings.Cut(tag.Get("json"), ",")
		tf, _, _ := strings.Cut(tag.Get("tf"), ",")
		if field != "" && tf != "" && tf != "-" {
			out = append(out, paramField{ObserveField{field, tf}, required(fl.Doc)})
		}
	}
	return out
}

func required(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	for _, c := range doc.List {
		if strings.TrimSpace(strings.TrimPrefix(c.Text, "//")) == "+kubebuilder:validation:Required" {
			return true
		}
	}
	return false
}
