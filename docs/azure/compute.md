# compute (Azure)

API groups: `compute.azure.upbound.io` (cluster-scoped), `compute.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_availability_set` | `AvailabilitySet` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Compute/availabilitySets/{name}` | yes | low | none |
| `azurerm_capacity_reservation` | `CapacityReservation` | templated | `name` | `{capacity_reservation_group_id}/capacityReservations/{name}` | yes | low | none |
| `azurerm_capacity_reservation_group` | `CapacityReservationGroup` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Compute/capacityReservationGroups/{name}` | yes | low | none |
| `azurerm_dedicated_host` | `DedicatedHost` | templated | `name` | `{dedicated_host_group_id}/hosts/{name}` | yes | low | none |
| `azurerm_disk_access` | `DiskAccess` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Compute/diskAccesses/{name}` | yes | low | none |
| `azurerm_disk_encryption_set` | `DiskEncryptionSet` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Compute/diskEncryptionSets/{name}` | yes | low | none |
| `azurerm_gallery_application` | `GalleryApplication` | templated | `name` | `{gallery_id}/applications/{name}` | yes | low | none |
| `azurerm_gallery_application_version` | `GalleryApplicationVersion` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_image` | `Image` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Compute/images/{name}` | yes | low | none |
| `azurerm_linux_virtual_machine` | `LinuxVirtualMachine` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Compute/virtualMachines/{name}` | yes | low | none |
| `azurerm_linux_virtual_machine_scale_set` | `LinuxVirtualMachineScaleSet` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Compute/virtualMachineScaleSets/{name}` | yes | low | none |
| `azurerm_managed_disk` | `ManagedDisk` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Compute/disks/{name}` | yes | low | none |
| `azurerm_managed_disk_sas_token` | `ManagedDiskSASToken` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_orchestrated_virtual_machine_scale_set` | `OrchestratedVirtualMachineScaleSet` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Compute/virtualMachineScaleSets/{name}` | yes | low | none |
| `azurerm_proximity_placement_group` | `ProximityPlacementGroup` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Compute/proximityPlacementGroups/{name}` | yes | low | none |
| `azurerm_shared_image` | `SharedImage` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Compute/galleries/{gallery_name}/images/{name}` | yes | low | none |
| `azurerm_shared_image_gallery` | `SharedImageGallery` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Compute/galleries/{name}` | yes | low | none |
| `azurerm_snapshot` | `Snapshot` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Compute/snapshots/{name}` | yes | low | none |
| `azurerm_ssh_public_key` | `SSHPublicKey` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Compute/sshPublicKeys/{name}` | yes | low | none |
| `azurerm_virtual_machine_data_disk_attachment` | `VirtualMachineDataDiskAttachment` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_virtual_machine_extension` | `VirtualMachineExtension` | templated | `name` | `{virtual_machine_id}/extensions/{name}` | yes | low | none |
| `azurerm_virtual_machine_run_command` | `VirtualMachineRunCommand` | templated | `name` | `{virtual_machine_id}/runCommands/{name}` | yes | low | none |
| `azurerm_virtual_machine_scale_set_standby_pool` | `VirtualMachineScaleSetStandbyPool` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.StandbyPool/standbyVirtualMachinePools/{name}` | yes | low | none |
| `azurerm_windows_virtual_machine` | `WindowsVirtualMachine` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Compute/virtualMachines/{name}` | yes | low | none |
| `azurerm_windows_virtual_machine_scale_set` | `WindowsVirtualMachineScaleSet` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Compute/virtualMachineScaleSets/{name}` | yes | low | none |
