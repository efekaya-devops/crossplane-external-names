# iam (GCP)

API groups: `iam.gcp.m.upbound.io` (cluster-scoped), `iam.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_iam_deny_policy` | `DenyPolicy` | templated | `name` | yes | low | none |
| `google_iam_folders_policy_binding` | `FolderPolicyBinding` | templated | `policy_binding_id` | yes | low | none |
| `google_iam_oauth_client` | `OAuthClient` | templated | `oauth_client_id` | yes | low | none |
| `google_iam_oauth_client_credential` | `OAuthClientCredential` | templated | `oauth_client_credential_id` | yes | low | none |
| `google_iam_organizations_policy_binding` | `OrganizationPolicyBinding` | templated | `policy_binding_id` | yes | low | none |
| `google_iam_principal_access_boundary_policy` | `PrincipalAccessBoundaryPolicy` | templated | `principal_access_boundary_policy_id` | yes | low | none |
| `google_iam_projects_policy_binding` | `ProjectPolicyBinding` | templated | `policy_binding_id` | yes | low | none |
| `google_iam_workload_identity_pool` | `WorkloadIdentityPool` | templated | `workload_identity_pool_id` | yes | low | none |
| `google_iam_workload_identity_pool_provider` | `WorkloadIdentityPoolProvider` | templated | `workload_identity_pool_provider_id` | yes | low | none |
