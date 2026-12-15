# maintenance (Azure)

API groups: `maintenance.azure.upbound.io` (cluster-scoped), `maintenance.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_maintenance_assignment_dedicated_host` | `MaintenanceAssignmentDedicatedHost` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_maintenance_assignment_virtual_machine` | `MaintenanceAssignmentVirtualMachine` | templated | - | `{virtual_machine_id}/providers/Microsoft.Maintenance/configurationAssignments/default` | no | low | none |
| `azurerm_maintenance_configuration` | `MaintenanceConfiguration` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Maintenance/maintenanceConfigurations/{name}` | yes | low | none |
