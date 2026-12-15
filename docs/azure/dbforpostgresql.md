# dbforpostgresql (Azure)

API groups: `dbforpostgresql.azure.upbound.io` (cluster-scoped), `dbforpostgresql.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_postgresql_flexible_server` | `FlexibleServer` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DBforPostgreSQL/flexibleServers/{name}` | yes | low | none |
| `azurerm_postgresql_flexible_server_active_directory_administrator` | `FlexibleServerActiveDirectoryAdministrator` | templated | - | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DBforPostgreSQL/flexibleServers/{server_name}/administrators/{object_id}` | no | low | none |
| `azurerm_postgresql_flexible_server_backup` | `FlexibleServerBackup` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_postgresql_flexible_server_configuration` | `FlexibleServerConfiguration` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_postgresql_flexible_server_database` | `FlexibleServerDatabase` | templated | `name` | `{server_id}/databases/{name}` | yes | low | none |
| `azurerm_postgresql_flexible_server_firewall_rule` | `FlexibleServerFirewallRule` | templated | `name` | `{server_id}/firewallRules/{name}` | yes | low | none |
| `azurerm_postgresql_flexible_server_virtual_endpoint` | `FlexibleServerVirtualEndpoint` | provider-generated | cloud-generated ID |  | no | high | none |
