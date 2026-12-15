# containerattached (GCP)

API groups: `containerattached.gcp.upbound.io` (cluster-scoped), `containerattached.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_container_attached_cluster` | `Cluster` | templated | `name` | `projects/{project}/locations/{location}/attachedClusters/{name}` | yes | low | none |
