# servicefabric (Azure)

API groups: `servicefabric.azure.m.upbound.io` (cluster-scoped), `servicefabric.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_service_fabric_cluster` | `Cluster` | templated | `name` | yes | low | none |
| `azurerm_service_fabric_managed_cluster` | `ManagedCluster` | templated | `name` | yes | low | none |
