# portal (Azure)

API groups: `portal.azure.upbound.io` (cluster-scoped), `portal.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_portal_dashboard` | `Dashboard` | provider-generated | cloud-generated ID |  | no | high | none |
