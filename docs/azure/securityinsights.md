# securityinsights (Azure)

API groups: `securityinsights.azure.upbound.io` (cluster-scoped), `securityinsights.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_sentinel_alert_rule_fusion` | `SentinelAlertRuleFusion` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_sentinel_alert_rule_machine_learning_behavior_analytics` | `SentinelAlertRuleMachineLearningBehaviorAnalytics` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_sentinel_alert_rule_ms_security_incident` | `SentinelAlertRuleMSSecurityIncident` | templated | `name` | `{log_analytics_workspace_id}/providers/Microsoft.SecurityInsights/alertRules/{name}` | yes | low | none |
| `azurerm_sentinel_automation_rule` | `SentinelAutomationRule` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_sentinel_data_connector_iot` | `SentinelDataConnectorIOT` | templated | `name` | `{log_analytics_workspace_id}/providers/Microsoft.SecurityInsights/dataConnectors/{name}` | yes | low | none |
| `azurerm_sentinel_log_analytics_workspace_onboarding` | `SentinelLogAnalyticsWorkspaceOnboarding` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_sentinel_watchlist` | `SentinelWatchlist` | templated | `name` | `{log_analytics_workspace_id}/providers/Microsoft.SecurityInsights/watchlists/{name}` | yes | low | none |
