# cloudformation (AWS)

API groups: `cloudformation.aws.upbound.io` (cluster-scoped), `cloudformation.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_cloudformation_stack` | `Stack` | custom (base: templated) | - |  | no | medium | none |
| `aws_cloudformation_stack_set` | `StackSet` | name | `name` |  | yes | low | none |
| `aws_cloudformation_stack_set_instance` | `StackSetInstance` | provider-generated | cloud-generated ID |  | no | high | none |
