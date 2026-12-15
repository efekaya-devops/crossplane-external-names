# eventgrid (Azure)

API groups: `eventgrid.azure.upbound.io` (cluster-scoped), `eventgrid.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_eventgrid_domain` | `Domain` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.EventGrid/domains/{name}` | yes | low | none |
| `azurerm_eventgrid_domain_topic` | `DomainTopic` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.EventGrid/domains/{domain_name}/topics/{name}` | yes | low | none |
| `azurerm_eventgrid_event_subscription` | `EventSubscription` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_eventgrid_namespace` | `EventGridNamespace` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.EventGrid/namespaces/{name}` | yes | low | none |
| `azurerm_eventgrid_partner_configuration` | `PartnerConfiguration` | templated | - | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}` | no | low | none |
| `azurerm_eventgrid_system_topic` | `SystemTopic` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.EventGrid/systemTopics/{name}` | yes | low | none |
| `azurerm_eventgrid_system_topic_event_subscription` | `SystemTopicEventSubscription` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.EventGrid/systemTopics/{system_topic}/eventSubscriptions/{name}` | yes | low | none |
| `azurerm_eventgrid_topic` | `Topic` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.EventGrid/topics/{name}` | yes | low | none |
