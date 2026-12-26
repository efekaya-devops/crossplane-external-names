package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
)

const upstreamDir = ".upstream"

// requireUpstream skips the test when the upstream trees are not present.
func requireUpstream(t *testing.T) {
	t.Helper()
	if _, err := os.Stat(upstreamDir); err != nil {
		t.Skip("no .upstream directory; nothing to test against")
	}
	for _, p := range providers {
		if _, err := os.Stat(filepath.Join(upstreamDir, p.dir)); err != nil {
			t.Skipf("no %s in .upstream", p.dir)
		}
	}
}

// generated returns the records for one provider, calling generate once per
// provider per test process (the full walk takes seconds; every test would
// otherwise pay it).
var (
	genOnce sync.Once
	genRecs map[string][]Record
	genErr  map[string]error
)

func generated(t *testing.T, short string) []Record {
	t.Helper()
	genOnce.Do(func() {
		genRecs = map[string][]Record{}
		genErr = map[string]error{}
		known, err := loadKnownIssues(filepath.Join("testdata", "known-issues.json"))
		if err != nil {
			for _, p := range providers {
				genErr[p.short] = err
			}
			return
		}
		for _, p := range providers {
			recs, err := generate(upstreamDir, p.dir, p.dir, shippedVersion(p.short), known)
			genRecs[p.short] = recs
			genErr[p.short] = err
		}
	})
	if err := genErr[short]; err != nil {
		t.Fatalf("generate %s: %v", short, err)
	}
	return genRecs[short]
}

// TestGolden compares generated records against hand-checked golden values.
// The golden file was filled by reading the upstream lines directly, not by
// copying generator output.
func TestGolden(t *testing.T) {
	requireUpstream(t)

	raw, err := os.ReadFile(filepath.Join("testdata", "golden.json"))
	if err != nil {
		t.Fatalf("read golden file: %v", err)
	}
	var golden []Record
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatalf("parse golden file: %v", err)
	}
	if len(golden) == 0 {
		t.Fatal("golden file is empty")
	}

	for _, want := range golden {
		short := ""
		for _, p := range providers {
			if p.dir == want.Provider {
				short = p.short
			}
		}
		if short == "" {
			t.Errorf("golden record for unknown provider %q", want.Provider)
			continue
		}
		recs := generated(t, short)
		var got *Record
		for i := range recs {
			if recs[i].TerraformType == want.TerraformType {
				got = &recs[i]
				break
			}
		}
		if got == nil {
			t.Errorf("%s: no generated record for %s", want.Provider, want.TerraformType)
			continue
		}
		compareGolden(t, want, *got)
	}
}

// shippedVersion returns the provider version named in VERSIONS.
func shippedVersion(short string) string {
	versions, err := parseVersions(strings.Join(strings.Fields(defaultVersions), ","))
	if err != nil {
		panic(err)
	}
	return versions[short]
}

// compareGolden checks the fields the golden test cares about.
func compareGolden(t *testing.T, want, got Record) {
	t.Helper()
	fail := func(field string) {
		t.Errorf("%s: %s: got %q, want %q", got.TerraformType, field, fieldOf(got, field), fieldOf(want, field))
	}
	if got.Identity != want.Identity {
		fail("identity")
	}
	if got.ExternalNameIs != want.ExternalNameIs {
		fail("externalNameIs")
	}
	if got.IDTemplate != want.IDTemplate {
		fail("idTemplate")
	}
	if got.Pinnable != want.Pinnable {
		fail("pinnable")
	}
	if got.CloudResourceType != want.CloudResourceType {
		fail("cloudResourceType")
	}
	if got.BaseClass != want.BaseClass {
		fail("baseClass")
	}
	if got, want := strings.Join(got.Overrides, ","), strings.Join(want.Overrides, ","); got != want {
		fail("overrides")
	}
	if got.OverriddenIn != want.OverriddenIn {
		fail("overriddenIn")
	}
	if len(got.KnownIssues) != len(want.KnownIssues) {
		t.Errorf("%s: knownIssues: got %d, want %d", got.TerraformType, len(got.KnownIssues), len(want.KnownIssues))
	}
	if gotTP, wantTP := strings.Join(got.TemplateProblems, " | "), strings.Join(want.TemplateProblems, " | "); gotTP != wantTP {
		t.Errorf("%s: templateProblems: got %q, want %q", got.TerraformType, gotTP, wantTP)
	}
	gotCK, wantCK := kindOf(got.Cluster), kindOf(want.Cluster)
	if gotCK != wantCK {
		t.Errorf("%s: cluster: got %q, want %q", got.TerraformType, gotCK, wantCK)
	}
	gotNK, wantNK := kindOf(got.Namespaced), kindOf(want.Namespaced)
	if gotNK != wantNK {
		t.Errorf("%s: namespaced: got %q, want %q", got.TerraformType, gotNK, wantNK)
	}
}

