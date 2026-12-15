# dbformysql (Azure)

API groups: `dbformysql.azure.upbound.io` (cluster-scoped), `dbformysql.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_mysql_flexible_database` | `FlexibleDatabase` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DBforMySQL/flexibleServers/{server_name}/databases/{name}` | yes | low | none |
| `azurerm_mysql_flexible_server` | `FlexibleServer` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DBforMySQL/flexibleServers/{name}` | yes | low | none |
| `azurerm_mysql_flexible_server_active_directory_administrator` | `FlexibleServerActiveDirectoryAdministrator` | templated | - | `{server_id}/administrators/ActiveDirectory` | no | low | none |
| `azurerm_mysql_flexible_server_configuration` | `FlexibleServerConfiguration` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DBforMySQL/flexibleServers/{server_name}/configurations/{name}` | yes | low | none |
| `azurerm_mysql_flexible_server_firewall_rule` | `FlexibleServerFirewallRule` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DBforMySQL/flexibleServers/{server_name}/firewallRules/{name}` | yes | low | none |
