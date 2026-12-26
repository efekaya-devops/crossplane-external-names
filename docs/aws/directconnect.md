# directconnect (AWS)

API groups: `directconnect.aws.upbound.io` (cluster-scoped), `directconnect.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_dx_bgp_peer` | `BGPPeer` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_dx_connection` | `Connection` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_dx_connection_association` | `ConnectionAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_dx_gateway` | `Gateway` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_dx_gateway_association` | `GatewayAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_dx_gateway_association_proposal` | `GatewayAssociationProposal` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_dx_hosted_private_virtual_interface` | `HostedPrivateVirtualInterface` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_dx_hosted_private_virtual_interface_accepter` | `HostedPrivateVirtualInterfaceAccepter` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_dx_hosted_public_virtual_interface` | `HostedPublicVirtualInterface` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_dx_hosted_public_virtual_interface_accepter` | `HostedPublicVirtualInterfaceAccepter` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_dx_hosted_transit_virtual_interface` | `HostedTransitVirtualInterface` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_dx_hosted_transit_virtual_interface_accepter` | `HostedTransitVirtualInterfaceAccepter` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_dx_lag` | `Lag` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_dx_private_virtual_interface` | `PrivateVirtualInterface` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_dx_public_virtual_interface` | `PublicVirtualInterface` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_dx_transit_virtual_interface` | `TransitVirtualInterface` | provider-generated | cloud-generated ID |  | no | high | none |
