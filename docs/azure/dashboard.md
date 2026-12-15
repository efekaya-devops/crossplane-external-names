# dashboard (Azure)

API groups: `dashboard.azure.upbound.io` (cluster-scoped), `dashboard.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_dashboard_grafana` | `Grafana` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Dashboard/grafana/{name}` | yes | low | none |
| `azurerm_dashboard_grafana_managed_private_endpoint` | `GrafanaManagedPrivateEndpoint` | templated | `name` | `{grafana_id}/managedPrivateEndpoints/{name}` | yes | low | none |
