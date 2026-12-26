# autoscaling (AWS)

API groups: `autoscaling.aws.upbound.io` (cluster-scoped), `autoscaling.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_autoscaling_attachment` | `Attachment` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_autoscaling_group` | `AutoscalingGroup` | name | `name` |  | yes | low | none |
| `aws_autoscaling_group_tag` | `GroupTag` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_autoscaling_lifecycle_hook` | `LifecycleHook` | templated | `name` | `{autoscaling_group_name}/{name}` | yes | low | none |
| `aws_autoscaling_notification` | `Notification` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_autoscaling_policy` | `Policy` | templated | `name` | `{autoscaling_group_name}/{name}` | yes | low | none |
| `aws_autoscaling_schedule` | `Schedule` | templated | `scheduled_action_name` | `{autoscaling_group_name}/{name}` | yes | low | none |
| `aws_launch_configuration` | `LaunchConfiguration` | name | `name` |  | yes | low | none |
