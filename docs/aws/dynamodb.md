# dynamodb (AWS)

API groups: `dynamodb.aws.upbound.io` (cluster-scoped), `dynamodb.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_dynamodb_contributor_insights` | `ContributorInsights` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_dynamodb_global_table` | `GlobalTable` | name | `name` |  | yes | low | none |
| `aws_dynamodb_kinesis_streaming_destination` | `KinesisStreamingDestination` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_dynamodb_resource_policy` | `ResourcePolicy` | templated | - | `{resource_arn}` | no | low | none |
| `aws_dynamodb_table` | `Table` | name | `name` |  | yes | low | none |
| `aws_dynamodb_table_item` | `TableItem` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_dynamodb_table_replica` | `TableReplica` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_dynamodb_tag` | `Tag` | templated | - | `{resource_arn},{key}` | no | low | none |
