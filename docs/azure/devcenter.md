# devcenter (Azure)

API groups: `devcenter.azure.m.upbound.io` (cluster-scoped), `devcenter.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_dev_center` | `Center` | templated | `name` | yes | low | none |
| `azurerm_dev_center_project` | `Project` | templated | `name` | yes | low | none |
