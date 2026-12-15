# storagesync (Azure)

API groups: `storagesync.azure.upbound.io` (cluster-scoped), `storagesync.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_storage_sync` | `StorageSync` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.StorageSync/storageSyncServices/{name}` | yes | low | none |
