# kusto (Azure)

API groups: `kusto.azure.upbound.io` (cluster-scoped), `kusto.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_kusto_attached_database_configuration` | `AttachedDatabaseConfiguration` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_kusto_cluster` | `Cluster` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Kusto/clusters/{name}` | yes | low | none |
| `azurerm_kusto_cluster_managed_private_endpoint` | `ClusterManagedPrivateEndpoint` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Kusto/clusters/{cluster_name}/managedPrivateEndpoints/{name}` | yes | low | none |
| `azurerm_kusto_cluster_principal_assignment` | `ClusterPrincipalAssignment` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Kusto/clusters/{cluster_name}/principalAssignments/{name}` | yes | low | none |
| `azurerm_kusto_database` | `Database` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Kusto/clusters/{cluster_name}/databases/{name}` | yes | low | none |
| `azurerm_kusto_database_principal_assignment` | `DatabasePrincipalAssignment` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Kusto/clusters/{cluster_name}/databases/{database_name}/principalAssignments/{name}` | yes | low | none |
| `azurerm_kusto_eventgrid_data_connection` | `EventGridDataConnection` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Kusto/clusters/{cluster_name}/databases/{database_name}/dataConnections/{name}` | yes | low | none |
| `azurerm_kusto_eventhub_data_connection` | `EventHubDataConnection` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Kusto/clusters/{cluster_name}/databases/{database_name}/dataConnections/{name}` | yes | low | none |
| `azurerm_kusto_iothub_data_connection` | `IOTHubDataConnection` | provider-generated | cloud-generated ID |  | no | high | none |
