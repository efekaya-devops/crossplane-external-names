# datamigration (Azure)

API groups: `datamigration.azure.m.upbound.io` (cluster-scoped), `datamigration.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_database_migration_project` | `DatabaseMigrationProject` | templated | - | yes | low | none |
| `azurerm_database_migration_service` | `DatabaseMigrationService` | templated | - | yes | low | none |
