# cloudrun (GCP)

API groups: `cloudrun.gcp.upbound.io` (cluster-scoped), `cloudrun.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_cloud_run_domain_mapping` | `DomainMapping` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_cloud_run_service` | `Service` | templated | `name` | `locations/{location}/namespaces/{project}/services/{name}` | yes | low | none |
| `google_cloud_run_service_iam_member` | `ServiceIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_cloud_run_v2_job` | `V2Job` | templated | `name` | `projects/{project}/locations/{location}/jobs/{name}` | yes | low | none |
| `google_cloud_run_v2_job_iam_binding` | `V2JobIAMBinding` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_cloud_run_v2_job_iam_member` | `V2JobIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_cloud_run_v2_job_iam_policy` | `V2JobIAMPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_cloud_run_v2_service` | `V2Service` | templated | `name` | `projects/{project}/locations/{location}/services/{name}` | yes | low | none |
