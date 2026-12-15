# insights (Azure)

API groups: `insights.azure.m.upbound.io` (cluster-scoped), `insights.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_application_insights` | `ApplicationInsights` | templated | `name` | yes | low | none |
| `azurerm_application_insights_analytics_item` | `ApplicationInsightsAnalyticsItem` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_application_insights_api_key` | `ApplicationInsightsAPIKey` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_application_insights_smart_detection_rule` | `ApplicationInsightsSmartDetectionRule` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_application_insights_standard_web_test` | `ApplicationInsightsStandardWebTest` | templated | `name` | yes | low | none |
| `azurerm_application_insights_web_test` | `ApplicationInsightsWebTest` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_application_insights_workbook` | `ApplicationInsightsWorkbook` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_application_insights_workbook_template` | `ApplicationInsightsWorkbookTemplate` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_monitor_action_group` | `MonitorActionGroup` | templated | `name` | yes | low | none |
| `azurerm_monitor_activity_log_alert` | `MonitorActivityLogAlert` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_monitor_autoscale_setting` | `MonitorAutoscaleSetting` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_monitor_data_collection_endpoint` | `MonitorDataCollectionEndpoint` | templated | `name` | yes | low | none |
| `azurerm_monitor_data_collection_rule` | `MonitorDataCollectionRule` | templated | `name` | yes | low | none |
| `azurerm_monitor_data_collection_rule_association` | `MonitorDataCollectionRuleAssociation` | templated | `name` | yes | low | none |
| `azurerm_monitor_diagnostic_setting` | `MonitorDiagnosticSetting` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_monitor_metric_alert` | `MonitorMetricAlert` | templated | `name` | yes | low | none |
| `azurerm_monitor_private_link_scope` | `MonitorPrivateLinkScope` | templated | `name` | yes | low | none |
| `azurerm_monitor_private_link_scoped_service` | `MonitorPrivateLinkScopedService` | templated | `name` | yes | low | none |
| `azurerm_monitor_scheduled_query_rules_alert` | `MonitorScheduledQueryRulesAlert` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_monitor_scheduled_query_rules_alert_v2` | `MonitorScheduledQueryRulesAlertV2` | templated | `name` | yes | low | none |
| `azurerm_monitor_scheduled_query_rules_log` | `MonitorScheduledQueryRulesLog` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_monitor_workspace` | `MonitorWorkspace` | templated | `name` | yes | low | none |
