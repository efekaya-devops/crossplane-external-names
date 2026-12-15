# communication (Azure)

API groups: `communication.azure.upbound.io` (cluster-scoped), `communication.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_communication_service` | `Service` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Communication/communicationServices/{name}` | yes | low | none |
