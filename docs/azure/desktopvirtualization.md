# desktopvirtualization (Azure)

API groups: `desktopvirtualization.azure.upbound.io` (cluster-scoped), `desktopvirtualization.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_virtual_desktop_application_group` | `VirtualDesktopApplicationGroup` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DesktopVirtualization/applicationGroups/{name}` | yes | low | none |
| `azurerm_virtual_desktop_host_pool` | `VirtualDesktopHostPool` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DesktopVirtualization/hostPools/{name}` | yes | low | none |
| `azurerm_virtual_desktop_host_pool_registration_info` | `VirtualDesktopHostPoolRegistrationInfo` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_virtual_desktop_workspace` | `VirtualDesktopWorkspace` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DesktopVirtualization/workspaces/{name}` | yes | low | none |
| `azurerm_virtual_desktop_workspace_application_group_association` | `VirtualDesktopWorkspaceApplicationGroupAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
