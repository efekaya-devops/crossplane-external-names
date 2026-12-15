# consumption (Azure)

API groups: `consumption.azure.m.upbound.io` (cluster-scoped), `consumption.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_consumption_budget_management_group` | `BudgetManagementGroup` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_consumption_budget_resource_group` | `BudgetResourceGroup` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_consumption_budget_subscription` | `BudgetSubscription` | templated | `name` | yes | low | none |
