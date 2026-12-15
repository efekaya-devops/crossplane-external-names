# devices (Azure)

API groups: `devices.azure.m.upbound.io` (cluster-scoped), `devices.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_iothub` | `IOTHub` | templated | `name` | yes | low | none |
| `azurerm_iothub_certificate` | `IOTHubCertificate` | templated | `name` | yes | low | none |
| `azurerm_iothub_consumer_group` | `IOTHubConsumerGroup` | templated | `name` | yes | low | none |
| `azurerm_iothub_dps` | `IOTHubDPS` | templated | `name` | yes | low | none |
| `azurerm_iothub_dps_certificate` | `IOTHubDPSCertificate` | templated | `name` | yes | low | none |
| `azurerm_iothub_dps_shared_access_policy` | `IOTHubDPSSharedAccessPolicy` | templated | `name` | yes | low | none |
| `azurerm_iothub_endpoint_eventhub` | `IOTHubEndpointEventHub` | templated | `name` | yes | low | none |
| `azurerm_iothub_endpoint_servicebus_queue` | `IOTHubEndpointServiceBusQueue` | templated | `name` | yes | low | none |
| `azurerm_iothub_endpoint_servicebus_topic` | `IOTHubEndpointServiceBusTopic` | templated | `name` | yes | low | none |
| `azurerm_iothub_endpoint_storage_container` | `IOTHubEndpointStorageContainer` | templated | `name` | yes | low | none |
| `azurerm_iothub_enrichment` | `IOTHubEnrichment` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_iothub_fallback_route` | `IOTHubFallbackRoute` | templated | - | no | low | none |
| `azurerm_iothub_route` | `IOTHubRoute` | templated | `name` | yes | low | none |
| `azurerm_iothub_shared_access_policy` | `IOTHubSharedAccessPolicy` | templated | `name` | yes | low | none |
