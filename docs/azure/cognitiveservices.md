# cognitiveservices (Azure)

API groups: `cognitiveservices.azure.upbound.io` (cluster-scoped), `cognitiveservices.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_cognitive_account` | `Account` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.CognitiveServices/accounts/{name}` | yes | low | none |
| `azurerm_cognitive_account_connection_account_key` | `AccountConnectionAccountKey` | templated | `name` | `{cognitive_account_id}/connections/{name}` | yes | low | none |
| `azurerm_cognitive_account_connection_account_managed_identity` | `AccountConnectionAccountManagedIdentity` | templated | `name` | `{cognitive_account_id}/connections/{name}` | yes | low | none |
| `azurerm_cognitive_account_connection_api_key` | `AccountConnectionAPIKey` | templated | `name` | `{cognitive_account_id}/connections/{name}` | yes | low | none |
| `azurerm_cognitive_account_connection_custom_keys` | `AccountConnectionCustomKeys` | templated | `name` | `{cognitive_account_id}/connections/{name}` | yes | low | none |
| `azurerm_cognitive_account_connection_entra_id` | `AccountConnectionEntraID` | templated | `name` | `{cognitive_account_id}/connections/{name}` | yes | low | none |
| `azurerm_cognitive_account_customer_managed_key` | `AccountCustomerManagedKey` | templated | - | `{cognitive_account_id}` | no | low | none |
| `azurerm_cognitive_account_project` | `AccountProject` | templated | `name` | `{cognitive_account_id}/projects/{name}` | yes | low | none |
| `azurerm_cognitive_account_rai_blocklist` | `AccountRaiBlocklist` | templated | `name` | `{cognitive_account_id}/raiBlocklists/{name}` | yes | low | none |
| `azurerm_cognitive_account_rai_policy` | `AccountRaiPolicy` | templated | `name` | `{cognitive_account_id}/raiPolicies/{name}` | yes | low | none |
| `azurerm_cognitive_deployment` | `Deployment` | templated | `name` | `{cognitive_account_id}/deployments/{name}` | yes | low | none |
