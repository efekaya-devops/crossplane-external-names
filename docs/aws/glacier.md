# glacier (AWS)

API groups: `glacier.aws.m.upbound.io` (cluster-scoped), `glacier.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_glacier_vault` | `Vault` | name | `name` | yes | low | none |
| `aws_glacier_vault_lock` | `VaultLock` | custom (base: provider-generated) | - | no | medium | none |
