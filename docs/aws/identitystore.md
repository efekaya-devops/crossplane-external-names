# identitystore (AWS)

API groups: `identitystore.aws.m.upbound.io` (cluster-scoped), `identitystore.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_identitystore_group` | `Group` | custom (base: templated) | - | no | medium | none |
| `aws_identitystore_group_membership` | `GroupMembership` | custom (base: templated) | - | no | medium | none |
| `aws_identitystore_user` | `User` | custom (base: templated) | - | no | medium | none |
