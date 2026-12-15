# azure (Azure)

API groups: `azure.upbound.io` (cluster-scoped), `azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_resource_group` | `ResourceGroup` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{name}` | yes | low | none |
| `azurerm_resource_provider_registration` | `ResourceProviderRegistration` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_subscription` | `Subscription` | templated | `alias` | `/providers/Microsoft.Subscription/aliases/{name}` | yes | low | none |
