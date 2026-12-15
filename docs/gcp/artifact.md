# artifact (GCP)

API groups: `artifact.gcp.m.upbound.io` (cluster-scoped), `artifact.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_artifact_registry_repository` | `RegistryRepository` | templated | `repository_id` | yes | low | none |
| `google_artifact_registry_repository_iam_member` | `RegistryRepositoryIAMMember` | provider-generated | cloud-generated ID | no | high | none |
