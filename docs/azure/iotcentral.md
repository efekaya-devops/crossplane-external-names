# iotcentral (Azure)

API groups: `iotcentral.azure.m.upbound.io` (cluster-scoped), `iotcentral.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_iotcentral_application` | `Application` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_iotcentral_application_network_rule_set` | `ApplicationNetworkRuleSet` | provider-generated | cloud-generated ID | no | high | none |
