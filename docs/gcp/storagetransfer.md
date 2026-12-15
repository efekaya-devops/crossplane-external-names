# storagetransfer (GCP)

API groups: `storagetransfer.gcp.m.upbound.io` (cluster-scoped), `storagetransfer.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_storage_transfer_agent_pool` | `AgentPool` | templated | `name` | yes | low | none |
| `google_storage_transfer_job` | `Job` | provider-generated | cloud-generated ID | no | high | none |
