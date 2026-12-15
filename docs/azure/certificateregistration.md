# certificateregistration (Azure)

API groups: `certificateregistration.azure.m.upbound.io` (cluster-scoped), `certificateregistration.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_app_service_certificate_order` | `AppServiceCertificateOrder` | templated | `name` | yes | low | none |
