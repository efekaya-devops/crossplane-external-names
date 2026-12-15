# healthbot (Azure)

API groups: `healthbot.azure.upbound.io` (cluster-scoped), `healthbot.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_healthbot` | `HealthBot` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.HealthBot/healthBots/{name}` | yes | low | none |
