# container (GCP)

API groups: `container.gcp.m.upbound.io` (cluster-scoped), `container.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_container_cluster` | `Cluster` | templated | `name` | yes | low | none |
| `google_container_node_pool` | `NodePool` | templated | `name` | yes | low | none |
| `google_container_registry` | `Registry` | provider-generated | cloud-generated ID | no | high | none |
