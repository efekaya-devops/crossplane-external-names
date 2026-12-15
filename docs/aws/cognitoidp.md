# cognitoidp (AWS)

API groups: `cognitoidp.aws.upbound.io` (cluster-scoped), `cognitoidp.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_cognito_identity_provider` | `IdentityProvider` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cognito_log_delivery_configuration` | `LogDeliveryConfiguration` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_cognito_resource_server` | `ResourceServer` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cognito_risk_configuration` | `RiskConfiguration` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cognito_user` | `User` | templated | `username` | `{user_pool_id}/{name}` | yes | low | none |
| `aws_cognito_user_group` | `UserGroup` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cognito_user_in_group` | `UserInGroup` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cognito_user_pool` | `UserPool` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cognito_user_pool_client` | `UserPoolClient` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_cognito_user_pool_domain` | `UserPoolDomain` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cognito_user_pool_ui_customization` | `UserPoolUICustomization` | provider-generated | cloud-generated ID |  | no | high | none |
