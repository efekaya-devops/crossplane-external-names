# serverlessrepo (AWS)

API groups: `serverlessrepo.aws.upbound.io` (cluster-scoped), `serverlessrepo.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_serverlessapplicationrepository_cloudformation_stack` | `CloudFormationStack` | provider-generated | cloud-generated ID |  | no | high | none |
