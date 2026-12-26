# timestreamwrite (AWS)

API groups: `timestreamwrite.aws.upbound.io` (cluster-scoped), `timestreamwrite.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_timestreamwrite_database` | `Database` | parameter | `database_name` |  | yes | low | none |
| `aws_timestreamwrite_table` | `Table` | templated | - | `{table_name}:{database_name}` | no | low | none |
