# automation (Azure)

API groups: `automation.azure.m.upbound.io` (cluster-scoped), `automation.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_automation_account` | `Account` | templated | `name` | yes | low | none |
| `azurerm_automation_connection` | `Connection` | templated | `name` | yes | low | none |
| `azurerm_automation_connection_classic_certificate` | `ConnectionClassicCertificate` | templated | `name` | yes | low | none |
| `azurerm_automation_connection_type` | `ConnectionType` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_automation_credential` | `Credential` | templated | `name` | yes | low | none |
| `azurerm_automation_hybrid_runbook_worker_group` | `HybridRunBookWorkerGroup` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_automation_module` | `Module` | templated | `name` | yes | low | none |
| `azurerm_automation_runbook` | `RunBook` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_automation_schedule` | `Schedule` | templated | `name` | yes | low | none |
| `azurerm_automation_variable_bool` | `VariableBool` | templated | `name` | yes | low | none |
| `azurerm_automation_variable_datetime` | `VariableDateTime` | templated | `name` | yes | low | none |
| `azurerm_automation_variable_int` | `VariableInt` | templated | `name` | yes | low | none |
| `azurerm_automation_variable_string` | `VariableString` | templated | `name` | yes | low | none |
| `azurerm_automation_webhook` | `Webhook` | provider-generated | cloud-generated ID | no | high | none |
