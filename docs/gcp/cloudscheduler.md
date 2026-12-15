# cloudscheduler (GCP)

API groups: `cloudscheduler.gcp.upbound.io` (cluster-scoped), `cloudscheduler.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_cloud_scheduler_job` | `Job` | templated | `name` | `projects/{project}/locations/{region}/jobs/{name}` | yes | low | none |
