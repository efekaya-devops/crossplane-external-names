# dashboard (Azure)

API groups: `dashboard.azure.m.upbound.io` (cluster-scoped), `dashboard.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_dashboard_grafana` | `Grafana` | templated | `name` | yes | low | none |
| `azurerm_dashboard_grafana_managed_private_endpoint` | `GrafanaManagedPrivateEndpoint` | templated | `name` | yes | low | none |
