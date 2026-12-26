# spanner (GCP)

API groups: `spanner.gcp.upbound.io` (cluster-scoped), `spanner.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_spanner_backup_schedule` | `BackupSchedule` | templated | `name` | `projects/{project}/instances/{instance}/databases/{database}/backupSchedules/{name}` | yes | low | none |
| `google_spanner_database` | `Database` | templated | `name` | `{instance}/instance/{name}` | yes | low | none |
| `google_spanner_database_iam_member` | `DatabaseIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_spanner_instance` | `Instance` | templated | `name` | `{<no value>}/instance/{name}` | yes | low | ⚠ template problem: unknown root ".terraformProviderConfig" (renders as <no value>) |
| `google_spanner_instance_iam_member` | `InstanceIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
