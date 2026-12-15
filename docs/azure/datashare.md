# datashare (Azure)

API groups: `datashare.azure.upbound.io` (cluster-scoped), `datashare.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_data_share` | `DataShare` | templated | `name` | `{account_id}/shares/{name}` | yes | low | none |
| `azurerm_data_share_account` | `Account` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DataShare/accounts/{name}` | yes | low | none |
| `azurerm_data_share_dataset_blob_storage` | `DataSetBlobStorage` | templated | `name` | `{data_share_id}/dataSets/{name}` | yes | low | none |
| `azurerm_data_share_dataset_data_lake_gen2` | `DataSetDataLakeGen2` | templated | `name` | `{share_id}/dataSets/{name}` | yes | low | none |
| `azurerm_data_share_dataset_kusto_cluster` | `DataSetKustoCluster` | templated | `name` | `{share_id}/dataSets/{name}` | yes | low | none |
| `azurerm_data_share_dataset_kusto_database` | `DataSetKustoDatabase` | templated | `name` | `{share_id}/dataSets/{name}` | yes | low | none |
