package main

// Markdown tables rendered from the generated dataset: one file per API
// group per provider, a per-provider README, and a top-level README.
// Output is deterministic: no dates, everything sorted.

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// providerDisplay is the human name of each provider short key.
var providerDisplay = map[string]string{
	"azure": "Azure",
	"aws":   "AWS",
	"gcp":   "GCP",
}

// groupLabel is the first dot-separated label of an API group, e.g.
// "web.azure.upbound.io" -> "web".
func groupLabel(ref *krRef) string {
	if ref == nil {
		return ""
	}
	label := ref.Group
	if i := strings.Index(label, "."); i >= 0 {
		label = label[:i]
	}
	return label
}

// esc escapes pipes so a cell can never break the table row.
func esc(s string) string {
	return strings.ReplaceAll(s, "|", `\|`)
}

// issueShort is the link label for an issue URL, e.g. "azure#650".
func issueShort(url string) string {
	p := issueProvider(url)
	if p == "" {
		return url
	}
	// p is the provider dir, e.g. provider-upjet-azure; shorten it.
	short := strings.TrimPrefix(strings.TrimPrefix(p, "provider-upjet-"), "provider-")
	if i := strings.LastIndex(url, "/"); i >= 0 {
		return short + "#" + url[i+1:]
	}
	return short
}

func issuesCell(r Record) string {
	parts := make([]string, 0, len(r.KnownIssues)+len(r.TemplateProblems))
	for _, iss := range r.KnownIssues {
		parts = append(parts, fmt.Sprintf("[%s](%s) %s", issueShort(iss.URL), iss.URL, iss.State))
	}
	for _, prob := range r.TemplateProblems {
		parts = append(parts, "⚠ template problem: "+prob)
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, "; ")
}

func externalNameCell(r Record) string {
	switch {
	case r.ExternalNameIs == "":
		return "-"
	case r.ExternalNameIs == "cloud-generated ID":
		return "cloud-generated ID"
	default:
		return "`" + esc(r.ExternalNameIs) + "`"
	}
}

