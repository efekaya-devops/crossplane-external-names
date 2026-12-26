# rum (AWS)

API groups: `rum.aws.upbound.io` (cluster-scoped), `rum.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_rum_app_monitor` | `AppMonitor` | name | `name` |  | yes | low | none |
| `aws_rum_metrics_destination` | `MetricsDestination` | provider-generated | cloud-generated ID |  | no | high | none |
