# management (Azure)

API groups: `management.azure.m.upbound.io` (cluster-scoped), `management.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_management_group` | `ManagementGroup` | templated | `name` | yes | low | none |
| `azurerm_management_group_subscription_association` | `ManagementGroupSubscriptionAssociation` | custom (base: provider-generated) | - | no | medium | none |
