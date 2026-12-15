# databricks (Azure)

API groups: `databricks.azure.m.upbound.io` (cluster-scoped), `databricks.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_databricks_access_connector` | `AccessConnector` | templated | `name` | yes | low | none |
| `azurerm_databricks_workspace` | `Workspace` | templated | `name` | yes | low | none |
| `azurerm_databricks_workspace_root_dbfs_customer_managed_key` | `WorkspaceRootDbfsCustomerManagedKey` | templated | - | no | low | none |
