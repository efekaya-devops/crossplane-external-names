# datafusion (GCP)

API groups: `datafusion.gcp.upbound.io` (cluster-scoped), `datafusion.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_data_fusion_instance` | `Instance` | templated | `name` | `projects/{project}/locations/{region}/instances/{name}` | yes | low | none |
