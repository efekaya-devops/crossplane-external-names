# timestreamwrite (AWS)

API groups: `timestreamwrite.aws.m.upbound.io` (cluster-scoped), `timestreamwrite.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_timestreamwrite_database` | `Database` | parameter | `database_name` | yes | low | none |
| `aws_timestreamwrite_table` | `Table` | templated | - | no | low | none |
