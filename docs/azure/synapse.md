# synapse (Azure)

API groups: `synapse.azure.m.upbound.io` (cluster-scoped), `synapse.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_synapse_firewall_rule` | `FirewallRule` | templated | `name` | yes | low | none |
| `azurerm_synapse_integration_runtime_azure` | `IntegrationRuntimeAzure` | templated | `name` | yes | low | none |
| `azurerm_synapse_integration_runtime_self_hosted` | `IntegrationRuntimeSelfHosted` | templated | `name` | yes | low | none |
| `azurerm_synapse_linked_service` | `LinkedService` | templated | `name` | yes | low | none |
| `azurerm_synapse_managed_private_endpoint` | `ManagedPrivateEndpoint` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_synapse_private_link_hub` | `PrivateLinkHub` | templated | `name` | yes | low | none |
| `azurerm_synapse_role_assignment` | `RoleAssignment` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_synapse_spark_pool` | `SparkPool` | templated | `name` | yes | low | none |
| `azurerm_synapse_sql_pool` | `SQLPool` | templated | `name` | yes | low | none |
| `azurerm_synapse_sql_pool_extended_auditing_policy` | `SQLPoolExtendedAuditingPolicy` | templated | - | no | low | none |
| `azurerm_synapse_sql_pool_security_alert_policy` | `SQLPoolSecurityAlertPolicy` | templated | - | no | low | none |
| `azurerm_synapse_sql_pool_workload_classifier` | `SQLPoolWorkloadClassifier` | templated | `name` | yes | low | none |
| `azurerm_synapse_sql_pool_workload_group` | `SQLPoolWorkloadGroup` | templated | `name` | yes | low | none |
| `azurerm_synapse_workspace` | `Workspace` | templated | `name` | yes | low | none |
| `azurerm_synapse_workspace_aad_admin` | `WorkspaceAADAdmin` | templated | - | yes | low | none |
| `azurerm_synapse_workspace_extended_auditing_policy` | `WorkspaceExtendedAuditingPolicy` | templated | - | no | low | none |
| `azurerm_synapse_workspace_security_alert_policy` | `WorkspaceSecurityAlertPolicy` | templated | - | no | low | none |
| `azurerm_synapse_workspace_sql_aad_admin` | `WorkspaceSQLAADAdmin` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_synapse_workspace_vulnerability_assessment` | `WorkspaceVulnerabilityAssessment` | provider-generated | cloud-generated ID | no | high | none |
