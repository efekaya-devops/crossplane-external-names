# detective (AWS)

API groups: `detective.aws.upbound.io` (cluster-scoped), `detective.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_detective_graph` | `Graph` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_detective_invitation_accepter` | `InvitationAccepter` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_detective_member` | `Member` | provider-generated | cloud-generated ID |  | no | high | none |
