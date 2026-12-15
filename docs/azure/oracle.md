# oracle (Azure)

API groups: `oracle.azure.upbound.io` (cluster-scoped), `oracle.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_oracle_autonomous_database` | `AutonomousDatabase` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Oracle.Database/autonomousDatabases/{name}` | yes | low | none |
| `azurerm_oracle_autonomous_database_backup` | `AutonomousDatabaseBackup` | templated | `name` | `{autonomous_database_id}/autonomousDatabaseBackups/{name}` | yes | low | none |
| `azurerm_oracle_autonomous_database_clone_from_backup` | `AutonomousDatabaseCloneFromBackup` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Oracle.Database/autonomousDatabases/{name}` | yes | low | none |
| `azurerm_oracle_autonomous_database_clone_from_database` | `AutonomousDatabaseCloneFromDatabase` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Oracle.Database/autonomousDatabases/{name}` | yes | low | none |
