# neptune (AWS)

API groups: `neptune.aws.m.upbound.io` (cluster-scoped), `neptune.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_neptune_cluster` | `Cluster` | parameter | `cluster_identifier` | yes | low | none |
| `aws_neptune_cluster_endpoint` | `ClusterEndpoint` | custom (base: parameter) | `cluster_endpoint_identifier` | no | medium | none |
| `aws_neptune_cluster_instance` | `ClusterInstance` | parameter | `identifier` | yes | low | none |
| `aws_neptune_cluster_parameter_group` | `ClusterParameterGroup` | name | `name` | yes | low | none |
| `aws_neptune_cluster_snapshot` | `ClusterSnapshot` | parameter | `db_cluster_snapshot_identifier` | yes | low | none |
| `aws_neptune_event_subscription` | `EventSubscription` | name | `name` | yes | low | none |
| `aws_neptune_global_cluster` | `GlobalCluster` | parameter | `global_cluster_identifier` | yes | low | none |
| `aws_neptune_parameter_group` | `ParameterGroup` | name | `name` | yes | low | none |
| `aws_neptune_subnet_group` | `SubnetGroup` | name | `name` | yes | low | none |
