# costmanagement (Azure)

API groups: `costmanagement.azure.upbound.io` (cluster-scoped), `costmanagement.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_cost_anomaly_alert` | `CostAnomalyAlert` | templated | `name` | `/subscriptions/{subscriptionId}/providers/Microsoft.CostManagement/scheduledActions/{name}` | yes | low | none |
| `azurerm_resource_group_cost_management_export` | `ResourceGroupCostManagementExport` | templated | `name` | `{resource_group_id}/providers/Microsoft.CostManagement/exports/{name}` | yes | low | none |
| `azurerm_subscription_cost_management_export` | `SubscriptionCostManagementExport` | provider-generated | cloud-generated ID |  | no | high | none |
