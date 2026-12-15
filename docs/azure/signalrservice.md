# signalrservice (Azure)

API groups: `signalrservice.azure.upbound.io` (cluster-scoped), `signalrservice.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_signalr_service` | `Service` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.SignalRService/signalR/{name}` | yes | low | none |
| `azurerm_signalr_service_network_acl` | `NetworkACL` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_signalr_shared_private_link_resource` | `SignalrSharedPrivateLinkResource` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_web_pubsub` | `WebPubsub` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_web_pubsub_hub` | `WebPubsubHub` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_web_pubsub_network_acl` | `WebPubsubNetworkACL` | provider-generated | cloud-generated ID |  | no | high | none |
