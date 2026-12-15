# dax (AWS)

API groups: `dax.aws.m.upbound.io` (cluster-scoped), `dax.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_dax_cluster` | `Cluster` | parameter | `cluster_name` | yes | low | none |
| `aws_dax_parameter_group` | `ParameterGroup` | name | `name` | yes | low | none |
| `aws_dax_subnet_group` | `SubnetGroup` | name | `name` | yes | low | none |
