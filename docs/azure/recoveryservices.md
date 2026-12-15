# recoveryservices (Azure)

API groups: `recoveryservices.azure.upbound.io` (cluster-scoped), `recoveryservices.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_backup_container_storage_account` | `BackupContainerStorageAccount` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_backup_policy_file_share` | `BackupPolicyFileShare` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.RecoveryServices/vaults/{recovery_vault_name}/backupPolicies/{name}` | yes | low | none |
| `azurerm_backup_policy_vm` | `BackupPolicyVM` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.RecoveryServices/vaults/{recovery_vault_name}/backupPolicies/{name}` | yes | low | none |
| `azurerm_backup_policy_vm_workload` | `BackupPolicyVMWorkload` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.RecoveryServices/vaults/{recovery_vault_name}/backupPolicies/{name}` | yes | low | none |
| `azurerm_backup_protected_file_share` | `BackupProtectedFileShare` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_backup_protected_vm` | `BackupProtectedVM` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_recovery_services_vault` | `Vault` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.RecoveryServices/vaults/{name}` | yes | low | none |
| `azurerm_site_recovery_fabric` | `SiteRecoveryFabric` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.RecoveryServices/vaults/{recovery_vault_name}/replicationFabrics/{name}` | yes | low | none |
| `azurerm_site_recovery_network_mapping` | `SiteRecoveryNetworkMapping` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_site_recovery_protection_container` | `SiteRecoveryProtectionContainer` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.RecoveryServices/vaults/{recovery_vault_name}/replicationFabrics/{recovery_fabric_name}/replicationProtectionContainers/{name}` | yes | low | none |
| `azurerm_site_recovery_protection_container_mapping` | `SiteRecoveryProtectionContainerMapping` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.RecoveryServices/vaults/{recovery_vault_name}/replicationFabrics/{recovery_fabric_name}/replicationProtectionContainers/{recovery_source_protection_container_name}/replicationProtectionContainerMappings/{name}` | yes | low | none |
| `azurerm_site_recovery_replication_policy` | `SiteRecoveryReplicationPolicy` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.RecoveryServices/vaults/{recovery_vault_name}/replicationPolicies/{name}` | yes | low | none |
