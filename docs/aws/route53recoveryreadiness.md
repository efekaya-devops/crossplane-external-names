# route53recoveryreadiness (AWS)

API groups: `route53recoveryreadiness.aws.upbound.io` (cluster-scoped), `route53recoveryreadiness.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_route53recoveryreadiness_cell` | `Cell` | parameter | `cell_name` |  | yes | low | none |
| `aws_route53recoveryreadiness_readiness_check` | `ReadinessCheck` | parameter | `readiness_check_name` |  | yes | low | none |
| `aws_route53recoveryreadiness_recovery_group` | `RecoveryGroup` | parameter | `recovery_group_name` |  | yes | low | none |
| `aws_route53recoveryreadiness_resource_set` | `ResourceSet` | parameter | `resource_set_name` |  | yes | low | none |
