# streamanalytics (Azure)

API groups: `streamanalytics.azure.upbound.io` (cluster-scoped), `streamanalytics.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_stream_analytics_cluster` | `Cluster` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.StreamAnalytics/clusters/{name}` | yes | low | none |
| `azurerm_stream_analytics_function_javascript_uda` | `FunctionJavascriptUda` | templated | `name` | `{stream_analytics_job_id}/functions/{name}` | yes | low | none |
| `azurerm_stream_analytics_job` | `Job` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.StreamAnalytics/streamingJobs/{name}` | yes | low | none |
| `azurerm_stream_analytics_managed_private_endpoint` | `ManagedPrivateEndpoint` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.StreamAnalytics/clusters/{stream_analytics_cluster_name}/privateEndpoints/{name}` | yes | low | none |
| `azurerm_stream_analytics_output_blob` | `OutputBlob` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.StreamAnalytics/streamingJobs/{stream_analytics_job_name}/outputs/{name}` | yes | low | none |
| `azurerm_stream_analytics_output_eventhub` | `OutputEventHub` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.StreamAnalytics/streamingJobs/{stream_analytics_job_name}/outputs/{name}` | yes | low | none |
| `azurerm_stream_analytics_output_function` | `OutputFunction` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.StreamAnalytics/streamingJobs/{stream_analytics_job_name}/outputs/{name}` | yes | low | none |
| `azurerm_stream_analytics_output_mssql` | `OutputMSSQL` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_stream_analytics_output_powerbi` | `OutputPowerBI` | templated | `name` | `{stream_analytics_job_id}/outputs/{name}` | yes | low | none |
| `azurerm_stream_analytics_output_servicebus_queue` | `OutputServiceBusQueue` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_stream_analytics_output_servicebus_topic` | `OutputServiceBusTopic` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_stream_analytics_output_synapse` | `OutputSynapse` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.StreamAnalytics/streamingJobs/{stream_analytics_job_name}/outputs/{name}` | yes | low | none |
| `azurerm_stream_analytics_output_table` | `OutputTable` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.StreamAnalytics/streamingJobs/{stream_analytics_job_name}/outputs/{name}` | yes | low | none |
| `azurerm_stream_analytics_reference_input_blob` | `ReferenceInputBlob` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_stream_analytics_reference_input_mssql` | `ReferenceInputMSSQL` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.StreamAnalytics/streamingJobs/{stream_analytics_job_name}/inputs/{name}` | yes | low | none |
| `azurerm_stream_analytics_stream_input_blob` | `StreamInputBlob` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_stream_analytics_stream_input_eventhub` | `StreamInputEventHub` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_stream_analytics_stream_input_iothub` | `StreamInputIOTHub` | provider-generated | cloud-generated ID |  | no | high | none |
