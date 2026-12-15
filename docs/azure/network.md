# network (Azure)

API groups: `network.azure.m.upbound.io` (cluster-scoped), `network.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_application_gateway` | `ApplicationGateway` | templated | `name` | yes | low | none |
| `azurerm_application_security_group` | `ApplicationSecurityGroup` | templated | `name` | yes | low | none |
| `azurerm_bastion_host` | `BastionHost` | templated | `name` | yes | low | none |
| `azurerm_dns_a_record` | `DNSARecord` | templated | `name` | yes | low | none |
| `azurerm_dns_aaaa_record` | `DNSAAAARecord` | templated | `name` | yes | low | none |
| `azurerm_dns_caa_record` | `DNSCAARecord` | templated | `name` | yes | low | none |
| `azurerm_dns_cname_record` | `DNSCNAMERecord` | templated | `name` | yes | low | none |
| `azurerm_dns_mx_record` | `DNSMXRecord` | templated | `name` | yes | low | none |
| `azurerm_dns_ns_record` | `DNSNSRecord` | templated | `name` | yes | low | none |
| `azurerm_dns_ptr_record` | `DNSPTRRecord` | templated | `name` | yes | low | none |
| `azurerm_dns_srv_record` | `DNSSRVRecord` | templated | `name` | yes | low | none |
| `azurerm_dns_txt_record` | `DNSTXTRecord` | templated | `name` | yes | low | none |
| `azurerm_dns_zone` | `DNSZone` | templated | `name` | yes | low | none |
| `azurerm_express_route_circuit` | `ExpressRouteCircuit` | templated | `name` | yes | low | none |
| `azurerm_express_route_circuit_authorization` | `ExpressRouteCircuitAuthorization` | templated | `name` | yes | low | none |
| `azurerm_express_route_circuit_connection` | `ExpressRouteCircuitConnection` | templated | `name` | yes | low | none |
| `azurerm_express_route_circuit_peering` | `ExpressRouteCircuitPeering` | templated | `peering_type` | yes | low | none |
| `azurerm_express_route_connection` | `ExpressRouteConnection` | templated | `name` | yes | low | none |
| `azurerm_express_route_gateway` | `ExpressRouteGateway` | templated | `name` | yes | low | none |
| `azurerm_express_route_port` | `ExpressRoutePort` | templated | `name` | yes | low | none |
| `azurerm_firewall` | `Firewall` | templated | `name` | yes | low | none |
| `azurerm_firewall_application_rule_collection` | `FirewallApplicationRuleCollection` | templated | `name` | yes | low | none |
| `azurerm_firewall_nat_rule_collection` | `FirewallNATRuleCollection` | templated | `name` | yes | low | none |
| `azurerm_firewall_network_rule_collection` | `FirewallNetworkRuleCollection` | templated | `name` | yes | low | none |
| `azurerm_firewall_policy` | `FirewallPolicy` | templated | `name` | yes | low | none |
| `azurerm_firewall_policy_rule_collection_group` | `FirewallPolicyRuleCollectionGroup` | templated | `name` | yes | low | none |
| `azurerm_frontdoor` | `FrontDoor` | templated | `name` | yes | low | none |
| `azurerm_frontdoor_custom_https_configuration` | `FrontdoorCustomHTTPSConfiguration` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_frontdoor_firewall_policy` | `FrontdoorFirewallPolicy` | templated | `name` | yes | low | none |
| `azurerm_frontdoor_rules_engine` | `FrontdoorRulesEngine` | templated | `name` | yes | low | none |
| `azurerm_ip_group` | `IPGroup` | templated | `name` | yes | low | none |
| `azurerm_lb` | `LoadBalancer` | templated | `name` | yes | low | none |
| `azurerm_lb_backend_address_pool` | `LoadBalancerBackendAddressPool` | templated | `name` | yes | low | none |
| `azurerm_lb_backend_address_pool_address` | `LoadBalancerBackendAddressPoolAddress` | templated | `name` | yes | low | none |
| `azurerm_lb_nat_pool` | `LoadBalancerNatPool` | templated | `name` | yes | low | none |
| `azurerm_lb_nat_rule` | `LoadBalancerNatRule` | templated | `name` | yes | low | none |
| `azurerm_lb_outbound_rule` | `LoadBalancerOutboundRule` | templated | `name` | yes | low | none |
| `azurerm_lb_probe` | `LoadBalancerProbe` | templated | `name` | yes | low | none |
| `azurerm_lb_rule` | `LoadBalancerRule` | templated | `name` | yes | low | none |
| `azurerm_local_network_gateway` | `LocalNetworkGateway` | templated | `name` | yes | low | none |
| `azurerm_nat_gateway` | `NATGateway` | templated | `name` | yes | low | none |
| `azurerm_nat_gateway_public_ip_association` | `NATGatewayPublicIPAssociation` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_nat_gateway_public_ip_prefix_association` | `NATGatewayPublicIPPrefixAssociation` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_network_connection_monitor` | `ConnectionMonitor` | templated | `name` | yes | low | none |
| `azurerm_network_ddos_protection_plan` | `DDoSProtectionPlan` | templated | `name` | yes | low | none |
| `azurerm_network_interface` | `NetworkInterface` | templated | `name` | yes | low | none |
| `azurerm_network_interface_application_security_group_association` | `NetworkInterfaceApplicationSecurityGroupAssociation` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_network_interface_backend_address_pool_association` | `NetworkInterfaceBackendAddressPoolAssociation` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_network_interface_nat_rule_association` | `NetworkInterfaceNatRuleAssociation` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_network_interface_security_group_association` | `NetworkInterfaceSecurityGroupAssociation` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_network_manager` | `Manager` | templated | `name` | yes | low | none |
| `azurerm_network_manager_ipam_pool` | `ManagerIpamPool` | templated | `name` | yes | low | none |
| `azurerm_network_manager_management_group_connection` | `ManagerManagementGroupConnection` | templated | `name` | yes | low | none |
| `azurerm_network_manager_network_group` | `ManagerNetworkGroup` | templated | `name` | yes | low | none |
| `azurerm_network_manager_routing_configuration` | `ManagerRoutingConfiguration` | templated | `name` | yes | low | none |
| `azurerm_network_manager_static_member` | `ManagerStaticMember` | templated | `name` | yes | low | none |
| `azurerm_network_manager_subscription_connection` | `ManagerSubscriptionConnection` | templated | `name` | yes | low | none |
| `azurerm_network_manager_verifier_workspace` | `ManagerVerifierWorkspace` | templated | `name` | yes | low | none |
| `azurerm_network_profile` | `Profile` | templated | `name` | yes | low | none |
| `azurerm_network_security_group` | `SecurityGroup` | templated | `name` | yes | low | none |
| `azurerm_network_security_perimeter` | `SecurityPerimeter` | templated | `name` | yes | low | none |
| `azurerm_network_security_perimeter_access_rule` | `SecurityPerimeterAccessRule` | templated | `name` | yes | low | none |
| `azurerm_network_security_perimeter_association` | `SecurityPerimeterAssociation` | custom (base: templated) | - | no | medium | none |
| `azurerm_network_security_perimeter_profile` | `SecurityPerimeterProfile` | templated | `name` | yes | low | none |
| `azurerm_network_security_rule` | `SecurityRule` | templated | `name` | yes | low | none |
| `azurerm_network_watcher` | `Watcher` | templated | `name` | yes | low | none |
| `azurerm_network_watcher_flow_log` | `WatcherFlowLog` | templated | `name` | yes | low | none |
| `azurerm_point_to_site_vpn_gateway` | `PointToSiteVPNGateway` | templated | `name` | yes | low | none |
| `azurerm_private_dns_a_record` | `PrivateDNSARecord` | templated | `name` | yes | low | none |
| `azurerm_private_dns_aaaa_record` | `PrivateDNSAAAARecord` | templated | `name` | yes | low | none |
| `azurerm_private_dns_cname_record` | `PrivateDNSCNAMERecord` | templated | `name` | yes | low | none |
| `azurerm_private_dns_mx_record` | `PrivateDNSMXRecord` | templated | `name` | yes | low | none |
| `azurerm_private_dns_ptr_record` | `PrivateDNSPTRRecord` | templated | `name` | yes | low | none |
| `azurerm_private_dns_resolver` | `PrivateDNSResolver` | templated | `name` | yes | low | none |
| `azurerm_private_dns_resolver_dns_forwarding_ruleset` | `PrivateDNSResolverDNSForwardingRuleset` | templated | `name` | yes | low | none |
| `azurerm_private_dns_resolver_forwarding_rule` | `PrivateDNSResolverForwardingRule` | templated | `name` | yes | low | none |
| `azurerm_private_dns_resolver_inbound_endpoint` | `PrivateDNSResolverInboundEndpoint` | templated | `name` | yes | low | none |
| `azurerm_private_dns_resolver_outbound_endpoint` | `PrivateDNSResolverOutboundEndpoint` | templated | `name` | yes | low | none |
| `azurerm_private_dns_resolver_virtual_network_link` | `PrivateDNSResolverVirtualNetworkLink` | templated | `name` | yes | low | none |
| `azurerm_private_dns_srv_record` | `PrivateDNSSRVRecord` | templated | `name` | yes | low | none |
| `azurerm_private_dns_txt_record` | `PrivateDNSTXTRecord` | templated | `name` | yes | low | none |
| `azurerm_private_dns_zone` | `PrivateDNSZone` | templated | `name` | yes | low | none |
| `azurerm_private_dns_zone_virtual_network_link` | `PrivateDNSZoneVirtualNetworkLink` | templated | `name` | yes | low | none |
| `azurerm_private_endpoint` | `PrivateEndpoint` | templated | `name` | yes | low | none |
| `azurerm_private_endpoint_application_security_group_association` | `PrivateEndpointApplicationSecurityGroupAssociation` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_private_link_service` | `PrivateLinkService` | templated | `name` | yes | low | none |
| `azurerm_public_ip` | `PublicIP` | templated | `name` | yes | low | none |
| `azurerm_public_ip_prefix` | `PublicIPPrefix` | templated | `name` | yes | low | none |
| `azurerm_route` | `Route` | templated | `name` | yes | low | none |
| `azurerm_route_filter` | `RouteFilter` | templated | `name` | yes | low | none |
| `azurerm_route_map` | `RouteMap` | templated | `name` | yes | low | none |
| `azurerm_route_server` | `RouteServer` | templated | `name` | yes | low | none |
| `azurerm_route_server_bgp_connection` | `RouteServerBGPConnection` | templated | `name` | yes | low | none |
| `azurerm_route_table` | `RouteTable` | templated | `name` | yes | low | none |
| `azurerm_subnet` | `Subnet` | templated | `name` | yes | low | none |
| `azurerm_subnet_nat_gateway_association` | `SubnetNATGatewayAssociation` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_subnet_network_security_group_association` | `SubnetNetworkSecurityGroupAssociation` | provider-generated | cloud-generated ID | no | high | [azure#1091](https://github.com/crossplane-contrib/provider-upjet-azure/issues/1091) closed |
| `azurerm_subnet_route_table_association` | `SubnetRouteTableAssociation` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_subnet_service_endpoint_storage_policy` | `SubnetServiceEndpointStoragePolicy` | templated | `name` | yes | low | none |
| `azurerm_traffic_manager_azure_endpoint` | `TrafficManagerAzureEndpoint` | templated | `name` | yes | low | none |
| `azurerm_traffic_manager_external_endpoint` | `TrafficManagerExternalEndpoint` | templated | `name` | yes | low | none |
| `azurerm_traffic_manager_nested_endpoint` | `TrafficManagerNestedEndpoint` | templated | `name` | yes | low | none |
| `azurerm_traffic_manager_profile` | `TrafficManagerProfile` | templated | `name` | yes | low | none |
| `azurerm_virtual_hub` | `VirtualHub` | templated | `name` | yes | low | none |
| `azurerm_virtual_hub_connection` | `VirtualHubConnection` | templated | `name` | yes | low | none |
| `azurerm_virtual_hub_ip` | `VirtualHubIP` | templated | `name` | yes | low | none |
| `azurerm_virtual_hub_route_table` | `VirtualHubRouteTable` | templated | `name` | yes | low | none |
| `azurerm_virtual_hub_route_table_route` | `VirtualHubRouteTableRoute` | templated | `name` | yes | low | none |
| `azurerm_virtual_hub_routing_intent` | `VirtualHubRoutingIntent` | templated | `name` | yes | low | none |
| `azurerm_virtual_hub_security_partner_provider` | `VirtualHubSecurityPartnerProvider` | templated | `name` | yes | low | none |
| `azurerm_virtual_network` | `VirtualNetwork` | templated | `name` | yes | low | none |
| `azurerm_virtual_network_dns_servers` | `VirtualNetworkDNSServers` | templated | - | no | low | none |
| `azurerm_virtual_network_gateway` | `VirtualNetworkGateway` | templated | `name` | yes | low | none |
| `azurerm_virtual_network_gateway_connection` | `VirtualNetworkGatewayConnection` | templated | `name` | yes | low | none |
| `azurerm_virtual_network_peering` | `VirtualNetworkPeering` | templated | `name` | yes | low | none |
| `azurerm_virtual_wan` | `VirtualWAN` | templated | `name` | yes | low | none |
| `azurerm_vpn_gateway` | `VPNGateway` | templated | `name` | yes | low | none |
| `azurerm_vpn_gateway_connection` | `VPNGatewayConnection` | templated | `name` | yes | low | none |
| `azurerm_vpn_server_configuration` | `VPNServerConfiguration` | templated | `name` | yes | low | none |
| `azurerm_vpn_server_configuration_policy_group` | `VPNServerConfigurationPolicyGroup` | templated | `name` | yes | low | none |
| `azurerm_vpn_site` | `VPNSite` | templated | `name` | yes | low | none |
| `azurerm_web_application_firewall_policy` | `WebApplicationFirewallPolicy` | templated | `name` | yes | low | none |
