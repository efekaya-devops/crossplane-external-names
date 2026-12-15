# dbformysql (Azure)

API groups: `dbformysql.azure.m.upbound.io` (cluster-scoped), `dbformysql.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_mysql_flexible_database` | `FlexibleDatabase` | templated | `name` | yes | low | none |
| `azurerm_mysql_flexible_server` | `FlexibleServer` | templated | `name` | yes | low | none |
| `azurerm_mysql_flexible_server_active_directory_administrator` | `FlexibleServerActiveDirectoryAdministrator` | templated | - | no | low | none |
| `azurerm_mysql_flexible_server_configuration` | `FlexibleServerConfiguration` | templated | `name` | yes | low | none |
| `azurerm_mysql_flexible_server_firewall_rule` | `FlexibleServerFirewallRule` | templated | `name` | yes | low | none |
