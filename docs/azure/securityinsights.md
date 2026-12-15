# securityinsights (Azure)

API groups: `securityinsights.azure.m.upbound.io` (cluster-scoped), `securityinsights.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_sentinel_alert_rule_fusion` | `SentinelAlertRuleFusion` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_sentinel_alert_rule_machine_learning_behavior_analytics` | `SentinelAlertRuleMachineLearningBehaviorAnalytics` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_sentinel_alert_rule_ms_security_incident` | `SentinelAlertRuleMSSecurityIncident` | templated | `name` | yes | low | none |
| `azurerm_sentinel_automation_rule` | `SentinelAutomationRule` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_sentinel_data_connector_iot` | `SentinelDataConnectorIOT` | templated | `name` | yes | low | none |
| `azurerm_sentinel_log_analytics_workspace_onboarding` | `SentinelLogAnalyticsWorkspaceOnboarding` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_sentinel_watchlist` | `SentinelWatchlist` | templated | `name` | yes | low | none |
