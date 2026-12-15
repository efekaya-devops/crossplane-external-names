# osconfig (GCP)

API groups: `osconfig.gcp.upbound.io` (cluster-scoped), `osconfig.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_os_config_os_policy_assignment` | `OsPolicyAssignment` | templated | `name` | `projects/{project}/locations/{location}/osPolicyAssignments/{name}` | yes | low | none |
| `google_os_config_patch_deployment` | `PatchDeployment` | templated | `patch_deployment_id` | `projects/{project}/patchDeployments/{name}` | yes | low | none |
