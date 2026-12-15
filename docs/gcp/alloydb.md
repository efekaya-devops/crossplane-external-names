# alloydb (GCP)

API groups: `alloydb.gcp.upbound.io` (cluster-scoped), `alloydb.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_alloydb_backup` | `Backup` | templated | `backup_id` | `projects/{project}/location/{location}/backups/{name}` | yes | low | none |
| `google_alloydb_cluster` | `Cluster` | templated | `cluster_id` | `projects/{project}/locations/{location}/clusters/{name}` | yes | low | none |
| `google_alloydb_instance` | `Instance` | templated | `instance_id` | `{cluster}/{name}` | yes | low | none |
| `google_alloydb_user` | `User` | templated | `user_id` | `{cluster}/users/{name}` | yes | low | none |
