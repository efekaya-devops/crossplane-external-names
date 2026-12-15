# servicebus (Azure)

API groups: `servicebus.azure.upbound.io` (cluster-scoped), `servicebus.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_servicebus_namespace` | `ServiceBusNamespace` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ServiceBus/namespaces/{name}` | yes | low | none |
| `azurerm_servicebus_namespace_authorization_rule` | `NamespaceAuthorizationRule` | templated | `name` | `{namespace_id}/authorizationRules/{name}` | yes | low | none |
| `azurerm_servicebus_namespace_disaster_recovery_config` | `NamespaceDisasterRecoveryConfig` | templated | `name` | `{primary_namespace_id}/disasterRecoveryConfigs/{name}` | yes | low | none |
| `azurerm_servicebus_queue` | `Queue` | templated | `name` | `{namespace_id}/queues/{name}` | yes | low | none |
| `azurerm_servicebus_queue_authorization_rule` | `QueueAuthorizationRule` | templated | `name` | `{queue_id}/authorizationRules/{name}` | yes | low | none |
| `azurerm_servicebus_subscription` | `Subscription` | templated | `name` | `{topic_id}/subscriptions/{name}` | yes | low | none |
| `azurerm_servicebus_subscription_rule` | `SubscriptionRule` | templated | `name` | `{subscription_id}/rules/{name}` | yes | low | none |
| `azurerm_servicebus_topic` | `Topic` | templated | `name` | `{namespace_id}/topics/{name}` | yes | low | none |
| `azurerm_servicebus_topic_authorization_rule` | `TopicAuthorizationRule` | templated | `name` | `{topic_id}/authorizationRules/{name}` | yes | low | none |
