# cognitiveservices (Azure)

API groups: `cognitiveservices.azure.m.upbound.io` (cluster-scoped), `cognitiveservices.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_cognitive_account` | `Account` | templated | `name` | yes | low | none |
| `azurerm_cognitive_account_connection_account_key` | `AccountConnectionAccountKey` | templated | `name` | yes | low | none |
| `azurerm_cognitive_account_connection_account_managed_identity` | `AccountConnectionAccountManagedIdentity` | templated | `name` | yes | low | none |
| `azurerm_cognitive_account_connection_api_key` | `AccountConnectionAPIKey` | templated | `name` | yes | low | none |
| `azurerm_cognitive_account_connection_custom_keys` | `AccountConnectionCustomKeys` | templated | `name` | yes | low | none |
| `azurerm_cognitive_account_connection_entra_id` | `AccountConnectionEntraID` | templated | `name` | yes | low | none |
| `azurerm_cognitive_account_customer_managed_key` | `AccountCustomerManagedKey` | templated | - | no | low | none |
| `azurerm_cognitive_account_project` | `AccountProject` | templated | `name` | yes | low | none |
| `azurerm_cognitive_account_rai_blocklist` | `AccountRaiBlocklist` | templated | `name` | yes | low | none |
| `azurerm_cognitive_account_rai_policy` | `AccountRaiPolicy` | templated | `name` | yes | low | none |
| `azurerm_cognitive_deployment` | `Deployment` | templated | `name` | yes | low | none |
