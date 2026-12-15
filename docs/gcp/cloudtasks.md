# cloudtasks (GCP)

API groups: `cloudtasks.gcp.m.upbound.io` (cluster-scoped), `cloudtasks.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_cloud_tasks_queue` | `Queue` | templated | `name` | yes | low | none |
| `google_cloud_tasks_queue_iam_member` | `QueueIAMMember` | provider-generated | cloud-generated ID | no | high | none |
