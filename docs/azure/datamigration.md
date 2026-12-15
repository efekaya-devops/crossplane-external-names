# datamigration (Azure)

API groups: `datamigration.azure.upbound.io` (cluster-scoped), `datamigration.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_database_migration_project` | `DatabaseMigrationProject` | templated | - | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DataMigration/services/{service_name}/projects/{name}` | yes | low | none |
| `azurerm_database_migration_service` | `DatabaseMigrationService` | templated | - | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DataMigration/services/{name}` | yes | low | none |
