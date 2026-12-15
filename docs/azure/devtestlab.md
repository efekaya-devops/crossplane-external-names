# devtestlab (Azure)

API groups: `devtestlab.azure.upbound.io` (cluster-scoped), `devtestlab.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_dev_test_global_vm_shutdown_schedule` | `GlobalVMShutdownSchedule` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_dev_test_lab` | `Lab` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DevTestLab/labs/{name}` | yes | low | none |
| `azurerm_dev_test_linux_virtual_machine` | `LinuxVirtualMachine` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_dev_test_policy` | `Policy` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_dev_test_schedule` | `Schedule` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DevTestLab/labs/{lab_name}/schedules/{name}` | yes | low | none |
| `azurerm_dev_test_virtual_network` | `VirtualNetwork` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_dev_test_windows_virtual_machine` | `WindowsVirtualMachine` | provider-generated | cloud-generated ID |  | no | high | none |
