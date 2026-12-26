# backup (AWS)

API groups: `backup.aws.upbound.io` (cluster-scoped), `backup.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_backup_framework` | `Framework` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_backup_global_settings` | `GlobalSettings` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_backup_logically_air_gapped_vault` | `LogicallyAirGappedVault` | name | `name` |  | yes | low | none |
| `aws_backup_plan` | `Plan` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_backup_region_settings` | `RegionSettings` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_backup_report_plan` | `ReportPlan` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_backup_selection` | `Selection` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_backup_vault` | `Vault` | name | `name` |  | yes | low | none |
| `aws_backup_vault_lock_configuration` | `VaultLockConfiguration` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_backup_vault_notifications` | `VaultNotifications` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_backup_vault_policy` | `VaultPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
