# storage (Azure)

API groups: `storage.azure.upbound.io` (cluster-scoped), `storage.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_storage_account` | `Account` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Storage/storageAccounts/{name}` | yes | low | none |
| `azurerm_storage_account_local_user` | `AccountLocalUser` | templated | `name` | `{storage_account_id}/localUsers/{name}` | yes | low | none |
| `azurerm_storage_account_network_rules` | `AccountNetworkRules` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_storage_account_queue_properties` | `AccountQueueProperties` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_storage_account_static_website` | `AccountStaticWebsite` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_storage_blob` | `Blob` | custom (base: name) | - |  | no | medium | none |
| `azurerm_storage_blob_inventory_policy` | `BlobInventoryPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_storage_container` | `Container` | templated | `name` | `{storage_account_id}/blobServices/default/containers/{name}` | yes | low | none |
| `azurerm_storage_container_immutability_policy` | `ContainerImmutabilityPolicy` | templated | - | `{storage_container_resource_manager_id}/immutabilityPolicies/default` | no | low | none |
| `azurerm_storage_data_lake_gen2_filesystem` | `DataLakeGen2FileSystem` | custom (base: name) | - |  | no | medium | none |
| `azurerm_storage_data_lake_gen2_path` | `DataLakeGen2Path` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_storage_encryption_scope` | `EncryptionScope` | templated | `name` | `{storage_account_id}/encryptionScopes/{name}` | yes | low | none |
| `azurerm_storage_management_policy` | `ManagementPolicy` | templated | - | `{storage_account_id}/managementPolicies/default` | no | low | none |
| `azurerm_storage_object_replication` | `ObjectReplication` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_storage_queue` | `Queue` | templated | `name` | `{storage_account_id}/queueServices/default/queues/{name}` | yes | low | none |
| `azurerm_storage_share` | `Share` | templated | `name` | `{storage_account_id}/fileServices/default/shares/{name}` | yes | low | none |
| `azurerm_storage_share_directory` | `ShareDirectory` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_storage_table` | `Table` | custom (base: provider-generated) | - |  | no | medium | none |
| `azurerm_storage_table_entity` | `TableEntity` | provider-generated | cloud-generated ID |  | no | high | none |
