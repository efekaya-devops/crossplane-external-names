# eventhub (Azure)

API groups: `eventhub.azure.upbound.io` (cluster-scoped), `eventhub.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_eventhub` | `EventHub` | templated | `name` | `{namespace_id}/eventhubs/{name}` | yes | low | none |
| `azurerm_eventhub_authorization_rule` | `AuthorizationRule` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.EventHub/namespaces/{namespace_name}/eventhubs/{eventhub_name}/authorizationRules/{name}` | yes | low | none |
| `azurerm_eventhub_cluster` | `Cluster` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.EventHub/clusters/{name}` | yes | low | none |
| `azurerm_eventhub_consumer_group` | `ConsumerGroup` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.EventHub/namespaces/{namespace_name}/eventhubs/{eventhub_name}/consumerGroups/{name}` | yes | low | none |
| `azurerm_eventhub_namespace` | `EventHubNamespace` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.EventHub/namespaces/{name}` | yes | low | none |
| `azurerm_eventhub_namespace_authorization_rule` | `NamespaceAuthorizationRule` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.EventHub/namespaces/{namespace_name}/authorizationRules/{name}` | yes | low | none |
| `azurerm_eventhub_namespace_disaster_recovery_config` | `NamespaceDisasterRecoveryConfig` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.EventHub/namespaces/{namespace_name}/disasterRecoveryConfigs/{name}` | yes | low | none |
| `azurerm_eventhub_namespace_schema_group` | `NamespaceSchemaGroup` | templated | `name` | `{namespace_id}/schemaGroups/{name}` | yes | low | none |
