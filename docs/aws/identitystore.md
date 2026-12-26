# identitystore (AWS)

API groups: `identitystore.aws.upbound.io` (cluster-scoped), `identitystore.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_identitystore_group` | `Group` | custom (base: templated) | - | `{identity_store_id}/{name}` | no | medium | none |
| `aws_identitystore_group_membership` | `GroupMembership` | custom (base: templated) | - | `{identity_store_id}/{name}` | no | medium | none |
| `aws_identitystore_user` | `User` | custom (base: templated) | - | `{identity_store_id}/{name}` | no | medium | none |
