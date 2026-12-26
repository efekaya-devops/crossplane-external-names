# keyspaces (AWS)

API groups: `keyspaces.aws.upbound.io` (cluster-scoped), `keyspaces.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_keyspaces_keyspace` | `Keyspace` | name | `name` |  | yes | low | none |
| `aws_keyspaces_table` | `Table` | custom (base: provider-generated) | - | `{keyspace_name}/{table_name}` | no | medium | none |
