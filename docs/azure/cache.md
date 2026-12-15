# cache (Azure)

API groups: `cache.azure.m.upbound.io` (cluster-scoped), `cache.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_managed_redis` | `ManagedRedis` | templated | `name` | yes | low | none |
| `azurerm_managed_redis_access_policy_assignment` | `ManagedRedisAccessPolicyAssignment` | templated | - | no | low | none |
| `azurerm_redis_cache` | `RedisCache` | templated | `name` | yes | low | none |
| `azurerm_redis_cache_access_policy` | `RedisCacheAccessPolicy` | templated | `name` | yes | low | none |
| `azurerm_redis_cache_access_policy_assignment` | `RedisCacheAccessPolicyAssignment` | templated | `name` | yes | low | none |
| `azurerm_redis_firewall_rule` | `RedisFirewallRule` | templated | `name` | yes | low | none |
| `azurerm_redis_linked_server` | `RedisLinkedServer` | custom (base: templated) | - | no | medium | [azure#828](https://github.com/crossplane-contrib/provider-upjet-azure/issues/828) closed |
