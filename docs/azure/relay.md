# relay (Azure)

API groups: `relay.azure.m.upbound.io` (cluster-scoped), `relay.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_relay_hybrid_connection` | `HybridConnection` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_relay_hybrid_connection_authorization_rule` | `HybridConnectionAuthorizationRule` | templated | `name` | yes | low | none |
| `azurerm_relay_namespace` | `EventRelayNamespace` | templated | `name` | yes | low | none |
| `azurerm_relay_namespace_authorization_rule` | `NamespaceAuthorizationRule` | templated | `name` | yes | low | none |
