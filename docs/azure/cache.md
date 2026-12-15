# cache (Azure)

API groups: `cache.azure.upbound.io` (cluster-scoped), `cache.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_managed_redis` | `ManagedRedis` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Cache/redisEnterprise/{name}` | yes | low | none |
| `azurerm_managed_redis_access_policy_assignment` | `ManagedRedisAccessPolicyAssignment` | templated | - | `{managed_redis_id}/databases/default/accessPolicyAssignments/{object_id}` | no | low | none |
| `azurerm_redis_cache` | `RedisCache` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Cache/redis/{name}` | yes | low | none |
| `azurerm_redis_cache_access_policy` | `RedisCacheAccessPolicy` | templated | `name` | `{redis_cache_id}/accessPolicies/{name}` | yes | low | none |
| `azurerm_redis_cache_access_policy_assignment` | `RedisCacheAccessPolicyAssignment` | templated | `name` | `{redis_cache_id}/accessPolicyAssignments/{name}` | yes | low | none |
| `azurerm_redis_firewall_rule` | `RedisFirewallRule` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Cache/redis/{redis_cache_name}/firewallRules/{name}` | yes | low | none |
| `azurerm_redis_linked_server` | `RedisLinkedServer` | custom (base: templated) | - |  | no | medium | [azure#828](https://github.com/crossplane-contrib/provider-upjet-azure/issues/828) closed |
