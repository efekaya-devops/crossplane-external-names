package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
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

	// Generate once per provider.
	generated := map[string][]Record{}
	for _, p := range providers {
		recs, err := generate(upstreamDir, p.dir, p.dir, goldenVersion(p.short))
		if err != nil {
			t.Fatalf("generate %s: %v", p.short, err)
		}
		generated[p.dir] = recs
	}

	for _, want := range golden {
		recs, ok := generated[want.Provider]
		if !ok {
			t.Errorf("golden record for unknown provider %q", want.Provider)
			continue
		}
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

// goldenVersion maps a provider short name to its golden providerVersion.
func goldenVersion(short string) string {
	switch short {
	case "azure":
		return "v3.0.0"
	case "aws":
		return "v2.10.0"
	case "gcp":
		return "v3.2.0"
	}
	return ""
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
	if got.Tested != want.Tested {
		fail("tested")
	}
	if got.CloudResourceType != want.CloudResourceType {
		fail("cloudResourceType")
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
	case "tested":
		return fmt.Sprintf("%t", r.Tested)
	case "cloudResourceType":
		return r.CloudResourceType
	}
	return ""
}

func kindOf(r *krRef) string {
	if r == nil {
		return "<none>"
	}
	return r.Group + "/" + r.Kind
}

// TestCounts verifies that every Terraform key in the upstream config maps
// appears exactly once in the generated output. Keys are extracted from the
// externalname*.go files independently of the generator's AST walk.
func TestCounts(t *testing.T) {
	requireUpstream(t)

	for _, p := range providers {
		wantKeys, err := configMapKeys(filepath.Join(upstreamDir, p.dir, "config"), p.prefix)
		if err != nil {
			t.Fatalf("%s: %v", p.short, err)
		}
		recs, err := generate(upstreamDir, p.dir, p.dir, goldenVersion(p.short))
		if err != nil {
			t.Fatalf("%s: generate: %v", p.short, err)
		}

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

// configKeyRe matches a map key line in an externalname file.
var configKeyRe = regexp.MustCompile(`^\s*"([a-z][a-z0-9_]*)"\s*:`)

// configMapKeys extracts terraform keys (keys with the provider's terraform
// prefix) from package-level map literals in externalname*.go files, by line
// scanning, independently of the AST generator.
func configMapKeys(cfgDir, prefix string) (map[string]bool, error) {
	keys := map[string]bool{}
	files, err := filepath.Glob(filepath.Join(cfgDir, "externalname*.go"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no externalname*.go files in %s", cfgDir)
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		for _, line := range strings.Split(string(data), "\n") {
			if m := configKeyRe.FindStringSubmatch(line); m != nil && strings.HasPrefix(m[1], prefix+"_") {
				keys[m[1]] = true
			}
		}
	}
	return keys, nil
}

// TestRecordsHaveKinds logs records that lack both a cluster and a namespaced
// kind. A record only lacks kinds when its Terraform type has no
// zz_*_terraformed.go file; when a zz file does exist the record is an
// error.
func TestRecordsHaveKinds(t *testing.T) {
	requireUpstream(t)

	for _, p := range providers {
		recs, err := generate(upstreamDir, p.dir, p.dir, goldenVersion(p.short))
		if err != nil {
			t.Fatalf("%s: %v", p.short, err)
		}
		for _, r := range recs {
			if r.Cluster != nil || r.Namespaced != nil {
				continue
			}
			has, err := hasZZFile(p.dir, r.TerraformType)
			if err != nil {
				t.Fatalf("%s: %v", p.short, err)
			}
			if has {
				t.Errorf("%s: %s has no cluster or namespaced kind but a zz file exists", p.short, r.TerraformType)
			} else {
				t.Logf("%s: %s has no zz file; no kind expected", p.short, r.TerraformType)
			}
		}
	}
}

// hasZZFile reports whether any zz_*_terraformed.go under the provider's
// apis tree returns the given Terraform type.
func hasZZFile(dir, tf string) (bool, error) {
	root := filepath.Join(upstreamDir, dir, "apis")
	needle := `return "` + tf + `"`
	found := false
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				// apis tree missing entirely: no zz files.
				return filepath.SkipAll
			}
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, "_terraformed.go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.Contains(string(data), needle) {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	return found, nil
}

// TestOutputSorted verifies records come out sorted by terraformType.
func TestOutputSorted(t *testing.T) {
	requireUpstream(t)
	for _, p := range providers {
		recs, err := generate(upstreamDir, p.dir, p.dir, goldenVersion(p.short))
		if err != nil {
			t.Fatalf("%s: %v", p.short, err)
		}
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
