# guestconfiguration (Azure)

API groups: `guestconfiguration.azure.m.upbound.io` (cluster-scoped), `guestconfiguration.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_policy_virtual_machine_configuration_assignment` | `PolicyVirtualMachineConfigurationAssignment` | templated | `name` | yes | low | none |
