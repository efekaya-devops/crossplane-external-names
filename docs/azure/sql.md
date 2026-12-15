# sql (Azure)

API groups: `sql.azure.upbound.io` (cluster-scoped), `sql.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_mssql_database` | `MSSQLDatabase` | templated | `name` | `{server_id}/databases/{name}` | yes | low | none |
| `azurerm_mssql_database_extended_auditing_policy` | `MSSQLDatabaseExtendedAuditingPolicy` | templated | - | `{database_id}/extendedAuditingSettings/default` | no | low | none |
| `azurerm_mssql_database_vulnerability_assessment_rule_baseline` | `MSSQLDatabaseVulnerabilityAssessmentRuleBaseline` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_mssql_elasticpool` | `MSSQLElasticPool` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Sql/servers/{server_name}/elasticPools/{name}` | yes | low | none |
| `azurerm_mssql_failover_group` | `MSSQLFailoverGroup` | templated | `name` | `{server_id}/failoverGroups/{name}` | yes | low | none |
| `azurerm_mssql_firewall_rule` | `MSSQLFirewallRule` | templated | `name` | `{server_id}/firewallRules/{name}` | yes | low | none |
| `azurerm_mssql_job_agent` | `MSSQLJobAgent` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_mssql_job_credential` | `MSSQLJobCredential` | templated | `name` | `{job_agent_id}/credentials/{name}` | yes | low | none |
| `azurerm_mssql_managed_database` | `MSSQLManagedDatabase` | templated | `name` | `{managed_instance_id}/databases/{name}` | yes | low | none |
| `azurerm_mssql_managed_instance` | `MSSQLManagedInstance` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Sql/managedInstances/{name}` | yes | low | none |
| `azurerm_mssql_managed_instance_active_directory_administrator` | `MSSQLManagedInstanceActiveDirectoryAdministrator` | templated | - | `{managed_instance_id}/administrators/activeDirectory` | no | low | none |
| `azurerm_mssql_managed_instance_failover_group` | `MSSQLManagedInstanceFailoverGroup` | custom (base: name) | - |  | no | medium | none |
| `azurerm_mssql_managed_instance_transparent_data_encryption` | `MSSQLManagedInstanceTransparentDataEncryption` | templated | - | `{managed_instance_id}/encryptionProtector/current` | no | low | none |
| `azurerm_mssql_managed_instance_vulnerability_assessment` | `MSSQLManagedInstanceVulnerabilityAssessment` | templated | - | `{managed_instance_id}/vulnerabilityAssessments/Default` | no | low | none |
| `azurerm_mssql_outbound_firewall_rule` | `MSSQLOutboundFirewallRule` | templated | `name` | `{server_id}/outboundFirewallRules/{name}` | yes | low | none |
| `azurerm_mssql_server` | `MSSQLServer` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Sql/servers/{name}` | yes | low | none |
| `azurerm_mssql_server_dns_alias` | `MSSQLServerDNSAlias` | templated | `name` | `{mssql_server_id}/dnsAliases/{name}` | yes | low | none |
| `azurerm_mssql_server_microsoft_support_auditing_policy` | `MSSQLServerMicrosoftSupportAuditingPolicy` | templated | - | `{server_id}/devOpsAuditingSettings/default` | no | low | none |
| `azurerm_mssql_server_security_alert_policy` | `MSSQLServerSecurityAlertPolicy` | templated | - | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Sql/servers/{server_name}/securityAlertPolicies/default` | no | low | none |
| `azurerm_mssql_server_transparent_data_encryption` | `MSSQLServerTransparentDataEncryption` | templated | - | `{server_id}/encryptionProtector/current` | no | low | none |
| `azurerm_mssql_server_vulnerability_assessment` | `MSSQLServerVulnerabilityAssessment` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_mssql_virtual_network_rule` | `MSSQLVirtualNetworkRule` | templated | `name` | `{server_id}/virtualNetworkRules/{name}` | yes | low | none |
