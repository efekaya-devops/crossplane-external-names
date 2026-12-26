# elasticache (AWS)

API groups: `elasticache.aws.upbound.io` (cluster-scoped), `elasticache.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_elasticache_cluster` | `Cluster` | parameter | `cluster_id` |  | yes | low | none |
| `aws_elasticache_global_replication_group` | `GlobalReplicationGroup` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_elasticache_parameter_group` | `ParameterGroup` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_elasticache_replication_group` | `ReplicationGroup` | parameter | `replication_group_id` |  | yes | low | none |
| `aws_elasticache_serverless_cache` | `ServerlessCache` | name | `name` |  | yes | low | none |
| `aws_elasticache_subnet_group` | `SubnetGroup` | name | `name` |  | yes | low | none |
| `aws_elasticache_user` | `User` | parameter | `user_id` |  | yes | low | none |
| `aws_elasticache_user_group` | `UserGroup` | parameter | `user_group_id` |  | yes | low | none |
