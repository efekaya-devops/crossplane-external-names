# wafv2 (AWS)

API groups: `wafv2.aws.upbound.io` (cluster-scoped), `wafv2.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_wafv2_ip_set` | `IPSet` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_wafv2_regex_pattern_set` | `RegexPatternSet` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_wafv2_rule_group` | `RuleGroup` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_wafv2_web_acl` | `WebACL` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_wafv2_web_acl_association` | `WebACLAssociation` | templated | - | `{web_acl_arn},{resource_arn}` | no | low | none |
| `aws_wafv2_web_acl_logging_configuration` | `WebACLLoggingConfiguration` | templated | - | `{resource_arn}` | no | low | none |
| `aws_wafv2_web_acl_rule_group_association` | `WebACLRuleGroupAssociation` | custom (base: provider-generated) | - |  | no | medium | none |
