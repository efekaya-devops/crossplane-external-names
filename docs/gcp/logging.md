# logging (GCP)

API groups: `logging.gcp.upbound.io` (cluster-scoped), `logging.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_logging_folder_bucket_config` | `FolderBucketConfig` | templated | - | `folders/{folder}/locations/{location}/buckets/{bucket_id}` | no | low | none |
| `google_logging_folder_exclusion` | `FolderExclusion` | templated | `name` | `folders/{folder}/exclusions/{name}` | yes | low | none |
| `google_logging_folder_sink` | `FolderSink` | templated | `name` | `folders/{folder}/sinks/{name}` | yes | low | none |
| `google_logging_log_view` | `LogView` | templated | `name` | `{parent}/locations/{location}/buckets/{bucket}/views/{name}` | yes | low | none |
| `google_logging_metric` | `Metric` | name | `name` |  | yes | low | none |
| `google_logging_project_bucket_config` | `ProjectBucketConfig` | templated | - | `projects/{project}/locations/{location}/buckets/{bucket_id}` | no | low | none |
| `google_logging_project_exclusion` | `ProjectExclusion` | templated | `name` | `projects/{project}/exclusions/{name}` | yes | low | none |
| `google_logging_project_sink` | `ProjectSink` | templated | `name` | `projects/{project}/sinks/{name}` | yes | low | none |
