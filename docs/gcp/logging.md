# logging (GCP)

API groups: `logging.gcp.m.upbound.io` (cluster-scoped), `logging.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_logging_folder_bucket_config` | `FolderBucketConfig` | templated | - | no | low | none |
| `google_logging_folder_exclusion` | `FolderExclusion` | templated | `name` | yes | low | none |
| `google_logging_folder_sink` | `FolderSink` | templated | `name` | yes | low | none |
| `google_logging_log_view` | `LogView` | templated | `name` | yes | low | none |
| `google_logging_metric` | `Metric` | name | `name` | yes | low | none |
| `google_logging_project_bucket_config` | `ProjectBucketConfig` | templated | - | no | low | none |
| `google_logging_project_exclusion` | `ProjectExclusion` | templated | `name` | yes | low | none |
| `google_logging_project_sink` | `ProjectSink` | templated | `name` | yes | low | none |
