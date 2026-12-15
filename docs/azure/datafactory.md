# datafactory (Azure)

API groups: `datafactory.azure.upbound.io` (cluster-scoped), `datafactory.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_data_factory` | `Factory` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.DataFactory/factories/{name}` | yes | low | none |
| `azurerm_data_factory_custom_dataset` | `CustomDataSet` | templated | `name` | `{data_factory_id}/datasets/{name}` | yes | low | none |
| `azurerm_data_factory_data_flow` | `DataFlow` | templated | `name` | `{data_factory_id}/dataflows/{name}` | yes | low | none |
| `azurerm_data_factory_dataset_azure_blob` | `DataSetAzureBlob` | templated | `name` | `{data_factory_id}/datasets/{name}` | yes | low | none |
| `azurerm_data_factory_dataset_binary` | `DataSetBinary` | templated | `name` | `{data_factory_id}/datasets/{name}` | yes | low | none |
| `azurerm_data_factory_dataset_cosmosdb_sqlapi` | `DataSetCosmosDBSQLAPI` | templated | `name` | `{data_factory_id}/datasets/{name}` | yes | low | none |
| `azurerm_data_factory_dataset_delimited_text` | `DataSetDelimitedText` | templated | `name` | `{data_factory_id}/datasets/{name}` | yes | low | none |
| `azurerm_data_factory_dataset_http` | `DataSetHTTP` | templated | `name` | `{data_factory_id}/datasets/{name}` | yes | low | none |
| `azurerm_data_factory_dataset_json` | `DataSetJSON` | templated | `name` | `{data_factory_id}/datasets/{name}` | yes | low | none |
| `azurerm_data_factory_dataset_mysql` | `DataSetMySQL` | templated | `name` | `{data_factory_id}/datasets/{name}` | yes | low | none |
| `azurerm_data_factory_dataset_parquet` | `DataSetParquet` | templated | `name` | `{data_factory_id}/datasets/{name}` | yes | low | none |
| `azurerm_data_factory_dataset_postgresql` | `DataSetPostgreSQL` | templated | `name` | `{data_factory_id}/datasets/{name}` | yes | low | none |
| `azurerm_data_factory_dataset_snowflake` | `DataSetSnowflake` | templated | `name` | `{data_factory_id}/datasets/{name}` | yes | low | none |
| `azurerm_data_factory_dataset_sql_server_table` | `DataSetSQLServerTable` | templated | `name` | `{data_factory_id}/datasets/{name}` | yes | low | none |
| `azurerm_data_factory_integration_runtime_azure` | `IntegrationRuntimeAzure` | templated | `name` | `{data_factory_id}/integrationRuntimes/{name}` | yes | low | none |
| `azurerm_data_factory_integration_runtime_azure_ssis` | `IntegrationRuntimeAzureSSIS` | templated | `name` | `{data_factory_id}/integrationRuntimes/{name}` | yes | low | none |
| `azurerm_data_factory_integration_runtime_self_hosted` | `IntegrationRuntimeSelfHosted` | templated | `name` | `{data_factory_id}/integrationRuntimes/{name}` | yes | low | none |
| `azurerm_data_factory_linked_custom_service` | `LinkedCustomService` | templated | `name` | `{data_factory_id}/linkedservices/{name}` | yes | low | none |
| `azurerm_data_factory_linked_service_azure_blob_storage` | `LinkedServiceAzureBlobStorage` | templated | `name` | `{data_factory_id}/linkedservices/{name}` | yes | low | none |
| `azurerm_data_factory_linked_service_azure_databricks` | `LinkedServiceAzureDatabricks` | templated | `name` | `{data_factory_id}/linkedservices/{name}` | yes | low | none |
| `azurerm_data_factory_linked_service_azure_file_storage` | `LinkedServiceAzureFileStorage` | templated | `name` | `{data_factory_id}/linkedservices/{name}` | yes | low | none |
| `azurerm_data_factory_linked_service_azure_function` | `LinkedServiceAzureFunction` | templated | `name` | `{data_factory_id}/linkedservices/{name}` | yes | low | none |
| `azurerm_data_factory_linked_service_azure_search` | `LinkedServiceAzureSearch` | templated | `name` | `{data_factory_id}/linkedservices/{name}` | yes | low | none |
| `azurerm_data_factory_linked_service_azure_sql_database` | `LinkedServiceAzureSQLDatabase` | templated | `name` | `{data_factory_id}/linkedservices/{name}` | yes | low | none |
| `azurerm_data_factory_linked_service_azure_table_storage` | `LinkedServiceAzureTableStorage` | templated | `name` | `{data_factory_id}/linkedservices/{name}` | yes | low | none |
| `azurerm_data_factory_linked_service_cosmosdb` | `LinkedServiceCosmosDB` | templated | `name` | `{data_factory_id}/linkedservices/{name}` | yes | low | none |
| `azurerm_data_factory_linked_service_cosmosdb_mongoapi` | `LinkedServiceCosmosDBMongoapi` | templated | `name` | `{data_factory_id}/linkedservices/{name}` | yes | low | none |
| `azurerm_data_factory_linked_service_data_lake_storage_gen2` | `LinkedServiceDataLakeStorageGen2` | templated | `name` | `{data_factory_id}/linkedservices/{name}` | yes | low | none |
| `azurerm_data_factory_linked_service_key_vault` | `LinkedServiceKeyVault` | templated | `name` | `{data_factory_id}/linkedservices/{name}` | yes | low | none |
| `azurerm_data_factory_linked_service_kusto` | `LinkedServiceKusto` | templated | `name` | `{data_factory_id}/linkedservices/{name}` | yes | low | none |
| `azurerm_data_factory_linked_service_mysql` | `LinkedServiceMySQL` | templated | `name` | `{data_factory_id}/linkedservices/{name}` | yes | low | none |
| `azurerm_data_factory_linked_service_odata` | `LinkedServiceOData` | templated | `name` | `{data_factory_id}/linkedservices/{name}` | yes | low | none |
| `azurerm_data_factory_linked_service_odbc` | `LinkedServiceOdbc` | templated | `name` | `{data_factory_id}/linkedservices/{name}` | yes | low | none |
| `azurerm_data_factory_linked_service_postgresql` | `LinkedServicePostgreSQL` | templated | `name` | `{data_factory_id}/linkedservices/{name}` | yes | low | none |
| `azurerm_data_factory_linked_service_sftp` | `LinkedServiceSFTP` | templated | `name` | `{data_factory_id}/linkedservices/{name}` | yes | low | none |
| `azurerm_data_factory_linked_service_snowflake` | `LinkedServiceSnowflake` | templated | `name` | `{data_factory_id}/linkedservices/{name}` | yes | low | none |
| `azurerm_data_factory_linked_service_sql_server` | `LinkedServiceSQLServer` | templated | `name` | `{data_factory_id}/linkedservices/{name}` | yes | low | none |
| `azurerm_data_factory_linked_service_synapse` | `LinkedServiceSynapse` | templated | `name` | `{data_factory_id}/linkedservices/{name}` | yes | low | none |
| `azurerm_data_factory_linked_service_web` | `LinkedServiceWeb` | templated | `name` | `{data_factory_id}/linkedservices/{name}` | yes | low | none |
| `azurerm_data_factory_managed_private_endpoint` | `ManagedPrivateEndpoint` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_data_factory_pipeline` | `Pipeline` | templated | `name` | `{data_factory_id}/pipelines/{name}` | yes | low | none |
| `azurerm_data_factory_trigger_blob_event` | `TriggerBlobEvent` | templated | `name` | `{data_factory_id}/triggers/{name}` | yes | low | none |
| `azurerm_data_factory_trigger_custom_event` | `TriggerCustomEvent` | templated | `name` | `{data_factory_id}/triggers/{name}` | yes | low | none |
| `azurerm_data_factory_trigger_schedule` | `TriggerSchedule` | templated | `name` | `{data_factory_id}/triggers/{name}` | yes | low | none |
