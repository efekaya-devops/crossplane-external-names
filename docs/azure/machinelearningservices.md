# machinelearningservices (Azure)

API groups: `machinelearningservices.azure.upbound.io` (cluster-scoped), `machinelearningservices.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_ai_foundry` | `AIFoundry` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.MachineLearningServices/workspaces/{name}` | yes | low | none |
| `azurerm_ai_foundry_project` | `AIFoundryProject` | custom (base: name) | - |  | no | medium | none |
| `azurerm_machine_learning_compute_cluster` | `ComputeCluster` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_machine_learning_compute_instance` | `ComputeInstance` | templated | `name` | `{machine_learning_workspace_id}/computes/{name}` | yes | low | none |
| `azurerm_machine_learning_datastore_blobstorage` | `DatastoreBlobstorage` | templated | `name` | `{workspace_id}/dataStores/{name}` | yes | low | none |
| `azurerm_machine_learning_datastore_datalake_gen2` | `DatastoreDatalakeGen2` | templated | `name` | `{workspace_id}/dataStores/{name}` | yes | low | none |
| `azurerm_machine_learning_datastore_fileshare` | `DatastoreFileshare` | templated | `name` | `{workspace_id}/dataStores/{name}` | yes | low | none |
| `azurerm_machine_learning_inference_cluster` | `InferenceCluster` | templated | `name` | `{machine_learning_workspace_id}/computes/{name}` | yes | low | none |
| `azurerm_machine_learning_synapse_spark` | `SynapseSpark` | templated | `name` | `{machine_learning_workspace_id}/computes/{name}` | yes | low | none |
| `azurerm_machine_learning_workspace` | `Workspace` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.MachineLearningServices/workspaces/{name}` | yes | low | none |
| `azurerm_machine_learning_workspace_network_outbound_rule_fqdn` | `WorkspaceOutboundRuleFqdn` | templated | `name` | `{workspace_id}/outboundRules/{name}` | yes | low | none |
| `azurerm_machine_learning_workspace_network_outbound_rule_private_endpoint` | `WorkspaceOutboundRulePrivateEndpoint` | templated | `name` | `{workspace_id}/outboundRules/{name}` | yes | low | none |
| `azurerm_machine_learning_workspace_network_outbound_rule_service_tag` | `WorkspaceOutboundRuleServiceTag` | templated | `name` | `{workspace_id}/outboundRules/{name}` | yes | low | none |
