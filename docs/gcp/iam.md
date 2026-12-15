# iam (GCP)

API groups: `iam.gcp.upbound.io` (cluster-scoped), `iam.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_iam_deny_policy` | `DenyPolicy` | templated | `name` | `{parent}/{name}` | yes | low | none |
| `google_iam_folders_policy_binding` | `FolderPolicyBinding` | templated | `policy_binding_id` | `folders/{folder}/locations/{location}/policyBindings/{name}` | yes | low | none |
| `google_iam_oauth_client` | `OAuthClient` | templated | `oauth_client_id` | `projects/{project}/locations/{location}/oauthClients/{name}` | yes | low | none |
| `google_iam_oauth_client_credential` | `OAuthClientCredential` | templated | `oauth_client_credential_id` | `projects/{project}/locations/{location}/oauthClients/{oauthclient}/credentials/{name}` | yes | low | none |
| `google_iam_organizations_policy_binding` | `OrganizationPolicyBinding` | templated | `policy_binding_id` | `organizations/{organization}/locations/{location}/policyBindings/{name}` | yes | low | none |
| `google_iam_principal_access_boundary_policy` | `PrincipalAccessBoundaryPolicy` | templated | `principal_access_boundary_policy_id` | `organizations/{organization}/locations/{location}/principalAccessBoundaryPolicies/{name}` | yes | low | none |
| `google_iam_projects_policy_binding` | `ProjectPolicyBinding` | templated | `policy_binding_id` | `projects/{project}/locations/{location}/policyBindings/{name}` | yes | low | none |
| `google_iam_workload_identity_pool` | `WorkloadIdentityPool` | templated | `workload_identity_pool_id` | `projects/{project}/locations/global/workloadIdentityPools/{name}` | yes | low | none |
| `google_iam_workload_identity_pool_provider` | `WorkloadIdentityPoolProvider` | templated | `workload_identity_pool_provider_id` | `projects/{project}/locations/global/workloadIdentityPools/{workload_identity_pool_id}/providers/{name}` | yes | low | none |
