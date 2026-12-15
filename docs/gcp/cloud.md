# cloud (GCP)

API groups: `cloud.gcp.upbound.io` (cluster-scoped), `cloud.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_cloud_ids_endpoint` | `IdsEndpoint` | provider-generated | cloud-generated ID |  | no | high | none |