// TestTemplateProblems checks the raw-template check on records picked from
// both outcomes: one template with an unknown root and four clean templates.
func TestTemplateProblems(t *testing.T) {
	requireUpstream(t)

	type want struct {
		problems int
	}
	cases := []struct {
		short, tfType string
		want          want
	}{
		// "{{ .terraformProviderConfig.project }}" is not a root upstream provides.
		{"gcp", "google_spanner_instance", want{1}},
		// The typo in this one was fixed in provider-upjet-aws v2.11.0.
		{"aws", "aws_lightsail_domain_entry", want{0}},
		// Clean templates: every root is a known one and every .parameters.X
		// is a field of the kind's parameter structs.
		{"aws", "aws_ecs_cluster", want{0}},
		{"azure", "azurerm_linux_web_app", want{0}},
		{"gcp", "google_storage_bucket", want{0}},
	}
	for _, c := range cases {
		recs := generated(t, c.short)
		var found *Record
		for i := range recs {
			if recs[i].TerraformType == c.tfType {
				found = &recs[i]
				break
			}
		}
		if found == nil {
			t.Errorf("%s: no record for %s", c.short, c.tfType)
			continue
		}
		if len(found.TemplateProblems) != c.want.problems {
			t.Errorf("%s: %s: got %d template problems (%v), want %d",
				c.short, c.tfType, len(found.TemplateProblems), found.TemplateProblems, c.want.problems)
		}
	}
}

func fieldOf(r Record, field string) string {
	switch field {
	case "identity":
		return r.Identity
	case "externalNameIs":
		return r.ExternalNameIs
	case "idTemplate":
		return r.IDTemplate
	case "pinnable":
		return fmt.Sprintf("%t", r.Pinnable)
	case "cloudResourceType":
		return r.CloudResourceType
	case "baseClass":
		return r.BaseClass
	case "overrides":
		return strings.Join(r.Overrides, ",")
	case "overriddenIn":
		return r.OverriddenIn
	}
	return ""
}

func kindOf(r *krRef) string {
	if r == nil {
		return "<none>"
	}
	return r.Group + "/" + r.Kind
}

// TestCounts verifies that every Terraform key in the upstream config map
// appears exactly once in the generated output. Keys are extracted from
// config/externalname.go independently of the generator's AST walk.
func TestCounts(t *testing.T) {
	requireUpstream(t)

	for _, p := range providers {
		wantKeys, err := configMapKeys(filepath.Join(upstreamDir, p.dir, "config"), p.prefix)
		if err != nil {
			t.Fatalf("%s: %v", p.short, err)
		}
		recs := generated(t, p.short)

		seen := map[string]int{}
		for _, r := range recs {
			seen[r.TerraformType]++
		}
		for key := range wantKeys {
			switch seen[key] {
			case 0:
				t.Errorf("%s: %s missing from output", p.short, key)
			case 1:
				// ok
			default:
				t.Errorf("%s: %s appears %d times in output", p.short, key, seen[key])
			}
		}
		for key := range seen {
			if _, ok := wantKeys[key]; !ok {
				t.Errorf("%s: output has %s but it is not a config map key", p.short, key)
			}
		}
		t.Logf("%s: %d keys, %d records", p.short, len(wantKeys), len(recs))
	}
}

// configKeyRe matches a map key line in externalname.go.
var configKeyRe = regexp.MustCompile(`^\s*"([a-z][a-z0-9_]*)"\s*:`)

