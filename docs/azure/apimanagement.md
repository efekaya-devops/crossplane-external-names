# apimanagement (Azure)

API groups: `apimanagement.azure.m.upbound.io` (cluster-scoped), `apimanagement.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_api_management` | `Management` | templated | `name` | yes | low | none |
| `azurerm_api_management_api` | `API` | templated | `name` | yes | low | none |
| `azurerm_api_management_api_diagnostic` | `APIDiagnostic` | templated | `identifier` | yes | low | none |
| `azurerm_api_management_api_operation` | `APIOperation` | templated | `operation_id` | yes | low | none |
| `azurerm_api_management_api_operation_policy` | `APIOperationPolicy` | templated | - | no | low | none |
| `azurerm_api_management_api_operation_tag` | `APIOperationTag` | templated | `name` | yes | low | none |
| `azurerm_api_management_api_policy` | `APIPolicy` | templated | - | no | low | none |
| `azurerm_api_management_api_release` | `APIRelease` | templated | `name` | yes | low | none |
| `azurerm_api_management_api_schema` | `APISchema` | templated | `schema_id` | yes | low | none |
| `azurerm_api_management_api_tag` | `APITag` | templated | `name` | yes | low | none |
| `azurerm_api_management_api_version_set` | `APIVersionSet` | templated | `name` | yes | low | none |
| `azurerm_api_management_authorization_server` | `AuthorizationServer` | templated | `name` | yes | low | none |
| `azurerm_api_management_backend` | `Backend` | templated | `name` | yes | low | none |
| `azurerm_api_management_certificate` | `Certificate` | templated | `name` | yes | low | none |
| `azurerm_api_management_custom_domain` | `CustomDomain` | templated | - | yes | low | none |
| `azurerm_api_management_diagnostic` | `Diagnostic` | templated | `identifier` | yes | low | none |
| `azurerm_api_management_email_template` | `EmailTemplate` | templated | - | no | low | none |
| `azurerm_api_management_gateway` | `Gateway` | templated | `name` | yes | low | none |
| `azurerm_api_management_gateway_api` | `GatewayAPI` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_api_management_global_schema` | `GlobalSchema` | templated | `schema_id` | yes | low | none |
| `azurerm_api_management_group` | `Group` | templated | `name` | yes | low | none |
| `azurerm_api_management_group_user` | `GroupUser` | templated | - | no | low | none |
| `azurerm_api_management_identity_provider_aad` | `IdentityProviderAAD` | templated | - | no | low | none |
| `azurerm_api_management_identity_provider_facebook` | `IdentityProviderFacebook` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_api_management_identity_provider_google` | `IdentityProviderGoogle` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_api_management_identity_provider_microsoft` | `IdentityProviderMicrosoft` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_api_management_identity_provider_twitter` | `IdentityProviderTwitter` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_api_management_logger` | `Logger` | templated | `name` | yes | low | none |
| `azurerm_api_management_named_value` | `NamedValue` | templated | `name` | yes | low | none |
| `azurerm_api_management_notification_recipient_email` | `NotificationRecipientEmail` | templated | - | no | low | none |
| `azurerm_api_management_notification_recipient_user` | `NotificationRecipientUser` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_api_management_openid_connect_provider` | `OpenIDConnectProvider` | templated | `name` | yes | low | none |
| `azurerm_api_management_policy` | `Policy` | templated | - | no | low | none |
| `azurerm_api_management_policy_fragment` | `PolicyFragment` | templated | - | yes | low | none |
| `azurerm_api_management_product` | `Product` | templated | `product_id` | yes | low | none |
| `azurerm_api_management_product_api` | `ProductAPI` | templated | - | no | low | none |
| `azurerm_api_management_product_group` | `ProductGroup` | templated | - | no | low | none |
| `azurerm_api_management_product_policy` | `ProductPolicy` | templated | - | no | low | none |
| `azurerm_api_management_product_tag` | `ProductTag` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_api_management_redis_cache` | `RedisCache` | templated | `name` | yes | low | none |
| `azurerm_api_management_subscription` | `Subscription` | custom (base: templated) | - | no | medium | none |
| `azurerm_api_management_tag` | `Tag` | templated | `name` | yes | low | none |
| `azurerm_api_management_user` | `User` | templated | `user_id` | yes | low | none |
