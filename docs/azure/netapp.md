# netapp (Azure)

API groups: `netapp.azure.m.upbound.io` (cluster-scoped), `netapp.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_netapp_account` | `Account` | templated | `name` | yes | low | none |
| `azurerm_netapp_pool` | `Pool` | templated | `name` | yes | low | none |
| `azurerm_netapp_snapshot` | `Snapshot` | templated | `name` | yes | low | none |
| `azurerm_netapp_snapshot_policy` | `SnapshotPolicy` | templated | `name` | yes | low | none |
| `azurerm_netapp_volume` | `Volume` | templated | `name` | yes | low | none |
