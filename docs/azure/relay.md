# relay (Azure)

API groups: `relay.azure.upbound.io` (cluster-scoped), `relay.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_relay_hybrid_connection` | `HybridConnection` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_relay_hybrid_connection_authorization_rule` | `HybridConnectionAuthorizationRule` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Relay/namespaces/{namespace_name}/hybridConnections/{hybrid_connection_name}/authorizationRules/{name}` | yes | low | none |
| `azurerm_relay_namespace` | `EventRelayNamespace` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Relay/namespaces/{name}` | yes | low | none |
| `azurerm_relay_namespace_authorization_rule` | `NamespaceAuthorizationRule` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Relay/namespaces/{namespace_name}/authorizationRules/{name}` | yes | low | none |
