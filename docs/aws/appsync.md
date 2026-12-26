# appsync (AWS)

API groups: `appsync.aws.upbound.io` (cluster-scoped), `appsync.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_appsync_api_cache` | `APICache` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_appsync_api_key` | `APIKey` | custom (base: templated) | - | `{api_id}:{name}` | no | medium | none |
| `aws_appsync_datasource` | `Datasource` | templated | `name` | `{api_id}-{name}` | yes | low | none |
| `aws_appsync_function` | `Function` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_appsync_graphql_api` | `GraphQLAPI` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_appsync_resolver` | `Resolver` | templated | - | `{api_id}-{type}-{field}` | no | low | none |
