# eventgrid (Azure)

API groups: `eventgrid.azure.m.upbound.io` (cluster-scoped), `eventgrid.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_eventgrid_domain` | `Domain` | templated | `name` | yes | low | none |
| `azurerm_eventgrid_domain_topic` | `DomainTopic` | templated | `name` | yes | low | none |
| `azurerm_eventgrid_event_subscription` | `EventSubscription` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_eventgrid_namespace` | `EventGridNamespace` | templated | `name` | yes | low | none |
| `azurerm_eventgrid_partner_configuration` | `PartnerConfiguration` | templated | - | no | low | none |
| `azurerm_eventgrid_system_topic` | `SystemTopic` | templated | `name` | yes | low | none |
| `azurerm_eventgrid_system_topic_event_subscription` | `SystemTopicEventSubscription` | templated | `name` | yes | low | none |
| `azurerm_eventgrid_topic` | `Topic` | templated | `name` | yes | low | none |
