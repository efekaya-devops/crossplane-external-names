# recoveryservices (Azure)

API groups: `recoveryservices.azure.m.upbound.io` (cluster-scoped), `recoveryservices.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_backup_container_storage_account` | `BackupContainerStorageAccount` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_backup_policy_file_share` | `BackupPolicyFileShare` | templated | `name` | yes | low | none |
| `azurerm_backup_policy_vm` | `BackupPolicyVM` | templated | `name` | yes | low | none |
| `azurerm_backup_policy_vm_workload` | `BackupPolicyVMWorkload` | templated | `name` | yes | low | none |
| `azurerm_backup_protected_file_share` | `BackupProtectedFileShare` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_backup_protected_vm` | `BackupProtectedVM` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_recovery_services_vault` | `Vault` | templated | `name` | yes | low | none |
| `azurerm_site_recovery_fabric` | `SiteRecoveryFabric` | templated | `name` | yes | low | none |
| `azurerm_site_recovery_network_mapping` | `SiteRecoveryNetworkMapping` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_site_recovery_protection_container` | `SiteRecoveryProtectionContainer` | templated | `name` | yes | low | none |
| `azurerm_site_recovery_protection_container_mapping` | `SiteRecoveryProtectionContainerMapping` | templated | `name` | yes | low | none |
| `azurerm_site_recovery_replication_policy` | `SiteRecoveryReplicationPolicy` | templated | `name` | yes | low | none |
