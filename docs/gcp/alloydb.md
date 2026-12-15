# alloydb (GCP)

API groups: `alloydb.gcp.m.upbound.io` (cluster-scoped), `alloydb.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_alloydb_backup` | `Backup` | templated | `backup_id` | yes | low | none |
| `google_alloydb_cluster` | `Cluster` | templated | `cluster_id` | yes | low | none |
| `google_alloydb_instance` | `Instance` | templated | `instance_id` | yes | low | none |
| `google_alloydb_user` | `User` | templated | `user_id` | yes | low | none |
