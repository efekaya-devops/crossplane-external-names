# powerbidedicated (Azure)

API groups: `powerbidedicated.azure.upbound.io` (cluster-scoped), `powerbidedicated.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_powerbi_embedded` | `PowerBIEmbedded` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.PowerBIDedicated/capacities/{name}` | yes | low | none |
