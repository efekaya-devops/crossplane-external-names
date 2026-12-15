# databricks (Azure)

API groups: `databricks.azure.upbound.io` (cluster-scoped), `databricks.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_databricks_access_connector` | `AccessConnector` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Databricks/accessConnectors/{name}` | yes | low | none |
| `azurerm_databricks_workspace` | `Workspace` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Databricks/workspaces/{name}` | yes | low | none |
| `azurerm_databricks_workspace_root_dbfs_customer_managed_key` | `WorkspaceRootDbfsCustomerManagedKey` | templated | - | `{workspace_id}` | no | low | none |
