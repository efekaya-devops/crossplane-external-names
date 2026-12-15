# dsql (AWS)

API groups: `dsql.aws.upbound.io` (cluster-scoped), `dsql.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_dsql_cluster` | `Cluster` | computed | `identifier` |  | no | medium | none |
| `aws_dsql_cluster_peering` | `ClusterPeering` | custom (base: provider-generated) | - |  | no | medium | none |
