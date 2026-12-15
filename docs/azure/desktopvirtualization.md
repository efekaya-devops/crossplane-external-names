# desktopvirtualization (Azure)

API groups: `desktopvirtualization.azure.m.upbound.io` (cluster-scoped), `desktopvirtualization.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_virtual_desktop_application_group` | `VirtualDesktopApplicationGroup` | templated | `name` | yes | low | none |
| `azurerm_virtual_desktop_host_pool` | `VirtualDesktopHostPool` | templated | `name` | yes | low | none |
| `azurerm_virtual_desktop_host_pool_registration_info` | `VirtualDesktopHostPoolRegistrationInfo` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_virtual_desktop_workspace` | `VirtualDesktopWorkspace` | templated | `name` | yes | low | none |
| `azurerm_virtual_desktop_workspace_application_group_association` | `VirtualDesktopWorkspaceApplicationGroupAssociation` | provider-generated | cloud-generated ID | no | high | none |
