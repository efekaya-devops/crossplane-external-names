# cognitoidentity (AWS)

API groups: `cognitoidentity.aws.upbound.io` (cluster-scoped), `cognitoidentity.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_cognito_identity_pool` | `Pool` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cognito_identity_pool_provider_principal_tag` | `CognitoIdentityPoolProviderPrincipalTag` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cognito_identity_pool_roles_attachment` | `PoolRolesAttachment` | provider-generated | cloud-generated ID |  | no | high | none |
