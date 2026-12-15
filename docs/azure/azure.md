# azure (Azure)

API groups: `azure.m.upbound.io` (cluster-scoped), `azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_resource_group` | `ResourceGroup` | templated | `name` | yes | low | none |
| `azurerm_resource_provider_registration` | `ResourceProviderRegistration` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_subscription` | `Subscription` | templated | `alias` | yes | low | none |
