# backupdr (GCP)

API groups: `backupdr.gcp.upbound.io` (cluster-scoped), `backupdr.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_backup_dr_backup_plan` | `BackupPlan` | templated | `backup_plan_id` | `projects/{project}/locations/{location}/backupPlans/{name}` | yes | low | none |
| `google_backup_dr_backup_plan_association` | `BackupPlanAssociation` | templated | `backup_plan_association_id` | `projects/{project}/locations/{location}/backupPlanAssociations/{name}` | yes | low | none |
| `google_backup_dr_backup_vault` | `BackupVault` | templated | `backup_vault_id` | `projects/{project}/locations/{location}/backupVaults/{name}` | yes | low | none |
