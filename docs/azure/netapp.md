# netapp (Azure)

API groups: `netapp.azure.upbound.io` (cluster-scoped), `netapp.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_netapp_account` | `Account` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.NetApp/netAppAccounts/{name}` | yes | low | none |
| `azurerm_netapp_pool` | `Pool` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.NetApp/netAppAccounts/{account_name}/capacityPools/{name}` | yes | low | none |
| `azurerm_netapp_snapshot` | `Snapshot` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.NetApp/netAppAccounts/{account_name}/capacityPools/{pool_name}/volumes/{volume_name}/snapshots/{name}` | yes | low | none |
| `azurerm_netapp_snapshot_policy` | `SnapshotPolicy` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.NetApp/netAppAccounts/{account_name}/snapshotPolicies/{name}` | yes | low | none |
| `azurerm_netapp_volume` | `Volume` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.NetApp/netAppAccounts/{account_name}/capacityPools/{pool_name}/volumes/{name}` | yes | low | none |
