# cdn (Azure)

API groups: `cdn.azure.upbound.io` (cluster-scoped), `cdn.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_cdn_endpoint` | `Endpoint` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Cdn/profiles/{profile_name}/endpoints/{name}` | yes | low | none |
| `azurerm_cdn_frontdoor_custom_domain` | `FrontdoorCustomDomain` | templated | `name` | `{cdn_frontdoor_profile_id}/customDomains/{name}` | yes | low | none |
| `azurerm_cdn_frontdoor_custom_domain_association` | `FrontdoorCustomDomainAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_cdn_frontdoor_endpoint` | `FrontdoorEndpoint` | templated | `name` | `{cdn_frontdoor_profile_id}/afdEndpoints/{name}` | yes | low | none |
| `azurerm_cdn_frontdoor_firewall_policy` | `FrontdoorFirewallPolicy` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Network/frontDoorWebApplicationFirewallPolicies/{name}` | yes | low | none |
| `azurerm_cdn_frontdoor_origin` | `FrontdoorOrigin` | templated | `name` | `{cdn_frontdoor_origin_group_id}/origins/{name}` | yes | low | none |
| `azurerm_cdn_frontdoor_origin_group` | `FrontdoorOriginGroup` | templated | `name` | `{cdn_frontdoor_profile_id}/originGroups/{name}` | yes | low | none |
| `azurerm_cdn_frontdoor_profile` | `FrontdoorProfile` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Cdn/profiles/{name}` | yes | low | none |
| `azurerm_cdn_frontdoor_route` | `FrontdoorRoute` | templated | `name` | `{cdn_frontdoor_endpoint_id}/routes/{name}` | yes | low | none |
| `azurerm_cdn_frontdoor_rule` | `FrontdoorRule` | templated | `name` | `{cdn_frontdoor_rule_set_id}/rules/{name}` | yes | low | none |
| `azurerm_cdn_frontdoor_rule_set` | `FrontdoorRuleSet` | templated | `name` | `{cdn_frontdoor_profile_id}/ruleSets/{name}` | yes | low | none |
| `azurerm_cdn_frontdoor_secret` | `FrontdoorSecret` | templated | `name` | `{cdn_frontdoor_profile_id}/secrets/{name}` | yes | low | none |
| `azurerm_cdn_frontdoor_security_policy` | `FrontdoorSecurityPolicy` | templated | `name` | `{cdn_frontdoor_profile_id}/securityPolicies/{name}` | yes | low | none |
| `azurerm_cdn_profile` | `Profile` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Cdn/profiles/{name}` | yes | low | none |
