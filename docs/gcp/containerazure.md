# containerazure (GCP)

API groups: `containerazure.gcp.m.upbound.io` (cluster-scoped), `containerazure.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_container_azure_client` | `Client` | templated | `name` | yes | low | none |
| `google_container_azure_cluster` | `Cluster` | templated | `name` | yes | low | none |
| `google_container_azure_node_pool` | `NodePool` | templated | `name` | yes | low | none |
