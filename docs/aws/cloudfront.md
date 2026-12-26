# cloudfront (AWS)

API groups: `cloudfront.aws.upbound.io` (cluster-scoped), `cloudfront.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_cloudfront_cache_policy` | `CachePolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cloudfront_distribution` | `Distribution` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cloudfront_field_level_encryption_config` | `FieldLevelEncryptionConfig` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cloudfront_field_level_encryption_profile` | `FieldLevelEncryptionProfile` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cloudfront_function` | `Function` | name | `name` |  | yes | low | none |
| `aws_cloudfront_key_group` | `KeyGroup` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cloudfront_key_value_store` | `KeyValueStore` | custom (base: name) | - |  | no | medium | none |
| `aws_cloudfront_monitoring_subscription` | `MonitoringSubscription` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cloudfront_origin_access_control` | `OriginAccessControl` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cloudfront_origin_access_identity` | `OriginAccessIdentity` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cloudfront_origin_request_policy` | `OriginRequestPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cloudfront_public_key` | `PublicKey` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cloudfront_realtime_log_config` | `RealtimeLogConfig` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cloudfront_response_headers_policy` | `ResponseHeadersPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cloudfront_vpc_origin` | `VPCOrigin` | custom (base: provider-generated) | - |  | no | medium | none |
