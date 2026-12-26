# quicksight (AWS)

API groups: `quicksight.aws.upbound.io` (cluster-scoped), `quicksight.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_quicksight_group` | `Group` | custom (base: provider-generated) | - | `{aws_account_id}/{namespace}/{group_name}` | no | medium | none |
| `aws_quicksight_user` | `User` | provider-generated | cloud-generated ID |  | no | high | none |
