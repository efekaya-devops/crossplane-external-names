# spring (Azure)

API groups: `spring.azure.upbound.io` (cluster-scoped), `spring.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_spring_cloud_application_live_view` | `CloudApplicationLiveView` | templated | `name` | `{spring_cloud_service_id}/applicationLiveViews/{name}` | yes | low | none |
