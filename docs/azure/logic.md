# logic (Azure)

API groups: `logic.azure.m.upbound.io` (cluster-scoped), `logic.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_logic_app_action_custom` | `AppActionCustom` | templated | `name` | yes | low | none |
| `azurerm_logic_app_action_http` | `AppActionHTTP` | templated | `name` | yes | low | none |
| `azurerm_logic_app_integration_account` | `AppIntegrationAccount` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_logic_app_integration_account_batch_configuration` | `AppIntegrationAccountBatchConfiguration` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_logic_app_integration_account_partner` | `AppIntegrationAccountPartner` | templated | `name` | yes | low | none |
| `azurerm_logic_app_integration_account_schema` | `AppIntegrationAccountSchema` | templated | `name` | yes | low | none |
| `azurerm_logic_app_integration_account_session` | `AppIntegrationAccountSession` | templated | `name` | yes | low | none |
| `azurerm_logic_app_trigger_custom` | `AppTriggerCustom` | templated | `name` | yes | low | none |
| `azurerm_logic_app_trigger_http_request` | `AppTriggerHTTPRequest` | templated | `name` | yes | low | none |
| `azurerm_logic_app_trigger_recurrence` | `AppTriggerRecurrence` | templated | `name` | yes | low | none |
| `azurerm_logic_app_workflow` | `AppWorkflow` | templated | `name` | yes | low | none |
