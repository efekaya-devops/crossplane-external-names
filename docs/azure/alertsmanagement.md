# alertsmanagement (Azure)

API groups: `alertsmanagement.azure.m.upbound.io` (cluster-scoped), `alertsmanagement.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_monitor_alert_processing_rule_action_group` | `MonitorAlertProcessingRuleActionGroup` | templated | `name` | yes | low | none |
| `azurerm_monitor_alert_processing_rule_suppression` | `MonitorAlertProcessingRuleSuppression` | templated | `name` | yes | low | none |
| `azurerm_monitor_alert_prometheus_rule_group` | `MonitorAlertPrometheusRuleGroup` | templated | `name` | yes | low | none |
| `azurerm_monitor_smart_detector_alert_rule` | `MonitorSmartDetectorAlertRule` | provider-generated | cloud-generated ID | no | high | none |
