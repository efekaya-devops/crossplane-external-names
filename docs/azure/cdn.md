# cdn (Azure)

API groups: `cdn.azure.m.upbound.io` (cluster-scoped), `cdn.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_cdn_endpoint` | `Endpoint` | templated | `name` | yes | low | none |
| `azurerm_cdn_frontdoor_custom_domain` | `FrontdoorCustomDomain` | templated | `name` | yes | low | none |
| `azurerm_cdn_frontdoor_custom_domain_association` | `FrontdoorCustomDomainAssociation` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_cdn_frontdoor_endpoint` | `FrontdoorEndpoint` | templated | `name` | yes | low | none |
| `azurerm_cdn_frontdoor_firewall_policy` | `FrontdoorFirewallPolicy` | templated | `name` | yes | low | none |
| `azurerm_cdn_frontdoor_origin` | `FrontdoorOrigin` | templated | `name` | yes | low | none |
| `azurerm_cdn_frontdoor_origin_group` | `FrontdoorOriginGroup` | templated | `name` | yes | low | none |
| `azurerm_cdn_frontdoor_profile` | `FrontdoorProfile` | templated | `name` | yes | low | none |
| `azurerm_cdn_frontdoor_route` | `FrontdoorRoute` | templated | `name` | yes | low | none |
| `azurerm_cdn_frontdoor_rule` | `FrontdoorRule` | templated | `name` | yes | low | none |
| `azurerm_cdn_frontdoor_rule_set` | `FrontdoorRuleSet` | templated | `name` | yes | low | none |
| `azurerm_cdn_frontdoor_secret` | `FrontdoorSecret` | templated | `name` | yes | low | none |
| `azurerm_cdn_frontdoor_security_policy` | `FrontdoorSecurityPolicy` | templated | `name` | yes | low | none |
| `azurerm_cdn_profile` | `Profile` | templated | `name` | yes | low | none |
