# containerservice (Azure)

API groups: `containerservice.azure.upbound.io` (cluster-scoped), `containerservice.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_kubernetes_cluster` | `KubernetesCluster` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ContainerService/managedClusters/{name}` | yes | low | none |
| `azurerm_kubernetes_cluster_extension` | `KubernetesClusterExtension` | templated | `name` | `{cluster_id}/providers/Microsoft.KubernetesConfiguration/extensions/{name}` | yes | low | none |
| `azurerm_kubernetes_cluster_node_pool` | `KubernetesClusterNodePool` | templated | `name` | `{kubernetes_cluster_id}/agentPools/{name}` | yes | low | none |
| `azurerm_kubernetes_fleet_manager` | `KubernetesFleetManager` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ContainerService/fleets/{name}` | yes | low | none |
