# sql (Azure)

API groups: `sql.azure.m.upbound.io` (cluster-scoped), `sql.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_mssql_database` | `MSSQLDatabase` | templated | `name` | yes | low | none |
| `azurerm_mssql_database_extended_auditing_policy` | `MSSQLDatabaseExtendedAuditingPolicy` | templated | - | no | low | none |
| `azurerm_mssql_database_vulnerability_assessment_rule_baseline` | `MSSQLDatabaseVulnerabilityAssessmentRuleBaseline` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_mssql_elasticpool` | `MSSQLElasticPool` | templated | `name` | yes | low | none |
| `azurerm_mssql_failover_group` | `MSSQLFailoverGroup` | templated | `name` | yes | low | none |
| `azurerm_mssql_firewall_rule` | `MSSQLFirewallRule` | templated | `name` | yes | low | none |
| `azurerm_mssql_job_agent` | `MSSQLJobAgent` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_mssql_job_credential` | `MSSQLJobCredential` | templated | `name` | yes | low | none |
| `azurerm_mssql_managed_database` | `MSSQLManagedDatabase` | templated | `name` | yes | low | none |
| `azurerm_mssql_managed_instance` | `MSSQLManagedInstance` | templated | `name` | yes | low | none |
| `azurerm_mssql_managed_instance_active_directory_administrator` | `MSSQLManagedInstanceActiveDirectoryAdministrator` | templated | - | no | low | none |
| `azurerm_mssql_managed_instance_failover_group` | `MSSQLManagedInstanceFailoverGroup` | custom (base: name) | - | no | medium | none |
| `azurerm_mssql_managed_instance_transparent_data_encryption` | `MSSQLManagedInstanceTransparentDataEncryption` | templated | - | no | low | none |
| `azurerm_mssql_managed_instance_vulnerability_assessment` | `MSSQLManagedInstanceVulnerabilityAssessment` | templated | - | no | low | none |
| `azurerm_mssql_outbound_firewall_rule` | `MSSQLOutboundFirewallRule` | templated | `name` | yes | low | none |
| `azurerm_mssql_server` | `MSSQLServer` | templated | `name` | yes | low | none |
| `azurerm_mssql_server_dns_alias` | `MSSQLServerDNSAlias` | templated | `name` | yes | low | none |
| `azurerm_mssql_server_microsoft_support_auditing_policy` | `MSSQLServerMicrosoftSupportAuditingPolicy` | templated | - | no | low | none |
| `azurerm_mssql_server_security_alert_policy` | `MSSQLServerSecurityAlertPolicy` | templated | - | no | low | none |
| `azurerm_mssql_server_transparent_data_encryption` | `MSSQLServerTransparentDataEncryption` | templated | - | no | low | none |
| `azurerm_mssql_server_vulnerability_assessment` | `MSSQLServerVulnerabilityAssessment` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_mssql_virtual_network_rule` | `MSSQLVirtualNetworkRule` | templated | `name` | yes | low | none |
