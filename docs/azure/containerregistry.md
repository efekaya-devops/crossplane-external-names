# containerregistry (Azure)

API groups: `containerregistry.azure.m.upbound.io` (cluster-scoped), `containerregistry.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_container_connected_registry` | `ContainerConnectedRegistry` | templated | `name` | yes | low | none |
| `azurerm_container_registry` | `Registry` | templated | `name` | yes | low | none |
| `azurerm_container_registry_agent_pool` | `AgentPool` | templated | `name` | yes | low | none |
| `azurerm_container_registry_cache_rule` | `CacheRule` | templated | `name` | yes | low | none |
| `azurerm_container_registry_credential_set` | `CredentialSet` | templated | `name` | yes | low | none |
| `azurerm_container_registry_scope_map` | `ScopeMap` | templated | `name` | yes | low | none |
| `azurerm_container_registry_token` | `Token` | templated | `name` | yes | low | none |
| `azurerm_container_registry_token_password` | `TokenPassword` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_container_registry_webhook` | `Webhook` | templated | `name` | yes | low | none |
