# artifact (GCP)

API groups: `artifact.gcp.upbound.io` (cluster-scoped), `artifact.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_artifact_registry_repository` | `RegistryRepository` | templated | `repository_id` | `projects/{project}/locations/{location}/repositories/{name}` | yes | low | none |
| `google_artifact_registry_repository_iam_member` | `RegistryRepositoryIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
