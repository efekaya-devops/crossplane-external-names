# grafana (AWS)

API groups: `grafana.aws.upbound.io` (cluster-scoped), `grafana.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_grafana_license_association` | `LicenseAssociation` | custom (base: provider-generated) | - | `{workspace_id}` | no | medium | none |
| `aws_grafana_role_association` | `RoleAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_grafana_workspace` | `Workspace` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_grafana_workspace_api_key` | `WorkspaceAPIKey` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_grafana_workspace_saml_configuration` | `WorkspaceSAMLConfiguration` | custom (base: provider-generated) | - | `{workspace_id}` | no | medium | none |
| `aws_grafana_workspace_service_account` | `WorkspaceServiceAccount` | custom (base: computed) | - |  | no | medium | none |
| `aws_grafana_workspace_service_account_token` | `WorkspaceServiceAccountToken` | custom (base: computed) | - |  | no | medium | none |
