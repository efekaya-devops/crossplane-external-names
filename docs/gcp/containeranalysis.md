# containeranalysis (GCP)

API groups: `containeranalysis.gcp.upbound.io` (cluster-scoped), `containeranalysis.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_container_analysis_note` | `Note` | templated | `name` | `projects/{project}/notes/{name}` | yes | low | none |
