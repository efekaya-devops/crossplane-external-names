# rum (AWS)

API groups: `rum.aws.m.upbound.io` (cluster-scoped), `rum.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_rum_app_monitor` | `AppMonitor` | name | `name` | yes | low | none |
| `aws_rum_metrics_destination` | `MetricsDestination` | provider-generated | cloud-generated ID | no | high | none |
