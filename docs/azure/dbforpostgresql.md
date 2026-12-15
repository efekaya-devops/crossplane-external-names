# dbforpostgresql (Azure)

API groups: `dbforpostgresql.azure.m.upbound.io` (cluster-scoped), `dbforpostgresql.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_postgresql_flexible_server` | `FlexibleServer` | templated | `name` | yes | low | none |
| `azurerm_postgresql_flexible_server_active_directory_administrator` | `FlexibleServerActiveDirectoryAdministrator` | templated | - | no | low | none |
| `azurerm_postgresql_flexible_server_backup` | `FlexibleServerBackup` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_postgresql_flexible_server_configuration` | `FlexibleServerConfiguration` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_postgresql_flexible_server_database` | `FlexibleServerDatabase` | templated | `name` | yes | low | none |
| `azurerm_postgresql_flexible_server_firewall_rule` | `FlexibleServerFirewallRule` | templated | `name` | yes | low | none |
| `azurerm_postgresql_flexible_server_virtual_endpoint` | `FlexibleServerVirtualEndpoint` | provider-generated | cloud-generated ID | no | high | none |
