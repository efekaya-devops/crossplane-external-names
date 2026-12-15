# compute (Azure)

API groups: `compute.azure.m.upbound.io` (cluster-scoped), `compute.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_availability_set` | `AvailabilitySet` | templated | `name` | yes | low | none |
| `azurerm_capacity_reservation` | `CapacityReservation` | templated | `name` | yes | low | none |
| `azurerm_capacity_reservation_group` | `CapacityReservationGroup` | templated | `name` | yes | low | none |
| `azurerm_dedicated_host` | `DedicatedHost` | templated | `name` | yes | low | none |
| `azurerm_disk_access` | `DiskAccess` | templated | `name` | yes | low | none |
| `azurerm_disk_encryption_set` | `DiskEncryptionSet` | templated | `name` | yes | low | none |
| `azurerm_gallery_application` | `GalleryApplication` | templated | `name` | yes | low | none |
| `azurerm_gallery_application_version` | `GalleryApplicationVersion` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_image` | `Image` | templated | `name` | yes | low | none |
| `azurerm_linux_virtual_machine` | `LinuxVirtualMachine` | templated | `name` | yes | low | none |
| `azurerm_linux_virtual_machine_scale_set` | `LinuxVirtualMachineScaleSet` | templated | `name` | yes | low | none |
| `azurerm_managed_disk` | `ManagedDisk` | templated | `name` | yes | low | none |
| `azurerm_managed_disk_sas_token` | `ManagedDiskSASToken` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_orchestrated_virtual_machine_scale_set` | `OrchestratedVirtualMachineScaleSet` | templated | `name` | yes | low | none |
| `azurerm_proximity_placement_group` | `ProximityPlacementGroup` | templated | `name` | yes | low | none |
| `azurerm_shared_image` | `SharedImage` | templated | `name` | yes | low | none |
| `azurerm_shared_image_gallery` | `SharedImageGallery` | templated | `name` | yes | low | none |
| `azurerm_snapshot` | `Snapshot` | templated | `name` | yes | low | none |
| `azurerm_ssh_public_key` | `SSHPublicKey` | templated | `name` | yes | low | none |
| `azurerm_virtual_machine_data_disk_attachment` | `VirtualMachineDataDiskAttachment` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_virtual_machine_extension` | `VirtualMachineExtension` | templated | `name` | yes | low | none |
| `azurerm_virtual_machine_run_command` | `VirtualMachineRunCommand` | templated | `name` | yes | low | none |
| `azurerm_virtual_machine_scale_set_standby_pool` | `VirtualMachineScaleSetStandbyPool` | templated | `name` | yes | low | none |
| `azurerm_windows_virtual_machine` | `WindowsVirtualMachine` | templated | `name` | yes | low | none |
| `azurerm_windows_virtual_machine_scale_set` | `WindowsVirtualMachineScaleSet` | templated | `name` | yes | low | none |
