# cloudwatchlogs (AWS)

API groups: `cloudwatchlogs.aws.upbound.io` (cluster-scoped), `cloudwatchlogs.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_cloudwatch_log_account_policy` | `AccountPolicy` | parameter | `policy_name` |  | yes | low | none |
| `aws_cloudwatch_log_delivery` | `Delivery` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_cloudwatch_log_delivery_destination` | `DeliveryDestination` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_cloudwatch_log_delivery_destination_policy` | `DeliveryDestinationPolicy` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_cloudwatch_log_delivery_source` | `DeliverySource` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_cloudwatch_log_destination` | `Destination` | name | `name` |  | yes | low | none |
| `aws_cloudwatch_log_destination_policy` | `DestinationPolicy` | parameter | `destination_name` |  | yes | low | none |
| `aws_cloudwatch_log_group` | `Group` | name | `name` |  | yes | low | none |
| `aws_cloudwatch_log_metric_filter` | `MetricFilter` | name | `name` |  | yes | low | none |
| `aws_cloudwatch_log_resource_policy` | `ResourcePolicy` | parameter | `policy_name` |  | yes | low | none |
| `aws_cloudwatch_log_stream` | `Stream` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cloudwatch_log_subscription_filter` | `SubscriptionFilter` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cloudwatch_query_definition` | `Definition` | provider-generated | cloud-generated ID |  | no | high | none |
