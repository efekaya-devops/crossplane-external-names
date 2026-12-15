# appengine (GCP)

API groups: `appengine.gcp.upbound.io` (cluster-scoped), `appengine.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_app_engine_application` | `Application` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_app_engine_application_url_dispatch_rules` | `ApplicationURLDispatchRules` | templated | - | `{project}` | no | low | none |
| `google_app_engine_firewall_rule` | `FirewallRule` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_app_engine_service_network_settings` | `ServiceNetworkSettings` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_app_engine_standard_app_version` | `StandardAppVersion` | templated | `version_id` | `apps/{project}/services/{service}/versions/{name}` | yes | low | none |
