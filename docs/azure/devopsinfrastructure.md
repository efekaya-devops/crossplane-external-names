# devopsinfrastructure (Azure)

API groups: `devopsinfrastructure.azure.upbound.io` (cluster-scoped), `devopsinfrastructure.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_managed_devops_pool` | `ManagedDevopsPool` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DevOpsInfrastructure/pools/{name}` | yes | low | none |
