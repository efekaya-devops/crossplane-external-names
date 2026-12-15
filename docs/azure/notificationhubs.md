# notificationhubs (Azure)

API groups: `notificationhubs.azure.m.upbound.io` (cluster-scoped), `notificationhubs.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_notification_hub` | `NotificationHub` | templated | `name` | yes | low | none |
| `azurerm_notification_hub_authorization_rule` | `AuthorizationRule` | templated | `name` | yes | low | none |
| `azurerm_notification_hub_namespace` | `NotificationHubNamespace` | templated | `name` | yes | low | none |
