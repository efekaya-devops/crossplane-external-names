# spanner (GCP)

API groups: `spanner.gcp.m.upbound.io` (cluster-scoped), `spanner.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_spanner_backup_schedule` | `BackupSchedule` | templated | `name` | yes | low | none |
| `google_spanner_database` | `Database` | templated | `name` | yes | low | none |
| `google_spanner_database_iam_member` | `DatabaseIAMMember` | provider-generated | cloud-generated ID | no | high | none |
| `google_spanner_instance` | `Instance` | templated | `name` | yes | low | none |
| `google_spanner_instance_iam_member` | `InstanceIAMMember` | provider-generated | cloud-generated ID | no | high | none |
