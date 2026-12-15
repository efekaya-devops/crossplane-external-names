# compute (GCP)

API groups: `compute.gcp.m.upbound.io` (cluster-scoped), `compute.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_compute_address` | `Address` | templated | `name` | yes | low | none |
| `google_compute_attached_disk` | `AttachedDisk` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_autoscaler` | `Autoscaler` | templated | `name` | yes | low | none |
| `google_compute_backend_bucket` | `BackendBucket` | templated | `name` | yes | low | none |
| `google_compute_backend_bucket_signed_url_key` | `BackendBucketSignedURLKey` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_backend_service` | `BackendService` | templated | `name` | yes | low | none |
| `google_compute_backend_service_signed_url_key` | `BackendServiceSignedURLKey` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_disk` | `Disk` | templated | `name` | yes | low | none |
| `google_compute_disk_iam_member` | `DiskIAMMember` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_disk_resource_policy_attachment` | `DiskResourcePolicyAttachment` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_external_vpn_gateway` | `ExternalVPNGateway` | templated | `name` | yes | low | none |
| `google_compute_firewall` | `Firewall` | templated | `name` | yes | low | none |
| `google_compute_firewall_policy` | `FirewallPolicy` | custom (base: provider-generated) | - | no | medium | none |
| `google_compute_firewall_policy_association` | `FirewallPolicyAssociation` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_firewall_policy_rule` | `FirewallPolicyRule` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_forwarding_rule` | `ForwardingRule` | templated | `name` | yes | low | none |
| `google_compute_global_address` | `GlobalAddress` | templated | `name` | yes | low | none |
| `google_compute_global_forwarding_rule` | `GlobalForwardingRule` | templated | `name` | yes | low | none |
| `google_compute_global_network_endpoint` | `GlobalNetworkEndpoint` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_global_network_endpoint_group` | `GlobalNetworkEndpointGroup` | templated | `name` | yes | low | none |
| `google_compute_ha_vpn_gateway` | `HaVPNGateway` | templated | `name` | yes | low | none |
| `google_compute_health_check` | `HealthCheck` | templated | `name` | yes | low | none |
| `google_compute_http_health_check` | `HTTPHealthCheck` | templated | `name` | yes | low | none |
| `google_compute_https_health_check` | `HTTPSHealthCheck` | templated | `name` | yes | low | none |
| `google_compute_image` | `Image` | templated | `name` | yes | low | none |
| `google_compute_image_iam_member` | `ImageIAMMember` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_instance` | `Instance` | templated | `name` | yes | low | none |
| `google_compute_instance_from_template` | `InstanceFromTemplate` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_instance_group` | `InstanceGroup` | templated | `name` | yes | low | none |
| `google_compute_instance_group_manager` | `InstanceGroupManager` | templated | `name` | yes | low | none |
| `google_compute_instance_group_named_port` | `InstanceGroupNamedPort` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_instance_iam_member` | `InstanceIAMMember` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_instance_template` | `InstanceTemplate` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_interconnect_attachment` | `InterconnectAttachment` | templated | `name` | yes | low | none |
| `google_compute_managed_ssl_certificate` | `ManagedSSLCertificate` | templated | `name` | yes | low | none |
| `google_compute_network` | `Network` | templated | `name` | yes | low | none |
| `google_compute_network_endpoint` | `NetworkEndpoint` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_network_endpoint_group` | `NetworkEndpointGroup` | templated | `name` | yes | low | none |
| `google_compute_network_firewall_policy` | `NetworkFirewallPolicy` | templated | `name` | yes | low | none |
| `google_compute_network_firewall_policy_association` | `NetworkFirewallPolicyAssociation` | templated | `name` | yes | low | none |
| `google_compute_network_firewall_policy_rule` | `NetworkFirewallPolicyRule` | templated | - | no | low | none |
| `google_compute_network_peering` | `NetworkPeering` | templated | `name` | yes | low | none |
| `google_compute_network_peering_routes_config` | `NetworkPeeringRoutesConfig` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_node_group` | `NodeGroup` | templated | `name` | yes | low | none |
| `google_compute_node_template` | `NodeTemplate` | templated | `name` | yes | low | none |
| `google_compute_packet_mirroring` | `PacketMirroring` | templated | `name` | yes | low | none |
| `google_compute_per_instance_config` | `PerInstanceConfig` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_project_cloud_armor_tier` | `ProjectCloudArmorTier` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_project_default_network_tier` | `ProjectDefaultNetworkTier` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_project_metadata` | `ProjectMetadata` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_project_metadata_item` | `ProjectMetadataItem` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_region_autoscaler` | `RegionAutoscaler` | templated | `name` | yes | low | none |
| `google_compute_region_backend_service` | `RegionBackendService` | templated | `name` | yes | low | none |
| `google_compute_region_disk` | `RegionDisk` | templated | `name` | yes | low | none |
| `google_compute_region_disk_iam_member` | `RegionDiskIAMMember` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_region_disk_resource_policy_attachment` | `RegionDiskResourcePolicyAttachment` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_region_health_check` | `RegionHealthCheck` | templated | `name` | yes | low | none |
| `google_compute_region_instance_group_manager` | `RegionInstanceGroupManager` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_region_network_endpoint` | `RegionNetworkEndpoint` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_region_network_endpoint_group` | `RegionNetworkEndpointGroup` | templated | `name` | yes | low | none |
| `google_compute_region_network_firewall_policy` | `RegionNetworkFirewallPolicy` | templated | `name` | yes | low | none |
| `google_compute_region_network_firewall_policy_association` | `RegionNetworkFirewallPolicyAssociation` | templated | `name` | yes | low | none |
| `google_compute_region_per_instance_config` | `RegionPerInstanceConfig` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_region_security_policy` | `RegionSecurityPolicy` | templated | `name` | yes | low | none |
| `google_compute_region_ssl_certificate` | `RegionSSLCertificate` | templated | `name` | yes | low | none |
| `google_compute_region_ssl_policy` | `RegionSSLPolicy` | templated | `name` | yes | low | none |
| `google_compute_region_target_http_proxy` | `RegionTargetHTTPProxy` | templated | `name` | yes | low | none |
| `google_compute_region_target_https_proxy` | `RegionTargetHTTPSProxy` | templated | `name` | yes | low | none |
| `google_compute_region_target_tcp_proxy` | `RegionTargetTCPProxy` | templated | `name` | yes | low | none |
| `google_compute_region_url_map` | `RegionURLMap` | templated | `name` | yes | low | none |
| `google_compute_reservation` | `Reservation` | templated | `name` | yes | low | none |
| `google_compute_resource_policy` | `ResourcePolicy` | templated | `name` | yes | low | none |
| `google_compute_route` | `Route` | templated | `name` | yes | low | none |
| `google_compute_router` | `Router` | templated | `name` | yes | low | none |
| `google_compute_router_interface` | `RouterInterface` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_router_nat` | `RouterNAT` | templated | `name` | yes | low | none |
| `google_compute_router_peer` | `RouterPeer` | templated | `name` | yes | low | none |
| `google_compute_security_policy` | `SecurityPolicy` | templated | `name` | yes | low | none |
| `google_compute_service_attachment` | `ServiceAttachment` | templated | `name` | yes | low | none |
| `google_compute_shared_vpc_host_project` | `SharedVPCHostProject` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_shared_vpc_service_project` | `SharedVPCServiceProject` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_snapshot` | `Snapshot` | templated | `name` | yes | low | none |
| `google_compute_snapshot_iam_member` | `SnapshotIAMMember` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_ssl_certificate` | `SSLCertificate` | templated | `name` | yes | low | none |
| `google_compute_ssl_policy` | `SSLPolicy` | templated | `name` | yes | low | none |
| `google_compute_subnetwork` | `Subnetwork` | templated | `name` | yes | low | none |
| `google_compute_subnetwork_iam_member` | `SubnetworkIAMMember` | provider-generated | cloud-generated ID | no | high | none |
| `google_compute_target_grpc_proxy` | `TargetGRPCProxy` | templated | `name` | yes | low | none |
| `google_compute_target_http_proxy` | `TargetHTTPProxy` | templated | `name` | yes | low | none |
| `google_compute_target_https_proxy` | `TargetHTTPSProxy` | templated | `name` | yes | low | none |
| `google_compute_target_instance` | `TargetInstance` | templated | `name` | yes | low | none |
| `google_compute_target_pool` | `TargetPool` | templated | `name` | yes | low | none |
| `google_compute_target_ssl_proxy` | `TargetSSLProxy` | templated | `name` | yes | low | none |
| `google_compute_target_tcp_proxy` | `TargetTCPProxy` | templated | `name` | yes | low | none |
| `google_compute_url_map` | `URLMap` | templated | `name` | yes | low | none |
| `google_compute_vpn_gateway` | `VPNGateway` | templated | `name` | yes | low | none |
| `google_compute_vpn_tunnel` | `VPNTunnel` | templated | `name` | yes | low | none |
