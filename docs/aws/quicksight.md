# quicksight (AWS)

API groups: `quicksight.aws.m.upbound.io` (cluster-scoped), `quicksight.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_quicksight_group` | `Group` | custom (base: provider-generated) | - | no | medium | none |
| `aws_quicksight_user` | `User` | provider-generated | cloud-generated ID | no | high | none |
