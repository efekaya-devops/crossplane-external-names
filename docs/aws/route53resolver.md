# route53resolver (AWS)

API groups: `route53resolver.aws.upbound.io` (cluster-scoped), `route53resolver.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_route53_resolver_dnssec_config` | `DNSSECConfig` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_route53_resolver_endpoint` | `Endpoint` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_route53_resolver_query_log_config` | `QueryLogConfig` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_route53_resolver_query_log_config_association` | `QueryLogConfigAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_route53_resolver_rule` | `Rule` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_route53_resolver_rule_association` | `RuleAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
