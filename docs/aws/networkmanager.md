# networkmanager (AWS)

API groups: `networkmanager.aws.m.upbound.io` (cluster-scoped), `networkmanager.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_networkmanager_attachment_accepter` | `AttachmentAccepter` | provider-generated | cloud-generated ID | no | high | none |
| `aws_networkmanager_connect_attachment` | `ConnectAttachment` | provider-generated | cloud-generated ID | no | high | none |
| `aws_networkmanager_connection` | `Connection` | provider-generated | cloud-generated ID | no | high | none |
| `aws_networkmanager_core_network` | `CoreNetwork` | provider-generated | cloud-generated ID | no | high | none |
| `aws_networkmanager_customer_gateway_association` | `CustomerGatewayAssociation` | templated | - | no | low | none |
| `aws_networkmanager_device` | `Device` | provider-generated | cloud-generated ID | no | high | none |
| `aws_networkmanager_global_network` | `GlobalNetwork` | provider-generated | cloud-generated ID | no | high | none |
| `aws_networkmanager_link` | `Link` | provider-generated | cloud-generated ID | no | high | none |
| `aws_networkmanager_link_association` | `LinkAssociation` | templated | - | no | low | none |
| `aws_networkmanager_site` | `Site` | provider-generated | cloud-generated ID | no | high | none |
| `aws_networkmanager_transit_gateway_connect_peer_association` | `TransitGatewayConnectPeerAssociation` | templated | - | no | low | none |
| `aws_networkmanager_transit_gateway_registration` | `TransitGatewayRegistration` | templated | - | no | low | none |
| `aws_networkmanager_vpc_attachment` | `VPCAttachment` | provider-generated | cloud-generated ID | no | high | none |
