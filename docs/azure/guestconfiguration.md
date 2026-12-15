# guestconfiguration (Azure)

API groups: `guestconfiguration.azure.upbound.io` (cluster-scoped), `guestconfiguration.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_policy_virtual_machine_configuration_assignment` | `PolicyVirtualMachineConfigurationAssignment` | templated | `name` | `{virtual_machine_id}/providers/Microsoft.GuestConfiguration/guestConfigurationAssignments/{name}` | yes | low | none |
