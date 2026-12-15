# containerservice (Azure)

API groups: `containerservice.azure.m.upbound.io` (cluster-scoped), `containerservice.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_kubernetes_cluster` | `KubernetesCluster` | templated | `name` | yes | low | none |
| `azurerm_kubernetes_cluster_extension` | `KubernetesClusterExtension` | templated | `name` | yes | low | none |
| `azurerm_kubernetes_cluster_node_pool` | `KubernetesClusterNodePool` | templated | `name` | yes | low | none |
| `azurerm_kubernetes_fleet_manager` | `KubernetesFleetManager` | templated | `name` | yes | low | none |
