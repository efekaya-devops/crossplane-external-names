# servicediscovery (AWS)

API groups: `servicediscovery.aws.upbound.io` (cluster-scoped), `servicediscovery.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_service_discovery_http_namespace` | `HTTPNamespace` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_service_discovery_private_dns_namespace` | `PrivateDNSNamespace` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_service_discovery_public_dns_namespace` | `PublicDNSNamespace` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_service_discovery_service` | `Service` | provider-generated | cloud-generated ID |  | no | high | none |
