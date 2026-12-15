# solutions (Azure)

API groups: `solutions.azure.upbound.io` (cluster-scoped), `solutions.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_managed_application_definition` | `ManagedApplicationDefinition` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Solutions/applicationDefinitions/{name}` | yes | low | none |
