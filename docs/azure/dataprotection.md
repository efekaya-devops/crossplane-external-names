# dataprotection (Azure)

API groups: `dataprotection.azure.m.upbound.io` (cluster-scoped), `dataprotection.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_data_protection_backup_instance_blob_storage` | `BackupInstanceBlobStorage` | templated | `name` | yes | low | none |
| `azurerm_data_protection_backup_instance_data_lake_storage` | `BackupInstanceDataLakeStorage` | templated | `name` | yes | low | none |
| `azurerm_data_protection_backup_instance_disk` | `BackupInstanceDisk` | templated | `name` | yes | low | none |
| `azurerm_data_protection_backup_instance_kubernetes_cluster` | `BackupInstanceKubernetesCluster` | templated | `name` | yes | low | none |
| `azurerm_data_protection_backup_instance_postgresql_flexible_server` | `BackupInstancePostgreSQLFlexibleServer` | templated | `name` | yes | low | none |
| `azurerm_data_protection_backup_policy_blob_storage` | `BackupPolicyBlobStorage` | templated | `name` | yes | low | none |
| `azurerm_data_protection_backup_policy_data_lake_storage` | `BackupPolicyDataLakeStorage` | templated | `name` | yes | low | none |
| `azurerm_data_protection_backup_policy_disk` | `BackupPolicyDisk` | templated | `name` | yes | low | none |
| `azurerm_data_protection_backup_policy_kubernetes_cluster` | `BackupPolicyKubernetesCluster` | templated | `name` | yes | low | none |
| `azurerm_data_protection_backup_policy_postgresql_flexible_server` | `BackupPolicyPostgreSQLFlexibleServer` | templated | `name` | yes | low | none |
| `azurerm_data_protection_backup_vault` | `BackupVault` | templated | `name` | yes | low | none |
| `azurerm_data_protection_resource_guard` | `ResourceGuard` | templated | `name` | yes | low | none |
