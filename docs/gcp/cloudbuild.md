# cloudbuild (GCP)

API groups: `cloudbuild.gcp.m.upbound.io` (cluster-scoped), `cloudbuild.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_cloudbuild_trigger` | `Trigger` | provider-generated | cloud-generated ID | no | high | none |
| `google_cloudbuild_worker_pool` | `WorkerPool` | templated | `name` | yes | low | none |
