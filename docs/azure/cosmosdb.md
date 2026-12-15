# cosmosdb (Azure)

API groups: `cosmosdb.azure.m.upbound.io` (cluster-scoped), `cosmosdb.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_cosmosdb_account` | `Account` | templated | `name` | yes | low | none |
| `azurerm_cosmosdb_cassandra_cluster` | `CassandraCluster` | templated | `name` | yes | low | none |
| `azurerm_cosmosdb_cassandra_datacenter` | `CassandraDatacenter` | templated | `name` | yes | low | none |
| `azurerm_cosmosdb_cassandra_keyspace` | `CassandraKeySpace` | templated | `name` | yes | low | none |
| `azurerm_cosmosdb_cassandra_table` | `CassandraTable` | templated | `name` | yes | low | none |
| `azurerm_cosmosdb_gremlin_database` | `GremlinDatabase` | templated | `name` | yes | low | none |
| `azurerm_cosmosdb_gremlin_graph` | `GremlinGraph` | templated | `name` | yes | low | none |
| `azurerm_cosmosdb_mongo_collection` | `MongoCollection` | templated | `name` | yes | low | none |
| `azurerm_cosmosdb_mongo_database` | `MongoDatabase` | templated | `name` | yes | low | none |
| `azurerm_cosmosdb_mongo_role_definition` | `MongoRoleDefinition` | custom | - | no | medium | none |
| `azurerm_cosmosdb_mongo_user_definition` | `MongoUserDefinition` | custom | - | no | medium | none |
| `azurerm_cosmosdb_sql_container` | `SQLContainer` | templated | `name` | yes | low | none |
| `azurerm_cosmosdb_sql_database` | `SQLDatabase` | templated | `name` | yes | low | none |
| `azurerm_cosmosdb_sql_dedicated_gateway` | `SQLDedicatedGateway` | templated | - | no | low | none |
| `azurerm_cosmosdb_sql_function` | `SQLFunction` | templated | `name` | yes | low | none |
| `azurerm_cosmosdb_sql_role_assignment` | `SQLRoleAssignment` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_cosmosdb_sql_role_definition` | `SQLRoleDefinition` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_cosmosdb_sql_stored_procedure` | `SQLStoredProcedure` | templated | `name` | yes | low | none |
| `azurerm_cosmosdb_sql_trigger` | `SQLTrigger` | templated | `name` | yes | low | none |
| `azurerm_cosmosdb_table` | `Table` | templated | `name` | yes | low | none |
| `azurerm_mongo_cluster` | `MongoCluster` | templated | `name` | yes | low | none |
