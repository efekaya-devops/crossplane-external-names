# sourcerepo (GCP)

API groups: `sourcerepo.gcp.upbound.io` (cluster-scoped), `sourcerepo.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_sourcerepo_repository` | `Repository` | templated | `name` | `{<no value>}/repos/{name}` | yes | low | ⚠ template problem: unknown root ".terraformProviderConfig" (renders as <no value>) |
| `google_sourcerepo_repository_iam_member` | `RepositoryIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
