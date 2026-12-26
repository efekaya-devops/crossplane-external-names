# cloud9 (AWS)

API groups: `cloud9.aws.upbound.io` (cluster-scoped), `cloud9.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_cloud9_environment_ec2` | `EnvironmentEC2` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cloud9_environment_membership` | `EnvironmentMembership` | templated | - | `{environment_id}#{user_arn}` | no | low | none |
