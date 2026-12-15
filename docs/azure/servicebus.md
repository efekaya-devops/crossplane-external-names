# servicebus (Azure)

API groups: `servicebus.azure.m.upbound.io` (cluster-scoped), `servicebus.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_servicebus_namespace` | `ServiceBusNamespace` | templated | `name` | yes | low | none |
| `azurerm_servicebus_namespace_authorization_rule` | `NamespaceAuthorizationRule` | templated | `name` | yes | low | none |
| `azurerm_servicebus_namespace_disaster_recovery_config` | `NamespaceDisasterRecoveryConfig` | templated | `name` | yes | low | none |
| `azurerm_servicebus_queue` | `Queue` | templated | `name` | yes | low | none |
| `azurerm_servicebus_queue_authorization_rule` | `QueueAuthorizationRule` | templated | `name` | yes | low | none |
| `azurerm_servicebus_subscription` | `Subscription` | templated | `name` | yes | low | none |
| `azurerm_servicebus_subscription_rule` | `SubscriptionRule` | templated | `name` | yes | low | none |
| `azurerm_servicebus_topic` | `Topic` | templated | `name` | yes | low | none |
| `azurerm_servicebus_topic_authorization_rule` | `TopicAuthorizationRule` | templated | `name` | yes | low | none |
