# alertsmanagement (Azure)

API groups: `alertsmanagement.azure.upbound.io` (cluster-scoped), `alertsmanagement.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_monitor_alert_processing_rule_action_group` | `MonitorAlertProcessingRuleActionGroup` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.AlertsManagement/actionRules/{name}` | yes | low | none |
| `azurerm_monitor_alert_processing_rule_suppression` | `MonitorAlertProcessingRuleSuppression` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.AlertsManagement/actionRules/{name}` | yes | low | none |
| `azurerm_monitor_alert_prometheus_rule_group` | `MonitorAlertPrometheusRuleGroup` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.AlertsManagement/prometheusRuleGroups/{name}` | yes | low | none |
| `azurerm_monitor_smart_detector_alert_rule` | `MonitorSmartDetectorAlertRule` | provider-generated | cloud-generated ID |  | no | high | none |
