# devopsinfrastructure (Azure)

API groups: `devopsinfrastructure.azure.m.upbound.io` (cluster-scoped), `devopsinfrastructure.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_managed_devops_pool` | `ManagedDevopsPool` | templated | `name` | yes | low | none |
