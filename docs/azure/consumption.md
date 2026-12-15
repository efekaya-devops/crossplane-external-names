# consumption (Azure)

API groups: `consumption.azure.upbound.io` (cluster-scoped), `consumption.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_consumption_budget_management_group` | `BudgetManagementGroup` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_consumption_budget_resource_group` | `BudgetResourceGroup` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_consumption_budget_subscription` | `BudgetSubscription` | templated | `name` | `/subscriptions/{subscriptionId}/providers/Microsoft.Consumption/budgets/{name}` | yes | low | none |
