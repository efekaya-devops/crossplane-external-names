# monitoring (GCP)

API groups: `monitoring.gcp.upbound.io` (cluster-scoped), `monitoring.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_monitoring_alert_policy` | `AlertPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_monitoring_custom_service` | `CustomService` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_monitoring_dashboard` | `Dashboard` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_monitoring_group` | `Group` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_monitoring_metric_descriptor` | `MetricDescriptor` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_monitoring_monitored_project` | `MonitoredProject` | templated | `name` | `locations/global/metricsScopes/{metrics_scope}/projects/{name}` | yes | low | none |
| `google_monitoring_notification_channel` | `NotificationChannel` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_monitoring_service` | `Service` | templated | `service_id` | `projects/{project}/services/{name}` | yes | low | none |
| `google_monitoring_slo` | `SLO` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_monitoring_uptime_check_config` | `UptimeCheckConfig` | provider-generated | cloud-generated ID |  | no | high | none |
