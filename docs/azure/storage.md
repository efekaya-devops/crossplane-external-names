# storage (Azure)

API groups: `storage.azure.m.upbound.io` (cluster-scoped), `storage.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_storage_account` | `Account` | templated | `name` | yes | low | none |
| `azurerm_storage_account_local_user` | `AccountLocalUser` | templated | `name` | yes | low | none |
| `azurerm_storage_account_network_rules` | `AccountNetworkRules` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_storage_account_queue_properties` | `AccountQueueProperties` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_storage_account_static_website` | `AccountStaticWebsite` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_storage_blob` | `Blob` | custom (base: name) | - | no | medium | none |
| `azurerm_storage_blob_inventory_policy` | `BlobInventoryPolicy` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_storage_container` | `Container` | templated | `name` | yes | low | none |
| `azurerm_storage_container_immutability_policy` | `ContainerImmutabilityPolicy` | templated | - | no | low | none |
| `azurerm_storage_data_lake_gen2_filesystem` | `DataLakeGen2FileSystem` | custom (base: name) | - | no | medium | none |
| `azurerm_storage_data_lake_gen2_path` | `DataLakeGen2Path` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_storage_encryption_scope` | `EncryptionScope` | templated | `name` | yes | low | none |
| `azurerm_storage_management_policy` | `ManagementPolicy` | templated | - | no | low | none |
| `azurerm_storage_object_replication` | `ObjectReplication` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_storage_queue` | `Queue` | templated | `name` | yes | low | none |
| `azurerm_storage_share` | `Share` | templated | `name` | yes | low | none |
| `azurerm_storage_share_directory` | `ShareDirectory` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_storage_table` | `Table` | custom (base: provider-generated) | - | no | medium | none |
| `azurerm_storage_table_entity` | `TableEntity` | provider-generated | cloud-generated ID | no | high | none |
