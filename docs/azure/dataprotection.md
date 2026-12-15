# dataprotection (Azure)

API groups: `dataprotection.azure.upbound.io` (cluster-scoped), `dataprotection.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_data_protection_backup_instance_blob_storage` | `BackupInstanceBlobStorage` | templated | `name` | `{vault_id}/backupInstances/{name}` | yes | low | none |
| `azurerm_data_protection_backup_instance_data_lake_storage` | `BackupInstanceDataLakeStorage` | templated | `name` | `{data_protection_backup_vault_id}/backupInstances/{name}` | yes | low | none |
| `azurerm_data_protection_backup_instance_disk` | `BackupInstanceDisk` | templated | `name` | `{vault_id}/backupInstances/{name}` | yes | low | none |
| `azurerm_data_protection_backup_instance_kubernetes_cluster` | `BackupInstanceKubernetesCluster` | templated | `name` | `{vault_id}/backupInstances/{name}` | yes | low | none |
| `azurerm_data_protection_backup_instance_postgresql_flexible_server` | `BackupInstancePostgreSQLFlexibleServer` | templated | `name` | `{vault_id}/backupInstances/{name}` | yes | low | none |
| `azurerm_data_protection_backup_policy_blob_storage` | `BackupPolicyBlobStorage` | templated | `name` | `{vault_id}/backupPolicies/{name}` | yes | low | none |
| `azurerm_data_protection_backup_policy_data_lake_storage` | `BackupPolicyDataLakeStorage` | templated | `name` | `{data_protection_backup_vault_id}/backupPolicies/{name}` | yes | low | none |
| `azurerm_data_protection_backup_policy_disk` | `BackupPolicyDisk` | templated | `name` | `{vault_id}/backupPolicies/{name}` | yes | low | none |
| `azurerm_data_protection_backup_policy_kubernetes_cluster` | `BackupPolicyKubernetesCluster` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DataProtection/backupVaults/{vault_name}/backupPolicies/{name}` | yes | low | none |
| `azurerm_data_protection_backup_policy_postgresql_flexible_server` | `BackupPolicyPostgreSQLFlexibleServer` | templated | `name` | `{vault_id}/backupPolicies/{name}` | yes | low | none |
| `azurerm_data_protection_backup_vault` | `BackupVault` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DataProtection/backupVaults/{name}` | yes | low | none |
| `azurerm_data_protection_resource_guard` | `ResourceGuard` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DataProtection/resourceGuards/{name}` | yes | low | none |
