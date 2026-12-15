# appsync (AWS)

API groups: `appsync.aws.m.upbound.io` (cluster-scoped), `appsync.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_appsync_api_cache` | `APICache` | provider-generated | cloud-generated ID | no | high | none |
| `aws_appsync_api_key` | `APIKey` | custom (base: templated) | - | no | medium | none |
| `aws_appsync_datasource` | `Datasource` | templated | `name` | yes | low | none |
| `aws_appsync_function` | `Function` | provider-generated | cloud-generated ID | no | high | none |
| `aws_appsync_graphql_api` | `GraphQLAPI` | provider-generated | cloud-generated ID | no | high | none |
| `aws_appsync_resolver` | `Resolver` | templated | - | no | low | none |
