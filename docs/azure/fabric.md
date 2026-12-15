# fabric (Azure)

API groups: `fabric.azure.upbound.io` (cluster-scoped), `fabric.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_fabric_capacity` | `Capacity` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Fabric/capacities/{name}` | yes | low | none |
