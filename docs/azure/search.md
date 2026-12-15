# search (Azure)

API groups: `search.azure.upbound.io` (cluster-scoped), `search.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_search_service` | `Service` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Search/searchServices/{name}` | yes | low | none |
| `azurerm_search_shared_private_link_service` | `SharedPrivateLinkService` | templated | `name` | `{search_service_id}/sharedPrivateLinkResources/{name}` | yes | low | none |
