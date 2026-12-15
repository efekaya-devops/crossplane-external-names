# management (Azure)

API groups: `management.azure.upbound.io` (cluster-scoped), `management.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_management_group` | `ManagementGroup` | templated | `name` | `/providers/Microsoft.Management/managementGroups/{name}` | yes | low | none |
| `azurerm_management_group_subscription_association` | `ManagementGroupSubscriptionAssociation` | custom (base: provider-generated) | - |  | no | medium | none |
