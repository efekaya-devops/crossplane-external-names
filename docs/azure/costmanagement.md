# costmanagement (Azure)

API groups: `costmanagement.azure.m.upbound.io` (cluster-scoped), `costmanagement.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_cost_anomaly_alert` | `CostAnomalyAlert` | templated | `name` | yes | low | none |
| `azurerm_resource_group_cost_management_export` | `ResourceGroupCostManagementExport` | templated | `name` | yes | low | none |
| `azurerm_subscription_cost_management_export` | `SubscriptionCostManagementExport` | provider-generated | cloud-generated ID | no | high | none |
