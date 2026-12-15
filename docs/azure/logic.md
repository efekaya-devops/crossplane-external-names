# logic (Azure)

API groups: `logic.azure.upbound.io` (cluster-scoped), `logic.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_logic_app_action_custom` | `AppActionCustom` | templated | `name` | `{logic_app_id}/actions/{name}` | yes | low | none |
| `azurerm_logic_app_action_http` | `AppActionHTTP` | templated | `name` | `{logic_app_id}/actions/{name}` | yes | low | none |
| `azurerm_logic_app_integration_account` | `AppIntegrationAccount` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_logic_app_integration_account_batch_configuration` | `AppIntegrationAccountBatchConfiguration` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_logic_app_integration_account_partner` | `AppIntegrationAccountPartner` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Logic/integrationAccounts/{integration_account_name}/partners/{name}` | yes | low | none |
| `azurerm_logic_app_integration_account_schema` | `AppIntegrationAccountSchema` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Logic/integrationAccounts/{integration_account_name}/schemas/{name}` | yes | low | none |
| `azurerm_logic_app_integration_account_session` | `AppIntegrationAccountSession` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Logic/integrationAccounts/{integration_account_name}/sessions/{name}` | yes | low | none |
| `azurerm_logic_app_trigger_custom` | `AppTriggerCustom` | templated | `name` | `{logic_app_id}/triggers/{name}` | yes | low | none |
| `azurerm_logic_app_trigger_http_request` | `AppTriggerHTTPRequest` | templated | `name` | `{logic_app_id}/triggers/{name}` | yes | low | none |
| `azurerm_logic_app_trigger_recurrence` | `AppTriggerRecurrence` | templated | `name` | `{logic_app_id}/triggers/{name}` | yes | low | none |
| `azurerm_logic_app_workflow` | `AppWorkflow` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Logic/workflows/{name}` | yes | low | none |
