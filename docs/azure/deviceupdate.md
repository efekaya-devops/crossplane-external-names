# deviceupdate (Azure)

API groups: `deviceupdate.azure.m.upbound.io` (cluster-scoped), `deviceupdate.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_iothub_device_update_account` | `IOTHubDeviceUpdateAccount` | templated | `name` | yes | low | none |
| `azurerm_iothub_device_update_instance` | `IOTHubDeviceUpdateInstance` | templated | `name` | yes | low | none |
