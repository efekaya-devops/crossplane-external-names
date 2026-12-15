# operationalinsights (Azure)

API groups: `operationalinsights.azure.m.upbound.io` (cluster-scoped), `operationalinsights.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_log_analytics_data_export_rule` | `LogAnalyticsDataExportRule` | templated | `name` | yes | low | none |
| `azurerm_log_analytics_datasource_windows_event` | `LogAnalyticsDataSourceWindowsEvent` | templated | `name` | yes | low | none |
| `azurerm_log_analytics_datasource_windows_performance_counter` | `LogAnalyticsDataSourceWindowsPerformanceCounter` | templated | `name` | yes | low | none |
| `azurerm_log_analytics_linked_service` | `LogAnalyticsLinkedService` | templated | - | yes | low | none |
| `azurerm_log_analytics_linked_storage_account` | `LogAnalyticsLinkedStorageAccount` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_log_analytics_query_pack` | `LogAnalyticsQueryPack` | templated | `name` | yes | low | none |
| `azurerm_log_analytics_query_pack_query` | `LogAnalyticsQueryPackQuery` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_log_analytics_saved_search` | `LogAnalyticsSavedSearch` | templated | `name` | yes | low | none |
| `azurerm_log_analytics_workspace` | `Workspace` | templated | `name` | yes | low | none |
