# certificateregistration (Azure)

API groups: `certificateregistration.azure.upbound.io` (cluster-scoped), `certificateregistration.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_app_service_certificate_order` | `AppServiceCertificateOrder` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.CertificateRegistration/certificateOrders/{name}` | yes | low | none |
