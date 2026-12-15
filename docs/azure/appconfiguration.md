# appconfiguration (Azure)

API groups: `appconfiguration.azure.m.upbound.io` (cluster-scoped), `appconfiguration.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_app_configuration` | `Configuration` | templated | `name` | yes | low | none |
| `azurerm_app_configuration_key` | `Key` | provider-generated | cloud-generated ID | no | high | none |
