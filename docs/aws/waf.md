# waf (AWS)

API groups: `waf.aws.upbound.io` (cluster-scoped), `waf.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_waf_byte_match_set` | `ByteMatchSet` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_waf_geo_match_set` | `GeoMatchSet` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_waf_ipset` | `IPSet` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_waf_rate_based_rule` | `RateBasedRule` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_waf_regex_match_set` | `RegexMatchSet` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_waf_regex_pattern_set` | `RegexPatternSet` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_waf_rule` | `Rule` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_waf_size_constraint_set` | `SizeConstraintSet` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_waf_sql_injection_match_set` | `SQLInjectionMatchSet` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_waf_web_acl` | `WebACL` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_waf_xss_match_set` | `XSSMatchSet` | provider-generated | cloud-generated ID |  | no | high | none |
