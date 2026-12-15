# route53 (AWS)

API groups: `route53.aws.upbound.io` (cluster-scoped), `route53.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_route53_delegation_set` | `DelegationSet` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_route53_health_check` | `HealthCheck` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_route53_hosted_zone_dnssec` | `HostedZoneDNSSEC` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_route53_query_log` | `QueryLog` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_route53_record` | `Record` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_route53_resolver_config` | `ResolverConfig` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_route53_traffic_policy` | `TrafficPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_route53_traffic_policy_instance` | `TrafficPolicyInstance` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_route53_vpc_association_authorization` | `VPCAssociationAuthorization` | custom (base: provider-generated) | - | `{zone_id}:{vpc_id}` | no | medium | none |
| `aws_route53_zone` | `Zone` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_route53_zone_association` | `ZoneAssociation` | custom (base: provider-generated) | - | `{zone_id}:{vpc_id}` | no | medium | none |
