# cloudwatch (AWS)

API groups: `cloudwatch.aws.m.upbound.io` (cluster-scoped), `cloudwatch.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_cloudwatch_composite_alarm` | `CompositeAlarm` | parameter | `alarm_name` | yes | low | none |
| `aws_cloudwatch_dashboard` | `Dashboard` | parameter | `dashboard_name` | yes | low | none |
| `aws_cloudwatch_metric_alarm` | `MetricAlarm` | parameter | `alarm_name` | yes | low | none |
| `aws_cloudwatch_metric_stream` | `MetricStream` | provider-generated | cloud-generated ID | no | high | none |
