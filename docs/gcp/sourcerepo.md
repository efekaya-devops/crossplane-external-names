# sourcerepo (GCP)

API groups: `sourcerepo.gcp.m.upbound.io` (cluster-scoped), `sourcerepo.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_sourcerepo_repository` | `Repository` | templated | `name` | yes | low | none |
| `google_sourcerepo_repository_iam_member` | `RepositoryIAMMember` | provider-generated | cloud-generated ID | no | high | none |
