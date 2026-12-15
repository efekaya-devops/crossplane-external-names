# gke (GCP)

API groups: `gke.gcp.upbound.io` (cluster-scoped), `gke.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_gke_backup_backup_plan` | `BackupBackupPlan` | templated | `name` | `projects/{project}/locations/{location}/backupPlans/{name}` | yes | low | none |
