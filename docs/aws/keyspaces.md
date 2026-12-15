# keyspaces (AWS)

API groups: `keyspaces.aws.m.upbound.io` (cluster-scoped), `keyspaces.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_keyspaces_keyspace` | `Keyspace` | name | `name` | yes | low | none |
| `aws_keyspaces_table` | `Table` | custom (base: provider-generated) | - | no | medium | none |
