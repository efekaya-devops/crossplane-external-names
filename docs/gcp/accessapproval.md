# accessapproval (GCP)

API groups: `accessapproval.gcp.upbound.io` (cluster-scoped), `accessapproval.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_project_access_approval_settings` | `ProjectSettings` | templated | - | `projects/{project_id}/accessApprovalSettings` | no | low | none |
