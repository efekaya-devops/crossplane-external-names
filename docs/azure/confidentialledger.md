# confidentialledger (Azure)

API groups: `confidentialledger.azure.upbound.io` (cluster-scoped), `confidentialledger.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_confidential_ledger` | `Ledger` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ConfidentialLedger/ledgers/{name}` | yes | low | none |
