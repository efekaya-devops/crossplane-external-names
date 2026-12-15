# eventhub (Azure)

API groups: `eventhub.azure.m.upbound.io` (cluster-scoped), `eventhub.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_eventhub` | `EventHub` | templated | `name` | yes | low | none |
| `azurerm_eventhub_authorization_rule` | `AuthorizationRule` | templated | `name` | yes | low | none |
| `azurerm_eventhub_cluster` | `Cluster` | templated | `name` | yes | low | none |
| `azurerm_eventhub_consumer_group` | `ConsumerGroup` | templated | `name` | yes | low | none |
| `azurerm_eventhub_namespace` | `EventHubNamespace` | templated | `name` | yes | low | none |
| `azurerm_eventhub_namespace_authorization_rule` | `NamespaceAuthorizationRule` | templated | `name` | yes | low | none |
| `azurerm_eventhub_namespace_disaster_recovery_config` | `NamespaceDisasterRecoveryConfig` | templated | `name` | yes | low | none |
| `azurerm_eventhub_namespace_schema_group` | `NamespaceSchemaGroup` | templated | `name` | yes | low | none |
