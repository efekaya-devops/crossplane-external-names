# osconfig (GCP)

API groups: `osconfig.gcp.m.upbound.io` (cluster-scoped), `osconfig.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_os_config_os_policy_assignment` | `OsPolicyAssignment` | templated | `name` | yes | low | none |
| `google_os_config_patch_deployment` | `PatchDeployment` | templated | `patch_deployment_id` | yes | low | none |
