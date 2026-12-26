# ram (AWS)

API groups: `ram.aws.upbound.io` (cluster-scoped), `ram.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_ram_principal_association` | `PrincipalAssociation` | custom (base: provider-generated) | - | `{resource_share_arn},{principal}` | no | medium | none |
| `aws_ram_resource_association` | `ResourceAssociation` | custom (base: provider-generated) | - | `{resource_share_arn},{resource_arn}` | no | medium | none |
| `aws_ram_resource_share` | `ResourceShare` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ram_resource_share_accepter` | `ResourceShareAccepter` | provider-generated | cloud-generated ID |  | no | high | none |
