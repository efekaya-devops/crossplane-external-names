# rds (AWS)

API groups: `rds.aws.upbound.io` (cluster-scoped), `rds.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_db_cluster_snapshot` | `ClusterSnapshot` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_db_event_subscription` | `EventSubscription` | name | `name` |  | yes | low | none |
| `aws_db_instance` | `Instance` | provider-generated | cloud-generated ID |  | no | high | [aws#1346](https://github.com/crossplane-contrib/provider-upjet-aws/issues/1346) closed; [aws#2232](https://github.com/crossplane-contrib/provider-upjet-aws/issues/2232) closed |
| `aws_db_instance_automated_backups_replication` | `DBInstanceAutomatedBackupsReplication` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_db_instance_role_association` | `InstanceRoleAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_db_option_group` | `OptionGroup` | name | `name` |  | yes | low | none |
| `aws_db_parameter_group` | `ParameterGroup` | name | `name` |  | yes | low | none |
| `aws_db_proxy` | `Proxy` | name | `name` |  | yes | low | none |
| `aws_db_proxy_default_target_group` | `ProxyDefaultTargetGroup` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_db_proxy_endpoint` | `ProxyEndpoint` | templated | `db_proxy_endpoint_name` | `{db_proxy_name}/{name}` | yes | low | [aws#2195](https://github.com/crossplane-contrib/provider-upjet-aws/issues/2195) closed |
| `aws_db_proxy_target` | `ProxyTarget` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_db_snapshot` | `Snapshot` | parameter | `db_snapshot_identifier` |  | yes | low | none |
| `aws_db_snapshot_copy` | `DBSnapshotCopy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_db_subnet_group` | `SubnetGroup` | name | `name` |  | yes | low | none |
| `aws_rds_cluster` | `Cluster` | parameter | `cluster_identifier` |  | yes | low | none |
| `aws_rds_cluster_activity_stream` | `ClusterActivityStream` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_rds_cluster_endpoint` | `ClusterEndpoint` | parameter | `cluster_endpoint_identifier` |  | yes | low | none |
| `aws_rds_cluster_instance` | `ClusterInstance` | parameter | `identifier` |  | yes | low | none |
| `aws_rds_cluster_parameter_group` | `ClusterParameterGroup` | name | `name` |  | yes | low | none |
| `aws_rds_cluster_role_association` | `ClusterRoleAssociation` | custom (base: provider-generated) | - | `{db_cluster_identifier},{role_arn}` | no | medium | none |
| `aws_rds_global_cluster` | `GlobalCluster` | parameter | `global_cluster_identifier` |  | yes | low | none |
| `aws_rds_instance_state` | `InstanceState` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_rds_integration` | `Integration` | custom (base: provider-generated) | - |  | no | medium | none |
