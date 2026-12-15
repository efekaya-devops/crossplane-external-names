# elastic (Azure)

API groups: `elastic.azure.upbound.io` (cluster-scoped), `elastic.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_elastic_cloud_elasticsearch` | `CloudElasticsearch` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Elastic/monitors/{name}` | yes | low | none |
