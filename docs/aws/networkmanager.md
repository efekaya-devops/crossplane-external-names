# networkmanager (AWS)

API groups: `networkmanager.aws.upbound.io` (cluster-scoped), `networkmanager.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_networkmanager_attachment_accepter` | `AttachmentAccepter` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_networkmanager_connect_attachment` | `ConnectAttachment` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_networkmanager_connection` | `Connection` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_networkmanager_core_network` | `CoreNetwork` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_networkmanager_customer_gateway_association` | `CustomerGatewayAssociation` | templated | - | `{global_network_id},arn:{partition}:ec2:{region}:{accountId}:customer-gateway/{customer_gateway_arn}` | no | low | none |
| `aws_networkmanager_device` | `Device` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_networkmanager_global_network` | `GlobalNetwork` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_networkmanager_link` | `Link` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_networkmanager_link_association` | `LinkAssociation` | templated | - | `{global_network_id},{link_id},{device_id}` | no | low | none |
| `aws_networkmanager_site` | `Site` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_networkmanager_transit_gateway_connect_peer_association` | `TransitGatewayConnectPeerAssociation` | templated | - | `{global_network_id},arn:{partition}:ec2:{region}:{accountId}:transit-gateway-connect-peer/{transit_gateway_connect_peer_arn}` | no | low | none |
| `aws_networkmanager_transit_gateway_registration` | `TransitGatewayRegistration` | templated | - | `{global_network_id},{transit_gateway_arn}` | no | low | none |
| `aws_networkmanager_vpc_attachment` | `VPCAttachment` | provider-generated | cloud-generated ID |  | no | high | none |
