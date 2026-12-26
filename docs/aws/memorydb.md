# memorydb (AWS)

API groups: `memorydb.aws.upbound.io` (cluster-scoped), `memorydb.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_memorydb_acl` | `ACL` | name | `name` |  | yes | low | none |
| `aws_memorydb_cluster` | `Cluster` | name | `name` |  | yes | low | none |
| `aws_memorydb_multi_region_cluster` | `MultiRegionCluster` | computed | `multi_region_cluster_name` |  | no | medium | none |
| `aws_memorydb_parameter_group` | `ParameterGroup` | name | `name` |  | yes | low | none |
| `aws_memorydb_snapshot` | `Snapshot` | name | `name` |  | yes | low | none |
| `aws_memorydb_subnet_group` | `SubnetGroup` | name | `name` |  | yes | low | none |
| `aws_memorydb_user` | `User` | parameter | `user_name` |  | yes | low | none |
