# storagetransfer (GCP)

API groups: `storagetransfer.gcp.upbound.io` (cluster-scoped), `storagetransfer.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_storage_transfer_agent_pool` | `AgentPool` | templated | `name` | `projects/{project}/agentPools/{name}` | yes | low | none |
| `google_storage_transfer_job` | `Job` | provider-generated | cloud-generated ID |  | no | high | none |
