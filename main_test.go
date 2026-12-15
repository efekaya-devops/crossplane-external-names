package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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
		for _, p := range providers {
			recs, err := generate(upstreamDir, p.dir, p.dir, goldenVersion(p.short))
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
