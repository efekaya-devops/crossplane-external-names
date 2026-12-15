# devcenter (Azure)

API groups: `devcenter.azure.upbound.io` (cluster-scoped), `devcenter.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_dev_center` | `Center` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DevCenter/devCenters/{name}` | yes | low | none |
| `azurerm_dev_center_project` | `Project` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DevCenter/projects/{name}` | yes | low | none |
