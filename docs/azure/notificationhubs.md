# notificationhubs (Azure)

API groups: `notificationhubs.azure.upbound.io` (cluster-scoped), `notificationhubs.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_notification_hub` | `NotificationHub` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.NotificationHubs/namespaces/{namespace_name}/notificationHubs/{name}` | yes | low | none |
| `azurerm_notification_hub_authorization_rule` | `AuthorizationRule` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.NotificationHubs/namespaces/{namespace_name}/notificationHubs/{notification_hub_name}/authorizationRules/{name}` | yes | low | none |
| `azurerm_notification_hub_namespace` | `NotificationHubNamespace` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.NotificationHubs/namespaces/{name}` | yes | low | none |
