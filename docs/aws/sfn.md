# sfn (AWS)

API groups: `sfn.aws.upbound.io` (cluster-scoped), `sfn.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_sfn_activity` | `Activity` | templated | `name` | `arn:{partition}:states:{region}:{accountId}:activity:{name}` | yes | low | none |
| `aws_sfn_state_machine` | `StateMachine` | templated | `name` | `arn:{partition}:states:{region}:{accountId}:stateMachine:{name}` | yes | low | none |
