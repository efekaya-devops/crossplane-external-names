# customproviders (Azure)

API groups: `customproviders.azure.upbound.io` (cluster-scoped), `customproviders.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_custom_provider` | `CustomProvider` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.CustomProviders/resourceProviders/{name}` | yes | low | none |