func identityCell(r Record) string {
	if r.Identity == "custom" && r.BaseClass != "" {
		return "custom (base: " + r.BaseClass + ")"
	}
	return r.Identity
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// writeMarkdown writes all markdown tables into dir.
func writeMarkdown(dir string, records map[string][]Record, versions map[string]string) error {
	for _, p := range providers {
		recs, ok := records[p.short]
		if !ok {
			continue
		}
		if err := writeProviderMarkdown(dir, p.short, p.dir, versions[p.short], recs); err != nil {
			return err
		}
	}
	if err := writeTopMarkdown(dir, records, versions); err != nil {
		return err
	}
	return nil
}

// writeProviderMarkdown writes docs/<short>/<group>.md per API group plus
// docs/<short>/README.md.
func writeProviderMarkdown(dir, short, pdir, version string, recs []Record) error {
	byGroup := map[string][]Record{}
	labels := map[string]map[string]bool{} // group label -> group names
	for _, r := range recs {
		label := groupLabel(r.Cluster)
		if label == "" {
			label = groupLabel(r.Namespaced)
		}
		if label == "" {
			continue
		}
		byGroup[label] = append(byGroup[label], r)
		if labels[label] == nil {
			labels[label] = map[string]bool{}
		}
		if r.Cluster != nil {
			labels[label][r.Cluster.Group] = true
		}
		if r.Namespaced != nil {
			labels[label][r.Namespaced.Group] = true
		}
	}
	groups := make([]string, 0, len(byGroup))
	for g := range byGroup {
		groups = append(groups, g)
	}
	sort.Strings(groups)

	for _, g := range groups {
		// Group names, sorted, split into cluster-scoped and namespaced.
		names := make([]string, 0, len(labels[g]))
		for n := range labels[g] {
			names = append(names, n)
		}
		// Cluster-scoped first; namespaced groups are <label>.<cloud>.m.upbound.io.
		isNS := func(n string) bool { return strings.HasSuffix(n, ".m.upbound.io") }
		sort.Slice(names, func(i, j int) bool {
			if isNS(names[i]) != isNS(names[j]) {
				return !isNS(names[i])
			}
			return names[i] < names[j]
		})
		parts := make([]string, 0, len(names))
		for _, n := range names {
			if isNS(n) {
				parts = append(parts, "`"+n+"` (namespaced)")
			} else {
				parts = append(parts, "`"+n+"` (cluster-scoped)")
			}
		}
		var b strings.Builder
		fmt.Fprintf(&b, "# %s (%s)\n\n", g, providerDisplay[short])
		fmt.Fprintf(&b, "API groups: %s. Source: %s %s.\n\n", strings.Join(parts, ", "), pdir, version)
		b.WriteString("| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |\n")
		b.WriteString("|---|---|---|---|---|---|---|---|\n")
		for _, r := range byGroup[g] {
			kind := ""
			if r.Cluster != nil {
				kind = r.Cluster.Kind
			} else if r.Namespaced != nil {
				kind = r.Namespaced.Kind
			}
			tmpl := ""
			if r.IDTemplate != "" {
				tmpl = "`" + esc(r.IDTemplate) + "`"
			}
			fmt.Fprintf(&b, "| `%s` | `%s` | %s | %s | %s | %s | %s | %s |\n",
				esc(r.TerraformType), esc(kind), esc(identityCell(r)),
				externalNameCell(r), tmpl, yesNo(r.Pinnable), esc(r.WedgeRisk), esc(issuesCell(r)))
		}
		path := filepath.Join(dir, short, g+".md")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
			return err
		}
	}

	// Provider README.
	counts := map[string]int{}
	for _, r := range recs {
		counts[r.Identity]++
	}
	classes := sortedKeys(counts)
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", providerDisplay[short])
	fmt.Fprintf(&b, "%d records, generated from %s %s, one file per API group.\n\n", len(recs), pdir, version)
	b.WriteString("## Identity\n\n")
	b.WriteString("| Identity | Records |\n")
	b.WriteString("|---|---|\n")
	for _, c := range classes {
		fmt.Fprintf(&b, "| %s | %d |\n", c, counts[c])
	}
	fmt.Fprintf(&b, "| total | %d |\n", len(recs))
	b.WriteString("\n## API groups\n\n")
	b.WriteString("| API group | Records |\n")
	b.WriteString("|---|---|\n")
	for _, g := range groups {
		fmt.Fprintf(&b, "| [%s](%s.md) | %d |\n", g, g, len(byGroup[g]))
	}
	path := filepath.Join(dir, short, "README.md")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// writeTopMarkdown writes docs/README.md.
func writeTopMarkdown(dir string, records map[string][]Record, versions map[string]string) error {
	var b strings.Builder
	b.WriteString("# crossplane-external-names\n\n")
	b.WriteString("This dataset describes how each Crossplane managed resource derives its\n")
	b.WriteString("cloud identity, read statically from the upstream upjet provider source.\n")
	b.WriteString("Each provider has a table of every record and its identity class.\n\n")
	for _, p := range providers {
		recs := records[p.short]
		fmt.Fprintf(&b, "- [%s](%s/README.md) — %s %s, %d records\n",
			providerDisplay[p.short], p.short, p.dir, versions[p.short], len(recs))
	}
	b.WriteString("\n## Identity classes\n\n")
	b.WriteString("- **name**: the external name *is* the resource's name in the cloud.\n")
	b.WriteString("  Losing the name loses the resource reference, but names are usually\n")
	b.WriteString("  unique enough to find it again. Low wedge risk.\n")
	b.WriteString("- **templated**: the cloud ID is a template over the name plus a few\n")
	b.WriteString("  configuration values (subscription, resource group, project,\n")
	b.WriteString("  parameters). The template is recorded in `idTemplate` with\n")
	b.WriteString("  `{placeholder}` tokens, and the Azure ARM type in\n")
	b.WriteString("  `cloudResourceType`. Low wedge risk.\n")
	b.WriteString("- **parameter**: the external name is a Terraform *parameter* value.\n")
	b.WriteString("  Recoverable from the manifest. Low wedge risk.\n")
	b.WriteString("- **provider-generated**: the cloud assigns the ID; the provider just\n")
	b.WriteString("  records it. If the provider loses it, the resource wedges and must be\n")
	b.WriteString("  looked up in the cloud. High wedge risk.\n")
	b.WriteString("- **computed**: the ID is computed by a framework resource hook.\n")
	b.WriteString("  Medium wedge risk.\n")
	b.WriteString("- **custom**: the provider wraps one of the above in its own code;\n")
	b.WriteString("  `baseClass` is the underlying class, and the ID may be rebuilt from\n")
	b.WriteString("  other fields. Medium wedge risk.\n")
	b.WriteString("\n## How to read the tables\n\n")
	b.WriteString("**Identity** is the class from the list above; `custom` records also\n")
	b.WriteString("carry the underlying `baseClass`.\n\n")
	b.WriteString("**External-name is** says what the annotation value is: the resource\n")
	b.WriteString("name, a parameter, or the cloud-generated ID. A dash means no single\n")
	b.WriteString("field: the provider builds the ID in its own code or from several fields.\n\n")
	b.WriteString("**ID template** is the cloud ID as the provider builds it. `{name}` is the\n")
	b.WriteString("external name (see the [open points](../README.md#open-points) for\n")
	b.WriteString("parameters that are literally called `name`); other `{x}` tokens are\n")
	b.WriteString("resource parameters, and `{subscriptionId}`, `{project}`, `{region}`,\n")
	b.WriteString("`{partition}` and `{accountId}` come from the provider configuration.\n")
	b.WriteString("Empty when the ID is not built from a template.\n\n")
	b.WriteString("**Pinnable** means the annotation can be set before create and takes\n")
	b.WriteString("effect as the cloud name. It is always `no` for `custom` records.\n\n")
	b.WriteString("**Wedge risk** is how badly a lost external-name annotation hurts.\n\n")
	b.WriteString("**Known issues** links to upstream GitHub issues with their state at\n")
	b.WriteString("the time of writing.\n\n")
	b.WriteString("## Source\n\n")
	fmt.Fprintf(&b, "Generated from crossplane-contrib provider-upjet-azure %s,\n", versions["azure"])
	fmt.Fprintf(&b, "provider-upjet-aws %s and provider-upjet-gcp %s (Apache-2.0). The\n", versions["aws"], versions["gcp"])
	b.WriteString("dataset itself is Apache-2.0 — see [LICENSE](../LICENSE).\n")
	return os.WriteFile(filepath.Join(dir, "README.md"), []byte(b.String()), 0o644)
}

// sortedKeys returns the map keys in sorted order.
func sortedKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
