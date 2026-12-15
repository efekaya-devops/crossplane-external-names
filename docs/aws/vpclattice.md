# vpclattice (AWS)

API groups: `vpclattice.aws.upbound.io` (cluster-scoped), `vpclattice.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_vpclattice_access_log_subscription` | `AccessLogSubscription` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpclattice_auth_policy` | `AuthPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpclattice_listener` | `Listener` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpclattice_listener_rule` | `ListenerRule` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpclattice_resource_configuration` | `ResourceConfiguration` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_vpclattice_resource_gateway` | `ResourceGateway` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_vpclattice_resource_policy` | `ResourcePolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpclattice_service` | `Service` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpclattice_service_network` | `ServiceNetwork` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpclattice_service_network_resource_association` | `ServiceNetworkResourceAssociation` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_vpclattice_service_network_service_association` | `ServiceNetworkServiceAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpclattice_service_network_vpc_association` | `ServiceNetworkVPCAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpclattice_target_group` | `TargetGroup` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_vpclattice_target_group_attachment` | `TargetGroupAttachment` | provider-generated | cloud-generated ID |  | no | high | none |
