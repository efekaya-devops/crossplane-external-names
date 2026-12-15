# apimanagement (Azure)

API groups: `apimanagement.azure.upbound.io` (cluster-scoped), `apimanagement.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_api_management` | `Management` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{name}` | yes | low | none |
| `azurerm_api_management_api` | `API` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/apis/{name};rev={revision}` | yes | low | none |
| `azurerm_api_management_api_diagnostic` | `APIDiagnostic` | templated | `identifier` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/apis/{api_name}/diagnostics/{name}` | yes | low | none |
| `azurerm_api_management_api_operation` | `APIOperation` | templated | `operation_id` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/apis/{api_name}/operations/{name}` | yes | low | none |
| `azurerm_api_management_api_operation_policy` | `APIOperationPolicy` | templated | - | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/apis/{api_name}/operations/{operation_id}` | no | low | none |
| `azurerm_api_management_api_operation_tag` | `APIOperationTag` | templated | `name` | `{api_operation_id}/tags/{name}` | yes | low | none |
| `azurerm_api_management_api_policy` | `APIPolicy` | templated | - | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/apis/{api_name}` | no | low | none |
| `azurerm_api_management_api_release` | `APIRelease` | templated | `name` | `{api_id}/releases/{name}` | yes | low | none |
| `azurerm_api_management_api_schema` | `APISchema` | templated | `schema_id` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/apis/{api_name}/schemas/{name}` | yes | low | none |
| `azurerm_api_management_api_tag` | `APITag` | templated | `name` | `{api_id}/tags/{name}` | yes | low | none |
| `azurerm_api_management_api_version_set` | `APIVersionSet` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/apiVersionSets/{name}` | yes | low | none |
| `azurerm_api_management_authorization_server` | `AuthorizationServer` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/authorizationServers/{name}` | yes | low | none |
| `azurerm_api_management_backend` | `Backend` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/backends/{name}` | yes | low | none |
| `azurerm_api_management_certificate` | `Certificate` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/certificates/{name}` | yes | low | none |
| `azurerm_api_management_custom_domain` | `CustomDomain` | templated | - | `{api_management_id}/customDomains/{name}` | yes | low | none |
| `azurerm_api_management_diagnostic` | `Diagnostic` | templated | `identifier` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/diagnostics/{name}` | yes | low | none |
| `azurerm_api_management_email_template` | `EmailTemplate` | templated | - | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/templates/{template_name}` | no | low | none |
| `azurerm_api_management_gateway` | `Gateway` | templated | `name` | `{api_management_id}/gateways/{name}` | yes | low | none |
| `azurerm_api_management_gateway_api` | `GatewayAPI` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_api_management_global_schema` | `GlobalSchema` | templated | `schema_id` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/schemas/{name}` | yes | low | none |
| `azurerm_api_management_group` | `Group` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/groups/{name}` | yes | low | none |
| `azurerm_api_management_group_user` | `GroupUser` | templated | - | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/groups/{group_name}/users/{user_id}` | no | low | none |
| `azurerm_api_management_identity_provider_aad` | `IdentityProviderAAD` | templated | - | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/identityProviders/aad` | no | low | none |
| `azurerm_api_management_identity_provider_facebook` | `IdentityProviderFacebook` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_api_management_identity_provider_google` | `IdentityProviderGoogle` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_api_management_identity_provider_microsoft` | `IdentityProviderMicrosoft` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_api_management_identity_provider_twitter` | `IdentityProviderTwitter` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_api_management_logger` | `Logger` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/loggers/{name}` | yes | low | none |
| `azurerm_api_management_named_value` | `NamedValue` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/namedValues/{name}` | yes | low | none |
| `azurerm_api_management_notification_recipient_email` | `NotificationRecipientEmail` | templated | - | `{api_management_id}/notifications/{notification_type}/recipientEmails/{email}` | no | low | none |
| `azurerm_api_management_notification_recipient_user` | `NotificationRecipientUser` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_api_management_openid_connect_provider` | `OpenIDConnectProvider` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/openidConnectProviders/{name}` | yes | low | none |
| `azurerm_api_management_policy` | `Policy` | templated | - | `{api_management_id}` | no | low | none |
| `azurerm_api_management_policy_fragment` | `PolicyFragment` | templated | - | `{api_management_id}/policyFragments/{name}` | yes | low | none |
| `azurerm_api_management_product` | `Product` | templated | `product_id` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/products/{name}` | yes | low | none |
| `azurerm_api_management_product_api` | `ProductAPI` | templated | - | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/products/{product_id}/apis/{api_name}` | no | low | none |
| `azurerm_api_management_product_group` | `ProductGroup` | templated | - | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/products/{product_id}/groups/{group_name}` | no | low | none |
| `azurerm_api_management_product_policy` | `ProductPolicy` | templated | - | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/products/{product_id}` | no | low | none |
| `azurerm_api_management_product_tag` | `ProductTag` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_api_management_redis_cache` | `RedisCache` | templated | `name` | `{api_management_id}/caches/{name}` | yes | low | none |
| `azurerm_api_management_subscription` | `Subscription` | custom (base: templated) | - |  | no | medium | none |
| `azurerm_api_management_tag` | `Tag` | templated | `name` | `{api_management_id}/tags/{name}` | yes | low | none |
| `azurerm_api_management_user` | `User` | templated | `user_id` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ApiManagement/service/{api_management_name}/users/{name}` | yes | low | none |
