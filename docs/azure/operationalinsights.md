# operationalinsights (Azure)

API groups: `operationalinsights.azure.upbound.io` (cluster-scoped), `operationalinsights.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_log_analytics_data_export_rule` | `LogAnalyticsDataExportRule` | templated | `name` | `{workspace_resource_id}/dataExports/{name}` | yes | low | none |
| `azurerm_log_analytics_datasource_windows_event` | `LogAnalyticsDataSourceWindowsEvent` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.OperationalInsights/workspaces/{workspace_name}/dataSources/{name}` | yes | low | none |
| `azurerm_log_analytics_datasource_windows_performance_counter` | `LogAnalyticsDataSourceWindowsPerformanceCounter` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.OperationalInsights/workspaces/{workspace_name}/dataSources/{name}` | yes | low | none |
| `azurerm_log_analytics_linked_service` | `LogAnalyticsLinkedService` | templated | - | `{workspace_id}/linkedServices/{name}` | yes | low | none |
| `azurerm_log_analytics_linked_storage_account` | `LogAnalyticsLinkedStorageAccount` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_log_analytics_query_pack` | `LogAnalyticsQueryPack` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.OperationalInsights/queryPacks/{name}` | yes | low | none |
| `azurerm_log_analytics_query_pack_query` | `LogAnalyticsQueryPackQuery` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_log_analytics_saved_search` | `LogAnalyticsSavedSearch` | templated | `name` | `{log_analytics_workspace_id}/savedSearches/{name}` | yes | low | none |
| `azurerm_log_analytics_workspace` | `Workspace` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.OperationalInsights/workspaces/{name}` | yes | low | none |
