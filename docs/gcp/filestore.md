# filestore (GCP)

API groups: `filestore.gcp.m.upbound.io` (cluster-scoped), `filestore.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_filestore_backup` | `Backup` | templated | `name` | yes | low | none |
| `google_filestore_instance` | `Instance` | templated | `name` | yes | low | none |
| `google_filestore_snapshot` | `Snapshot` | templated | `name` | yes | low | none |
