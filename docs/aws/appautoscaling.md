# appautoscaling (AWS)

API groups: `appautoscaling.aws.m.upbound.io` (cluster-scoped), `appautoscaling.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_appautoscaling_policy` | `Policy` | templated | `name` | yes | low | none |
| `aws_appautoscaling_scheduled_action` | `ScheduledAction` | provider-generated | cloud-generated ID | no | high | none |
| `aws_appautoscaling_target` | `Target` | provider-generated | cloud-generated ID | no | high | none |
