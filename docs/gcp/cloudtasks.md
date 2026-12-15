# cloudtasks (GCP)

API groups: `cloudtasks.gcp.upbound.io` (cluster-scoped), `cloudtasks.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_cloud_tasks_queue` | `Queue` | templated | `name` | `projects/{project}/locations/{location}/queues/{name}` | yes | low | none |
| `google_cloud_tasks_queue_iam_member` | `QueueIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
