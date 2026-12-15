# loadtestservice (Azure)

API groups: `loadtestservice.azure.upbound.io` (cluster-scoped), `loadtestservice.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_load_test` | `LoadTest` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.LoadTestService/loadTests/{name}` | yes | low | none |
