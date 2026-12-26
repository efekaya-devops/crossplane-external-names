# timestreaminfluxdb (AWS)

API groups: `timestreaminfluxdb.aws.upbound.io` (cluster-scoped), `timestreaminfluxdb.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_timestreaminfluxdb_db_cluster` | `DBCluster` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_timestreaminfluxdb_db_instance` | `DBInstance` | custom (base: provider-generated) | - |  | no | medium | none |
