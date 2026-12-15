# iotcentral (Azure)

API groups: `iotcentral.azure.upbound.io` (cluster-scoped), `iotcentral.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_iotcentral_application` | `Application` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_iotcentral_application_network_rule_set` | `ApplicationNetworkRuleSet` | provider-generated | cloud-generated ID |  | no | high | none |
