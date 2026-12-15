# filestore (GCP)

API groups: `filestore.gcp.upbound.io` (cluster-scoped), `filestore.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_filestore_backup` | `Backup` | templated | `name` | `projects/{project}/locations/{location}/backups/{name}` | yes | low | none |
| `google_filestore_instance` | `Instance` | templated | `name` | `projects/{project}/locations/{location}/instances/{name}` | yes | low | none |
| `google_filestore_snapshot` | `Snapshot` | templated | `name` | `projects/{project}/locations/{location}/instances/{instance}/snapshots/{name}` | yes | low | none |
