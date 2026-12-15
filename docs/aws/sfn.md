# sfn (AWS)

API groups: `sfn.aws.m.upbound.io` (cluster-scoped), `sfn.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_sfn_activity` | `Activity` | templated | `name` | yes | low | none |
| `aws_sfn_state_machine` | `StateMachine` | templated | `name` | yes | low | none |
