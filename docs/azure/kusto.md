# kusto (Azure)

API groups: `kusto.azure.m.upbound.io` (cluster-scoped), `kusto.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_kusto_attached_database_configuration` | `AttachedDatabaseConfiguration` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_kusto_cluster` | `Cluster` | templated | `name` | yes | low | none |
| `azurerm_kusto_cluster_managed_private_endpoint` | `ClusterManagedPrivateEndpoint` | templated | `name` | yes | low | none |
| `azurerm_kusto_cluster_principal_assignment` | `ClusterPrincipalAssignment` | templated | `name` | yes | low | none |
| `azurerm_kusto_database` | `Database` | templated | `name` | yes | low | none |
| `azurerm_kusto_database_principal_assignment` | `DatabasePrincipalAssignment` | templated | `name` | yes | low | none |
| `azurerm_kusto_eventgrid_data_connection` | `EventGridDataConnection` | templated | `name` | yes | low | none |
| `azurerm_kusto_eventhub_data_connection` | `EventHubDataConnection` | templated | `name` | yes | low | none |
| `azurerm_kusto_iothub_data_connection` | `IOTHubDataConnection` | provider-generated | cloud-generated ID | no | high | none |
