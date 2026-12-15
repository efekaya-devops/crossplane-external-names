# search (Azure)

API groups: `search.azure.m.upbound.io` (cluster-scoped), `search.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_search_service` | `Service` | templated | `name` | yes | low | none |
| `azurerm_search_shared_private_link_service` | `SharedPrivateLinkService` | templated | `name` | yes | low | none |
