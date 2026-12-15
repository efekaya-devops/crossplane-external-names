# oracle (Azure)

API groups: `oracle.azure.m.upbound.io` (cluster-scoped), `oracle.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_oracle_autonomous_database` | `AutonomousDatabase` | templated | `name` | yes | low | none |
| `azurerm_oracle_autonomous_database_backup` | `AutonomousDatabaseBackup` | templated | `name` | yes | low | none |
| `azurerm_oracle_autonomous_database_clone_from_backup` | `AutonomousDatabaseCloneFromBackup` | templated | `name` | yes | low | none |
| `azurerm_oracle_autonomous_database_clone_from_database` | `AutonomousDatabaseCloneFromDatabase` | templated | `name` | yes | low | none |
