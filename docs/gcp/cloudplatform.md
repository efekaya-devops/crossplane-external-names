# cloudplatform (GCP)

API groups: `cloudplatform.gcp.upbound.io` (cluster-scoped), `cloudplatform.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_folder` | `Folder` | provider-generated | cloud-generated ID |  | no | high | [gcp#743](https://github.com/crossplane-contrib/provider-upjet-gcp/issues/743) closed |
| `google_folder_iam_member` | `FolderIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_organization_iam_audit_config` | `OrganizationIAMAuditConfig` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_organization_iam_custom_role` | `OrganizationIAMCustomRole` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_organization_iam_member` | `OrganizationIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_project` | `Project` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_project_default_service_accounts` | `ProjectDefaultServiceAccounts` | custom (base: templated) | - | `projects/{name}` | no | medium | none |
| `google_project_iam_audit_config` | `ProjectIAMAuditConfig` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_project_iam_custom_role` | `ProjectIAMCustomRole` | templated | `role_id` | `projects/{project}/roles/{name}` | yes | low | none |
| `google_project_iam_member` | `ProjectIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_project_service` | `ProjectService` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_project_usage_export_bucket` | `ProjectUsageExportBucket` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_service_account` | `ServiceAccount` | custom (base: templated) | - |  | no | medium | none |
| `google_service_account_iam_member` | `ServiceAccountIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_service_account_key` | `ServiceAccountKey` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_service_networking_peered_dns_domain` | `ServiceNetworkingPeeredDNSDomain` | templated | `name` | `services/{service}/projects/{project}/global/networks/{network}/peeredDnsDomains/{name}` | yes | low | none |
