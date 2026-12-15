# glacier (AWS)

API groups: `glacier.aws.upbound.io` (cluster-scoped), `glacier.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_glacier_vault` | `Vault` | name | `name` |  | yes | low | none |
| `aws_glacier_vault_lock` | `VaultLock` | custom (base: provider-generated) | - | `{vault_name}` | no | medium | none |
