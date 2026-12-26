# docdb (AWS)

API groups: `docdb.aws.upbound.io` (cluster-scoped), `docdb.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_docdb_cluster` | `Cluster` | parameter | `cluster_identifier` |  | yes | low | none |
| `aws_docdb_cluster_instance` | `ClusterInstance` | parameter | `identifier` |  | yes | low | none |
| `aws_docdb_cluster_parameter_group` | `ClusterParameterGroup` | name | `name` |  | yes | low | none |
| `aws_docdb_cluster_snapshot` | `ClusterSnapshot` | parameter | `db_cluster_snapshot_identifier` |  | yes | low | none |
| `aws_docdb_event_subscription` | `EventSubscription` | name | `name` |  | yes | low | none |
| `aws_docdb_global_cluster` | `GlobalCluster` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_docdb_subnet_group` | `SubnetGroup` | name | `name` |  | yes | low | none |
