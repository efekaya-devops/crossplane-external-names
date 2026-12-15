# cosmosdb (Azure)

API groups: `cosmosdb.azure.upbound.io` (cluster-scoped), `cosmosdb.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_cosmosdb_account` | `Account` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DocumentDB/databaseAccounts/{name}` | yes | low | none |
| `azurerm_cosmosdb_cassandra_cluster` | `CassandraCluster` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DocumentDB/cassandraClusters/{name}` | yes | low | none |
| `azurerm_cosmosdb_cassandra_datacenter` | `CassandraDatacenter` | templated | `name` | `{cassandra_cluster_id}/dataCenters/{name}` | yes | low | none |
| `azurerm_cosmosdb_cassandra_keyspace` | `CassandraKeySpace` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DocumentDB/databaseAccounts/{account_name}/cassandraKeyspaces/{name}` | yes | low | none |
| `azurerm_cosmosdb_cassandra_table` | `CassandraTable` | templated | `name` | `{cassandra_keyspace_id}/tables/{name}` | yes | low | none |
| `azurerm_cosmosdb_gremlin_database` | `GremlinDatabase` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DocumentDB/databaseAccounts/{account_name}/gremlinDatabases/{name}` | yes | low | none |
| `azurerm_cosmosdb_gremlin_graph` | `GremlinGraph` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DocumentDB/databaseAccounts/{account_name}/gremlinDatabases/{database_name}/graphs/{name}` | yes | low | none |
| `azurerm_cosmosdb_mongo_collection` | `MongoCollection` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DocumentDB/databaseAccounts/{account_name}/mongodbDatabases/{database_name}/collections/{name}` | yes | low | none |
| `azurerm_cosmosdb_mongo_database` | `MongoDatabase` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DocumentDB/databaseAccounts/{account_name}/mongodbDatabases/{name}` | yes | low | none |
| `azurerm_cosmosdb_mongo_role_definition` | `MongoRoleDefinition` | custom | - |  | no | medium | none |
| `azurerm_cosmosdb_mongo_user_definition` | `MongoUserDefinition` | custom | - |  | no | medium | none |
| `azurerm_cosmosdb_sql_container` | `SQLContainer` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DocumentDB/databaseAccounts/{account_name}/sqlDatabases/{database_name}/containers/{name}` | yes | low | none |
| `azurerm_cosmosdb_sql_database` | `SQLDatabase` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DocumentDB/databaseAccounts/{account_name}/sqlDatabases/{name}` | yes | low | none |
| `azurerm_cosmosdb_sql_dedicated_gateway` | `SQLDedicatedGateway` | templated | - | `{cosmosdb_account_id}/services/SqlDedicatedGateway` | no | low | none |
| `azurerm_cosmosdb_sql_function` | `SQLFunction` | templated | `name` | `{container_id}/userDefinedFunctions/{name}` | yes | low | none |
| `azurerm_cosmosdb_sql_role_assignment` | `SQLRoleAssignment` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_cosmosdb_sql_role_definition` | `SQLRoleDefinition` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_cosmosdb_sql_stored_procedure` | `SQLStoredProcedure` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DocumentDB/databaseAccounts/{account_name}/sqlDatabases/{database_name}/containers/{container_name}/storedProcedures/{name}` | yes | low | none |
| `azurerm_cosmosdb_sql_trigger` | `SQLTrigger` | templated | `name` | `{container_id}/triggers/{name}` | yes | low | none |
| `azurerm_cosmosdb_table` | `Table` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DocumentDB/databaseAccounts/{account_name}/tables/{name}` | yes | low | none |
| `azurerm_mongo_cluster` | `MongoCluster` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DocumentDB/mongoClusters/{name}` | yes | low | none |
