# workflows (GCP)

API groups: `workflows.gcp.upbound.io` (cluster-scoped), `workflows.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_workflows_workflow` | `Workflow` | provider-generated | cloud-generated ID |  | no | high | none |
