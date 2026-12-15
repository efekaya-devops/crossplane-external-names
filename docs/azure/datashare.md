# datashare (Azure)

API groups: `datashare.azure.m.upbound.io` (cluster-scoped), `datashare.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_data_share` | `DataShare` | templated | `name` | yes | low | none |
| `azurerm_data_share_account` | `Account` | templated | `name` | yes | low | none |
| `azurerm_data_share_dataset_blob_storage` | `DataSetBlobStorage` | templated | `name` | yes | low | none |
| `azurerm_data_share_dataset_data_lake_gen2` | `DataSetDataLakeGen2` | templated | `name` | yes | low | none |
| `azurerm_data_share_dataset_kusto_cluster` | `DataSetKustoCluster` | templated | `name` | yes | low | none |
| `azurerm_data_share_dataset_kusto_database` | `DataSetKustoDatabase` | templated | `name` | yes | low | none |
