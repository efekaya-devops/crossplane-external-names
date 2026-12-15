# devices (Azure)

API groups: `devices.azure.upbound.io` (cluster-scoped), `devices.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_iothub` | `IOTHub` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Devices/iotHubs/{name}` | yes | low | none |
| `azurerm_iothub_certificate` | `IOTHubCertificate` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Devices/iotHubs/{iothub_name}/certificates/{name}` | yes | low | none |
| `azurerm_iothub_consumer_group` | `IOTHubConsumerGroup` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Devices/iotHubs/{iothub_name}/eventHubEndpoints/{eventhub_endpoint_name}/consumerGroups/{name}` | yes | low | none |
| `azurerm_iothub_dps` | `IOTHubDPS` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Devices/provisioningServices/{name}` | yes | low | none |
| `azurerm_iothub_dps_certificate` | `IOTHubDPSCertificate` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Devices/provisioningServices/{iot_dps_name}/certificates/{name}` | yes | low | none |
| `azurerm_iothub_dps_shared_access_policy` | `IOTHubDPSSharedAccessPolicy` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Devices/provisioningServices/{iothub_dps_name}/keys/{name}` | yes | low | none |
| `azurerm_iothub_endpoint_eventhub` | `IOTHubEndpointEventHub` | templated | `name` | `{iothub_id}/endpoints/{name}` | yes | low | none |
| `azurerm_iothub_endpoint_servicebus_queue` | `IOTHubEndpointServiceBusQueue` | templated | `name` | `{iothub_id}/endpoints/{name}` | yes | low | none |
| `azurerm_iothub_endpoint_servicebus_topic` | `IOTHubEndpointServiceBusTopic` | templated | `name` | `{iothub_id}/endpoints/{name}` | yes | low | none |
| `azurerm_iothub_endpoint_storage_container` | `IOTHubEndpointStorageContainer` | templated | `name` | `{iothub_id}/endpoints/{name}` | yes | low | none |
| `azurerm_iothub_enrichment` | `IOTHubEnrichment` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_iothub_fallback_route` | `IOTHubFallbackRoute` | templated | - | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Devices/iotHubs/{iothub_name}/fallbackRoute/default` | no | low | none |
| `azurerm_iothub_route` | `IOTHubRoute` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Devices/iotHubs/{iothub_name}/routes/{name}` | yes | low | none |
| `azurerm_iothub_shared_access_policy` | `IOTHubSharedAccessPolicy` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Devices/iotHubs/{iothub_name}/iotHubKeys/{name}` | yes | low | none |
