# azurestackhci (Azure)

API groups: `azurestackhci.azure.upbound.io` (cluster-scoped), `azurestackhci.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_stack_hci_cluster` | `Cluster` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.AzureStackHCI/clusters/{name}` | yes | low | none |
