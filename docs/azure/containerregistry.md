# containerregistry (Azure)

API groups: `containerregistry.azure.upbound.io` (cluster-scoped), `containerregistry.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_container_connected_registry` | `ContainerConnectedRegistry` | templated | `name` | `{container_registry_id}/connectedRegistries/{name}` | yes | low | none |
| `azurerm_container_registry` | `Registry` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ContainerRegistry/registries/{name}` | yes | low | none |
| `azurerm_container_registry_agent_pool` | `AgentPool` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ContainerRegistry/registries/{container_registry_name}/agentPools/{name}` | yes | low | none |
| `azurerm_container_registry_cache_rule` | `CacheRule` | templated | `name` | `{container_registry_id}/cacheRules/{name}` | yes | low | none |
| `azurerm_container_registry_credential_set` | `CredentialSet` | templated | `name` | `{container_registry_id}/credentialSets/{name}` | yes | low | none |
| `azurerm_container_registry_scope_map` | `ScopeMap` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ContainerRegistry/registries/{container_registry_name}/scopeMaps/{name}` | yes | low | none |
| `azurerm_container_registry_token` | `Token` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ContainerRegistry/registries/{container_registry_name}/tokens/{name}` | yes | low | none |
| `azurerm_container_registry_token_password` | `TokenPassword` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_container_registry_webhook` | `Webhook` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ContainerRegistry/registries/{registry_name}/webHooks/{name}` | yes | low | none |
