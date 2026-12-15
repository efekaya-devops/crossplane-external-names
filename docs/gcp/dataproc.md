# dataproc (GCP)

API groups: `dataproc.gcp.upbound.io` (cluster-scoped), `dataproc.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_dataproc_autoscaling_policy` | `AutoscalingPolicy` | templated | `policy_id` | `projects/{project}/locations/{location}/autoscalingPolicies/{name}` | yes | low | none |
| `google_dataproc_cluster` | `Cluster` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_dataproc_job` | `Job` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_dataproc_metastore_service` | `MetastoreService` | templated | `service_id` | `projects/{project}/locations/{location}/services/{name}` | yes | low | none |
| `google_dataproc_workflow_template` | `WorkflowTemplate` | templated | `name` | `projects/{project}/locations/{location}/workflowTemplates/{name}` | yes | low | none |
