# cloudbuild (GCP)

API groups: `cloudbuild.gcp.upbound.io` (cluster-scoped), `cloudbuild.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_cloudbuild_trigger` | `Trigger` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_cloudbuild_worker_pool` | `WorkerPool` | templated | `name` | `projects/{project}/locations/{location}/workerPools/{name}` | yes | low | none |
