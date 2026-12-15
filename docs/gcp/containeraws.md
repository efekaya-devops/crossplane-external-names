# containeraws (GCP)

API groups: `containeraws.gcp.m.upbound.io` (cluster-scoped), `containeraws.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_container_aws_cluster` | `Cluster` | templated | `name` | yes | low | none |
| `google_container_aws_node_pool` | `NodePool` | templated | `name` | yes | low | none |
