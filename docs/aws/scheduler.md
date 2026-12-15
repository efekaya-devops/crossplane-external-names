# scheduler (AWS)

API groups: `scheduler.aws.upbound.io` (cluster-scoped), `scheduler.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_scheduler_schedule` | `Schedule` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_scheduler_schedule_group` | `ScheduleGroup` | provider-generated | cloud-generated ID |  | no | high | none |
