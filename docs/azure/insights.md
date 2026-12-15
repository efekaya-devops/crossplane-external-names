# insights (Azure)

API groups: `insights.azure.upbound.io` (cluster-scoped), `insights.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_application_insights` | `ApplicationInsights` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Insights/components/{name}` | yes | low | none |
| `azurerm_application_insights_analytics_item` | `ApplicationInsightsAnalyticsItem` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_application_insights_api_key` | `ApplicationInsightsAPIKey` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_application_insights_smart_detection_rule` | `ApplicationInsightsSmartDetectionRule` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_application_insights_standard_web_test` | `ApplicationInsightsStandardWebTest` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Insights/webTests/{name}` | yes | low | none |
| `azurerm_application_insights_web_test` | `ApplicationInsightsWebTest` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_application_insights_workbook` | `ApplicationInsightsWorkbook` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_application_insights_workbook_template` | `ApplicationInsightsWorkbookTemplate` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_monitor_action_group` | `MonitorActionGroup` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Insights/actionGroups/{name}` | yes | low | none |
| `azurerm_monitor_activity_log_alert` | `MonitorActivityLogAlert` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_monitor_autoscale_setting` | `MonitorAutoscaleSetting` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_monitor_data_collection_endpoint` | `MonitorDataCollectionEndpoint` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Insights/dataCollectionEndpoints/{name}` | yes | low | none |
| `azurerm_monitor_data_collection_rule` | `MonitorDataCollectionRule` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Insights/dataCollectionRules/{name}` | yes | low | none |
| `azurerm_monitor_data_collection_rule_association` | `MonitorDataCollectionRuleAssociation` | templated | `name` | `{target_resource_id}/providers/Microsoft.Insights/dataCollectionRuleAssociations/{name}` | yes | low | none |
| `azurerm_monitor_diagnostic_setting` | `MonitorDiagnosticSetting` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_monitor_metric_alert` | `MonitorMetricAlert` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Insights/metricAlerts/{name}` | yes | low | none |
| `azurerm_monitor_private_link_scope` | `MonitorPrivateLinkScope` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Insights/privateLinkScopes/{name}` | yes | low | none |
| `azurerm_monitor_private_link_scoped_service` | `MonitorPrivateLinkScopedService` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Insights/privateLinkScopes/{scope_name}/scopedResources/{name}` | yes | low | none |
| `azurerm_monitor_scheduled_query_rules_alert` | `MonitorScheduledQueryRulesAlert` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_monitor_scheduled_query_rules_alert_v2` | `MonitorScheduledQueryRulesAlertV2` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Insights/scheduledQueryRules/{name}` | yes | low | none |
| `azurerm_monitor_scheduled_query_rules_log` | `MonitorScheduledQueryRulesLog` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_monitor_workspace` | `MonitorWorkspace` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Monitor/accounts/{name}` | yes | low | none |
