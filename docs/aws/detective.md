# detective (AWS)

API groups: `detective.aws.m.upbound.io` (cluster-scoped), `detective.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_detective_graph` | `Graph` | provider-generated | cloud-generated ID | no | high | none |
| `aws_detective_invitation_accepter` | `InvitationAccepter` | provider-generated | cloud-generated ID | no | high | none |
| `aws_detective_member` | `Member` | provider-generated | cloud-generated ID | no | high | none |
