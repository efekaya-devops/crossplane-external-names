# ec2 (AWS)

API groups: `ec2.aws.upbound.io` (cluster-scoped), `ec2.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_ami` | `AMI` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ami_copy` | `AMICopy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ami_launch_permission` | `AMILaunchPermission` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_customer_gateway` | `CustomerGateway` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_default_network_acl` | `DefaultNetworkACL` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_default_route_table` | `DefaultRouteTable` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_default_security_group` | `DefaultSecurityGroup` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_default_subnet` | `DefaultSubnet` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_default_vpc` | `DefaultVPC` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_default_vpc_dhcp_options` | `DefaultVPCDHCPOptions` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ebs_default_kms_key` | `EBSDefaultKMSKey` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ebs_encryption_by_default` | `EBSEncryptionByDefault` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ebs_snapshot` | `EBSSnapshot` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ebs_snapshot_copy` | `EBSSnapshotCopy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ebs_snapshot_import` | `EBSSnapshotImport` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ebs_volume` | `EBSVolume` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_availability_zone_group` | `AvailabilityZoneGroup` | parameter | `group_name` |  | yes | low | none |
| `aws_ec2_capacity_block_reservation` | `CapacityBlockReservation` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_ec2_capacity_reservation` | `CapacityReservation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_carrier_gateway` | `CarrierGateway` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_fleet` | `Fleet` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_host` | `Host` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_instance_state` | `InstanceState` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_managed_prefix_list` | `ManagedPrefixList` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_managed_prefix_list_entry` | `ManagedPrefixListEntry` | custom (base: provider-generated) | - | `{prefix_list_id},{cidr}` | no | medium | none |
| `aws_ec2_network_insights_analysis` | `NetworkInsightsAnalysis` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_network_insights_path` | `NetworkInsightsPath` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_serial_console_access` | `SerialConsoleAccess` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_subnet_cidr_reservation` | `SubnetCidrReservation` | provider-generated | cloud-generated ID |  | no | high | [aws#1482](https://github.com/crossplane-contrib/provider-upjet-aws/issues/1482) open |
| `aws_ec2_tag` | `Tag` | templated | - | `{resource_id},{key}` | no | low | none |
| `aws_ec2_traffic_mirror_filter` | `TrafficMirrorFilter` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_traffic_mirror_filter_rule` | `TrafficMirrorFilterRule` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_transit_gateway` | `TransitGateway` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_transit_gateway_connect` | `TransitGatewayConnect` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_transit_gateway_connect_peer` | `TransitGatewayConnectPeer` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_transit_gateway_multicast_domain` | `TransitGatewayMulticastDomain` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_transit_gateway_multicast_domain_association` | `TransitGatewayMulticastDomainAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_transit_gateway_multicast_group_member` | `TransitGatewayMulticastGroupMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_transit_gateway_multicast_group_source` | `TransitGatewayMulticastGroupSource` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_transit_gateway_peering_attachment` | `TransitGatewayPeeringAttachment` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_transit_gateway_peering_attachment_accepter` | `TransitGatewayPeeringAttachmentAccepter` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_transit_gateway_policy_table` | `TransitGatewayPolicyTable` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_transit_gateway_prefix_list_reference` | `TransitGatewayPrefixListReference` | custom (base: provider-generated) | - | `{transit_gateway_route_table_id}_{prefix_list_id}` | no | medium | none |
| `aws_ec2_transit_gateway_route` | `TransitGatewayRoute` | custom (base: provider-generated) | - | `{transit_gateway_route_table_id}_{destination_cidr_block}` | no | medium | none |
| `aws_ec2_transit_gateway_route_table` | `TransitGatewayRouteTable` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_transit_gateway_route_table_association` | `TransitGatewayRouteTableAssociation` | custom (base: provider-generated) | - | `{transit_gateway_route_table_id}_{transit_gateway_attachment_id}` | no | medium | none |
| `aws_ec2_transit_gateway_route_table_propagation` | `TransitGatewayRouteTablePropagation` | custom (base: provider-generated) | - | `{transit_gateway_route_table_id}_{transit_gateway_attachment_id}` | no | medium | none |
| `aws_ec2_transit_gateway_vpc_attachment` | `TransitGatewayVPCAttachment` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ec2_transit_gateway_vpc_attachment_accepter` | `TransitGatewayVPCAttachmentAccepter` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_egress_only_internet_gateway` | `EgressOnlyInternetGateway` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_eip` | `EIP` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_eip_association` | `EIPAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_flow_log` | `FlowLog` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_instance` | `Instance` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_internet_gateway` | `InternetGateway` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_key_pair` | `KeyPair` | parameter | `key_name` |  | yes | low | none |
| `aws_launch_template` | `LaunchTemplate` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_main_route_table_association` | `MainRouteTableAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_nat_gateway` | `NATGateway` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_network_acl` | `NetworkACL` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_network_acl_rule` | `NetworkACLRule` | provider-generated | cloud-generated ID |  | no | high | [aws#1482](https://github.com/crossplane-contrib/provider-upjet-aws/issues/1482) open |
| `aws_network_interface` | `NetworkInterface` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_network_interface_attachment` | `NetworkInterfaceAttachment` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_network_interface_sg_attachment` | `NetworkInterfaceSgAttachment` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_placement_group` | `PlacementGroup` | name | `name` |  | yes | low | none |
| `aws_route` | `Route` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_route_table` | `RouteTable` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_route_table_association` | `RouteTableAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_security_group` | `SecurityGroup` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_security_group_rule` | `SecurityGroupRule` | provider-generated | cloud-generated ID |  | no | high | [aws#1482](https://github.com/crossplane-contrib/provider-upjet-aws/issues/1482) open |
| `aws_snapshot_create_volume_permission` | `SnapshotCreateVolumePermission` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_spot_datafeed_subscription` | `SpotDatafeedSubscription` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_spot_fleet_request` | `SpotFleetRequest` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_spot_instance_request` | `SpotInstanceRequest` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_subnet` | `Subnet` | provider-generated | cloud-generated ID |  | no | high | [aws#1482](https://github.com/crossplane-contrib/provider-upjet-aws/issues/1482) open |
| `aws_volume_attachment` | `VolumeAttachment` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpc` | `VPC` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpc_dhcp_options` | `VPCDHCPOptions` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpc_dhcp_options_association` | `VPCDHCPOptionsAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpc_endpoint` | `VPCEndpoint` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpc_endpoint_connection_accepter` | `VPCEndpointConnectionAccepter` | templated | - | `{vpc_endpoint_service_id}_{vpc_endpoint_id}` | no | low | none |
| `aws_vpc_endpoint_connection_notification` | `VPCEndpointConnectionNotification` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpc_endpoint_route_table_association` | `VPCEndpointRouteTableAssociation` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_vpc_endpoint_security_group_association` | `VPCEndpointSecurityGroupAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpc_endpoint_service` | `VPCEndpointService` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpc_endpoint_service_allowed_principal` | `VPCEndpointServiceAllowedPrincipal` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpc_endpoint_subnet_association` | `VPCEndpointSubnetAssociation` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_vpc_ipam` | `VPCIpam` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpc_ipam_pool` | `VPCIpamPool` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpc_ipam_pool_cidr` | `VPCIpamPoolCidr` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpc_ipam_pool_cidr_allocation` | `VPCIpamPoolCidrAllocation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpc_ipam_scope` | `VPCIpamScope` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpc_ipv4_cidr_block_association` | `VPCIPv4CidrBlockAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpc_ipv6_cidr_block_association` | `VPCIPv6CidrBlockAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpc_peering_connection` | `VPCPeeringConnection` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpc_peering_connection_accepter` | `VPCPeeringConnectionAccepter` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpc_peering_connection_options` | `VPCPeeringConnectionOptions` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpc_security_group_egress_rule` | `SecurityGroupEgressRule` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_vpc_security_group_ingress_rule` | `SecurityGroupIngressRule` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_vpn_connection` | `VPNConnection` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpn_connection_route` | `VPNConnectionRoute` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpn_gateway` | `VPNGateway` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpn_gateway_attachment` | `VPNGatewayAttachment` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpn_gateway_route_propagation` | `VPNGatewayRoutePropagation` | provider-generated | cloud-generated ID |  | no | high | none |
