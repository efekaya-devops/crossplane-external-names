# backupdr (GCP)

API groups: `backupdr.gcp.m.upbound.io` (cluster-scoped), `backupdr.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_backup_dr_backup_plan` | `BackupPlan` | templated | `backup_plan_id` | yes | low | none |
| `google_backup_dr_backup_plan_association` | `BackupPlanAssociation` | templated | `backup_plan_association_id` | yes | low | none |
| `google_backup_dr_backup_vault` | `BackupVault` | templated | `backup_vault_id` | yes | low | none |
