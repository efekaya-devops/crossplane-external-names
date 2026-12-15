# streamanalytics (Azure)

API groups: `streamanalytics.azure.m.upbound.io` (cluster-scoped), `streamanalytics.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_stream_analytics_cluster` | `Cluster` | templated | `name` | yes | low | none |
| `azurerm_stream_analytics_function_javascript_uda` | `FunctionJavascriptUda` | templated | `name` | yes | low | none |
| `azurerm_stream_analytics_job` | `Job` | templated | `name` | yes | low | none |
| `azurerm_stream_analytics_managed_private_endpoint` | `ManagedPrivateEndpoint` | templated | `name` | yes | low | none |
| `azurerm_stream_analytics_output_blob` | `OutputBlob` | templated | `name` | yes | low | none |
| `azurerm_stream_analytics_output_eventhub` | `OutputEventHub` | templated | `name` | yes | low | none |
| `azurerm_stream_analytics_output_function` | `OutputFunction` | templated | `name` | yes | low | none |
| `azurerm_stream_analytics_output_mssql` | `OutputMSSQL` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_stream_analytics_output_powerbi` | `OutputPowerBI` | templated | `name` | yes | low | none |
| `azurerm_stream_analytics_output_servicebus_queue` | `OutputServiceBusQueue` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_stream_analytics_output_servicebus_topic` | `OutputServiceBusTopic` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_stream_analytics_output_synapse` | `OutputSynapse` | templated | `name` | yes | low | none |
| `azurerm_stream_analytics_output_table` | `OutputTable` | templated | `name` | yes | low | none |
| `azurerm_stream_analytics_reference_input_blob` | `ReferenceInputBlob` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_stream_analytics_reference_input_mssql` | `ReferenceInputMSSQL` | templated | `name` | yes | low | none |
| `azurerm_stream_analytics_stream_input_blob` | `StreamInputBlob` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_stream_analytics_stream_input_eventhub` | `StreamInputEventHub` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_stream_analytics_stream_input_iothub` | `StreamInputIOTHub` | provider-generated | cloud-generated ID | no | high | none |
