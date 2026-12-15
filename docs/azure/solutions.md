# solutions (Azure)

API groups: `solutions.azure.m.upbound.io` (cluster-scoped), `solutions.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_managed_application_definition` | `ManagedApplicationDefinition` | templated | `name` | yes | low | none |
