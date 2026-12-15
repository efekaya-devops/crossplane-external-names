# deviceupdate (Azure)

API groups: `deviceupdate.azure.upbound.io` (cluster-scoped), `deviceupdate.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_iothub_device_update_account` | `IOTHubDeviceUpdateAccount` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DeviceUpdate/accounts/{name}` | yes | low | none |
| `azurerm_iothub_device_update_instance` | `IOTHubDeviceUpdateInstance` | templated | `name` | `{device_update_account_id}/instances/{name}` | yes | low | none |