// configMapKeys extracts terraform keys (keys with the provider's terraform
// prefix) from the package-level map literals in config/externalname.go, by
// line scanning, independently of the AST generator.
func configMapKeys(cfgDir, prefix string) (map[string]bool, error) {
	keys := map[string]bool{}
	file := filepath.Join(cfgDir, "externalname.go")
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		if m := configKeyRe.FindStringSubmatch(line); m != nil && strings.HasPrefix(m[1], prefix+"_") {
			keys[m[1]] = true
		}
	}
	return keys, nil
}

// TestRecordsHaveKinds fails when a record has neither a cluster nor a
// namespaced kind: every wired Terraform type has a generated Crossplane kind.
func TestRecordsHaveKinds(t *testing.T) {
	requireUpstream(t)

	for _, p := range providers {
		for _, r := range generated(t, p.short) {
			if r.Cluster == nil && r.Namespaced == nil {
				t.Errorf("%s: %s has no cluster or namespaced kind", p.short, r.TerraformType)
			}
		}
	}
}

// TestOutputSorted verifies records come out sorted by terraformType.
func TestOutputSorted(t *testing.T) {
	requireUpstream(t)
	for _, p := range providers {
		recs := generated(t, p.short)
		names := make([]string, len(recs))
		for i, r := range recs {
			names[i] = r.TerraformType
		}
		sorted := append([]string(nil), names...)
		sort.Strings(sorted)
		for i := range names {
			if names[i] != sorted[i] {
				t.Fatalf("%s: output not sorted by terraformType at index %d", p.short, i)
			}
		}
	}
}

// issueURLRe is the shape of a known-issue URL.
var issueURLRe = regexp.MustCompile(`^https://github\.com/crossplane-contrib/provider-upjet-(azure|aws|gcp)/issues/[0-9]+$`)

// TestKnownIssues checks the known-issues file: it parses, every key is a
// real terraform type of its provider, URLs are well formed and belong to
// the record's provider, and no URL repeats inside one record.
func TestKnownIssues(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "known-issues.json"))
	if err != nil {
		t.Fatalf("read known-issues file: %v", err)
	}
	var known map[string][]KnownIssue
	if err := json.Unmarshal(raw, &known); err != nil {
		t.Fatalf("parse known-issues file: %v", err)
	}
	requireUpstream(t)

	byProvider := map[string]map[string]Record{}
	for _, p := range providers {
		byProvider[p.dir] = map[string]Record{}
		for _, r := range generated(t, p.short) {
			byProvider[p.dir][r.TerraformType] = r
		}
	}

	withIssues := map[string]int{}
	for key, issues := range known {
		if len(issues) == 0 {
			t.Errorf("known-issues: %s has an empty issue list", key)
			continue
		}
		pdir := issueProvider(issues[0].URL)
		rec, ok := byProvider[pdir][key]
		if !ok {
			t.Errorf("known-issues: %q matches no %s record", key, pdir)
			continue
		}
		seen := map[string]bool{}
		for _, iss := range issues {
			if !issueURLRe.MatchString(iss.URL) {
				t.Errorf("known-issues: %s: bad URL %q", key, iss.URL)
			}
			if iss.URL != "" && issueProvider(iss.URL) != rec.Provider {
				t.Errorf("known-issues: %s: URL %q does not belong to %s", key, iss.URL, rec.Provider)
			}
			if iss.State != "open" && iss.State != "closed" {
				t.Errorf("known-issues: %s: bad state %q", key, iss.State)
			}
			if seen[iss.URL] {
				t.Errorf("known-issues: %s: %q repeats", key, iss.URL)
			}
			seen[iss.URL] = true
		}
		withIssues[pdir]++
	}
	want := map[string]int{"provider-upjet-azure": 6, "provider-upjet-aws": 8, "provider-upjet-gcp": 4}
	for _, p := range providers {
		if withIssues[p.dir] != want[p.dir] {
			t.Errorf("%s: %d records with known issues, want %d", p.dir, withIssues[p.dir], want[p.dir])
		}
	}
}

