# servicefabric (Azure)

API groups: `servicefabric.azure.upbound.io` (cluster-scoped), `servicefabric.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_service_fabric_cluster` | `Cluster` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ServiceFabric/clusters/{name}` | yes | low | none |
| `azurerm_service_fabric_managed_cluster` | `ManagedCluster` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ServiceFabric/managedClusters/{name}` | yes | low | none |
