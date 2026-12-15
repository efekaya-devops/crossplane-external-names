# synapse (Azure)

API groups: `synapse.azure.upbound.io` (cluster-scoped), `synapse.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_synapse_firewall_rule` | `FirewallRule` | templated | `name` | `{synapse_workspace_id}/firewallRules/{name}` | yes | low | none |
| `azurerm_synapse_integration_runtime_azure` | `IntegrationRuntimeAzure` | templated | `name` | `{synapse_workspace_id}/integrationRuntimes/{name}` | yes | low | none |
| `azurerm_synapse_integration_runtime_self_hosted` | `IntegrationRuntimeSelfHosted` | templated | `name` | `{synapse_workspace_id}/integrationRuntimes/{name}` | yes | low | none |
| `azurerm_synapse_linked_service` | `LinkedService` | templated | `name` | `{synapse_workspace_id}/linkedServices/{name}` | yes | low | none |
| `azurerm_synapse_managed_private_endpoint` | `ManagedPrivateEndpoint` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_synapse_private_link_hub` | `PrivateLinkHub` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Synapse/privateLinkHubs/{name}` | yes | low | none |
| `azurerm_synapse_role_assignment` | `RoleAssignment` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_synapse_spark_pool` | `SparkPool` | templated | `name` | `{synapse_workspace_id}/bigDataPools/{name}` | yes | low | none |
| `azurerm_synapse_sql_pool` | `SQLPool` | templated | `name` | `{synapse_workspace_id}/sqlPools/{name}` | yes | low | none |
| `azurerm_synapse_sql_pool_extended_auditing_policy` | `SQLPoolExtendedAuditingPolicy` | templated | - | `{sql_pool_id}/extendedAuditingSettings/default` | no | low | none |
| `azurerm_synapse_sql_pool_security_alert_policy` | `SQLPoolSecurityAlertPolicy` | templated | - | `{sql_pool_id}/securityAlertPolicies/default` | no | low | none |
| `azurerm_synapse_sql_pool_workload_classifier` | `SQLPoolWorkloadClassifier` | templated | `name` | `{workload_group_id}/workloadClassifiers/{name}` | yes | low | none |
| `azurerm_synapse_sql_pool_workload_group` | `SQLPoolWorkloadGroup` | templated | `name` | `{sql_pool_id}/workloadGroups/{name}` | yes | low | none |
| `azurerm_synapse_workspace` | `Workspace` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Synapse/workspaces/{name}` | yes | low | none |
| `azurerm_synapse_workspace_aad_admin` | `WorkspaceAADAdmin` | templated | - | `{synapse_workspace_id}/administrators/{name}` | yes | low | none |
| `azurerm_synapse_workspace_extended_auditing_policy` | `WorkspaceExtendedAuditingPolicy` | templated | - | `{synapse_workspace_id}/extendedAuditingSettings/default` | no | low | none |
| `azurerm_synapse_workspace_security_alert_policy` | `WorkspaceSecurityAlertPolicy` | templated | - | `{synapse_workspace_id}/securityAlertPolicies/Default` | no | low | none |
| `azurerm_synapse_workspace_sql_aad_admin` | `WorkspaceSQLAADAdmin` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_synapse_workspace_vulnerability_assessment` | `WorkspaceVulnerabilityAssessment` | provider-generated | cloud-generated ID |  | no | high | none |