// TestNoRawTemplates verifies no idTemplate leaked raw Go template syntax.
func TestNoRawTemplates(t *testing.T) {
	requireUpstream(t)
	for _, p := range providers {
		for _, r := range generated(t, p.short) {
			if strings.Contains(r.IDTemplate, "{{") || strings.Contains(r.IDTemplate, "ARNTemplate") {
				t.Errorf("%s: %s: idTemplate contains raw template syntax: %q", p.short, r.TerraformType, r.IDTemplate)
			}
		}
	}
}

// TestWiredMaps verifies the record count per provider equals the distinct
// GetTerraformResourceType literals under apis/cluster (the same file filter
// buildAPIIndex uses).
func TestWiredMaps(t *testing.T) {
	requireUpstream(t)

	for _, p := range providers {
		types := wiredTerraformTypes(t, filepath.Join(upstreamDir, p.dir, "apis", "cluster"))
		recs := generated(t, p.short)
		if len(types) != len(recs) {
			t.Errorf("%s: %d wired Terraform types, %d records", p.short, len(types), len(recs))
		}
		for tf := range types {
			found := false
			for _, r := range recs {
				if r.TerraformType == tf {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("%s: wired type %s missing from output", p.short, tf)
			}
		}
	}
}

// wiredTerraformTypes collects the GetTerraformResourceType string literals
// from _terraformed.go files (non-test) under dir.
func wiredTerraformTypes(t *testing.T, dir string) map[string]bool {
	t.Helper()
	types := map[string]bool{}
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, "_terraformed.go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		lines := strings.Split(string(data), "\n")
		for i, line := range lines {
			if !strings.Contains(line, "GetTerraformResourceType() string {") || i+1 >= len(lines) {
				continue
			}
			m := regexp.MustCompile(`return "([a-z0-9_]+)"`).FindStringSubmatch(lines[i+1])
			if m != nil {
				types[m[1]] = true
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", dir, err)
	}
	return types
}

// TestMarkdown verifies the markdown tables: every record appears exactly
// once as a row, class counts sum to the record count, output is
// deterministic, and no HTML tags leak in.
func TestMarkdown(t *testing.T) {
	requireUpstream(t)

	versions := map[string]string{}
	for _, p := range providers {
		versions[p.short] = shippedVersion(p.short)
		generated(t, p.short) // ensure genRecs is filled
	}

	write := func(dir string) {
		t.Helper()
		if err := writeMarkdown(dir, genRecs, versions); err != nil {
			t.Fatalf("writeMarkdown: %v", err)
		}
	}
	dir1, dir2 := t.TempDir(), t.TempDir()
	write(dir1)
	write(dir2)

	readAll := func(dir string) map[string][]byte {
		t.Helper()
		files := map[string][]byte{}
		err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(dir, path)
			if err != nil {
				return err
			}
			files[rel] = data
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", dir, err)
		}
		return files
	}
	files := readAll(dir1)

	// Second run must be byte-identical.
	files2 := readAll(dir2)
	if len(files) != len(files2) {
		t.Fatalf("markdown run 1 has %d files, run 2 has %d", len(files), len(files2))
	}
	for name, data := range files {
		if other, ok := files2[name]; !ok || !bytes.Equal(data, other) {
			t.Errorf("markdown not deterministic: %s", name)
		}
		if !strings.Contains(name, ".md") {
			t.Errorf("unexpected file %s", name)
		}
		for _, bad := range []string{"<br", "<details", "<table"} {
			if strings.Contains(string(data), bad) {
				t.Errorf("%s contains %q", name, bad)
			}
		}
	}

	// The scope label in each group header matches the group name.
	scopeRe := regexp.MustCompile("`([^`]+)` \\((namespaced|cluster-scoped)\\)")
	for name, data := range files {
		if strings.HasSuffix(name, "README.md") {
			continue
		}
		for _, m := range scopeRe.FindAllStringSubmatch(string(data), -1) {
			if ns := strings.HasSuffix(m[1], ".m.upbound.io"); ns != (m[2] == "namespaced") {
				t.Errorf("%s: group %s labelled %s", name, m[1], m[2])
			}
		}
	}

	// Every record appears exactly once as a row in one group file.
	for _, p := range providers {
		for _, r := range generated(t, p.short) {
			row := "| `" + r.TerraformType + "` |"
			count := 0
			for name, data := range files {
				if strings.HasPrefix(name, p.short+"/") && !strings.HasSuffix(name, "README.md") {
					count += strings.Count(string(data), row)
				}
			}
			if count != 1 {
				t.Errorf("%s: %s appears in %d group rows, want 1", p.short, r.TerraformType, count)
			}
		}

		// Class counts in the provider README sum to the record count.
		readme := string(files[p.short+"/README.md"])
		sum := 0
		inIdentity := false
		for _, line := range strings.Split(readme, "\n") {
			switch {
			case strings.HasPrefix(line, "## Identity"):
				inIdentity = true
			case strings.HasPrefix(line, "## "):
				inIdentity = false
			case inIdentity && strings.HasPrefix(line, "| total |"):
				// Summary row, not a class.
			case inIdentity:
				if m := regexp.MustCompile(`^\| [^|]+ \| ([0-9]+) \|$`).FindStringSubmatch(line); m != nil {
					n := 0
					fmt.Sscanf(m[1], "%d", &n)
					sum += n
				}
			}
		}
		if sum != len(generated(t, p.short)) {
			t.Errorf("%s: README identity counts sum to %d, want %d", p.short, sum, len(generated(t, p.short)))
		}
	}
}

// TestSchemaFields verifies the schema describes exactly the fields a record
// can have. The schema forbids other fields, so a missing one makes data invalid.
func TestSchemaFields(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("schema", "record.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Items struct {
			Properties map[string]any `json:"properties"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	fields := map[string]bool{}
	rt := reflect.TypeOf(Record{})
	for i := 0; i < rt.NumField(); i++ {
		name, _, _ := strings.Cut(rt.Field(i).Tag.Get("json"), ",")
		fields[name] = true
		if _, ok := schema.Items.Properties[name]; !ok {
			t.Errorf("schema has no field %q", name)
		}
	}
	for name := range schema.Items.Properties {
		if !fields[name] {
			t.Errorf("schema field %q is not in Record", name)
		}
	}
}

func TestRewriteOrDefault(t *testing.T) {
	got := rewriteTemplate(`{{ or (index .parameters.ref 0).path "/" }},{{ or .parameters.kind "x" }}`)
	if want := "{ref[0].path},{kind}"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestObserveFields pins one example of every way to read the external name,
// and the fields an Observe-only resource needs with it.
func TestObserveFields(t *testing.T) {
	requireUpstream(t)
	want := map[string]struct{ from, fields string }{
		"azurerm_storage_account":                {"template", "resourceGroupName"},
		"azurerm_linux_function_app":             {"id", ""},
		"azurerm_key_vault_secret":               {"id:last:2", "keyVaultId"},
		"azurerm_api_management_certificate":     {"template", "apiManagementName resourceGroupName"},
		"azurerm_cosmosdb_mongo_user_definition": {"", "cosmosMongoDatabaseId"},
		"aws_vpc":                                {"id", "region"},
		"aws_iam_role":                           {"id", ""},
		"aws_kms_alias":                          {"id:trim:alias/", "region"},
		"aws_vpc_endpoint_subnet_association":    {"attributes:vpc_endpoint_id,subnet_id", "region subnetId vpcEndpointId"},
		"google_container_cluster":               {"template", "location project"},
		"google_sql_user":                        {"attributes:name", "host instance"},
	}
	for _, p := range providers {
		for _, r := range generated(t, p.short) {
			w, ok := want[r.TerraformType]
			if !ok {
				continue
			}
			delete(want, r.TerraformType)
			var fields []string
			for _, f := range r.ObserveFields {
				fields = append(fields, f.Field)
			}
			if got := strings.Join(fields, " "); r.ExternalNameFrom != w.from || got != w.fields {
				t.Errorf("%s: from %q fields %q, want %q %q", r.TerraformType, r.ExternalNameFrom, got, w.from, w.fields)
			}
		}
	}
	for tf := range want {
		t.Errorf("%s: no record", tf)
	}
}
