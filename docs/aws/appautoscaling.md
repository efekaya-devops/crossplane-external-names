# appautoscaling (AWS)

API groups: `appautoscaling.aws.upbound.io` (cluster-scoped), `appautoscaling.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_appautoscaling_policy` | `Policy` | templated | `name` | `{service_namespace}/{resource_id}/{scalable_dimension}/{name}` | yes | low | none |
| `aws_appautoscaling_scheduled_action` | `ScheduledAction` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_appautoscaling_target` | `Target` | provider-generated | cloud-generated ID |  | no | high | none |
