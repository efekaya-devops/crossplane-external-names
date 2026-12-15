# appconfiguration (Azure)

API groups: `appconfiguration.azure.upbound.io` (cluster-scoped), `appconfiguration.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_app_configuration` | `Configuration` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.AppConfiguration/configurationStores/{name}` | yes | low | none |
| `azurerm_app_configuration_key` | `Key` | provider-generated | cloud-generated ID |  | no | high | none |
