# maintenance (Azure)

API groups: `maintenance.azure.m.upbound.io` (cluster-scoped), `maintenance.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_maintenance_assignment_dedicated_host` | `MaintenanceAssignmentDedicatedHost` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_maintenance_assignment_virtual_machine` | `MaintenanceAssignmentVirtualMachine` | templated | - | no | low | none |
| `azurerm_maintenance_configuration` | `MaintenanceConfiguration` | templated | `name` | yes | low | none |
