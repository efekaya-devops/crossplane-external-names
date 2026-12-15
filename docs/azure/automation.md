# automation (Azure)

API groups: `automation.azure.upbound.io` (cluster-scoped), `automation.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_automation_account` | `Account` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Automation/automationAccounts/{name}` | yes | low | none |
| `azurerm_automation_connection` | `Connection` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Automation/automationAccounts/{automation_account_name}/connections/{name}` | yes | low | none |
| `azurerm_automation_connection_classic_certificate` | `ConnectionClassicCertificate` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Automation/automationAccounts/{automation_account_name}/connections/{name}` | yes | low | none |
| `azurerm_automation_connection_type` | `ConnectionType` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_automation_credential` | `Credential` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Automation/automationAccounts/{automation_account_name}/credentials/{name}` | yes | low | none |
| `azurerm_automation_hybrid_runbook_worker_group` | `HybridRunBookWorkerGroup` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_automation_module` | `Module` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Automation/automationAccounts/{automation_account_name}/modules/{name}` | yes | low | none |
| `azurerm_automation_runbook` | `RunBook` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_automation_schedule` | `Schedule` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Automation/automationAccounts/{automation_account_name}/schedules/{name}` | yes | low | none |
| `azurerm_automation_variable_bool` | `VariableBool` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Automation/automationAccounts/{automation_account_name}/variables/{name}` | yes | low | none |
| `azurerm_automation_variable_datetime` | `VariableDateTime` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Automation/automationAccounts/{automation_account_name}/variables/{name}` | yes | low | none |
| `azurerm_automation_variable_int` | `VariableInt` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Automation/automationAccounts/{automation_account_name}/variables/{name}` | yes | low | none |
| `azurerm_automation_variable_string` | `VariableString` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Automation/automationAccounts/{automation_account_name}/variables/{name}` | yes | low | none |
| `azurerm_automation_webhook` | `Webhook` | provider-generated | cloud-generated ID |  | no | high | none |
