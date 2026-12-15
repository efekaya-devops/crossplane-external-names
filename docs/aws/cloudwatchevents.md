# cloudwatchevents (AWS)

API groups: `cloudwatchevents.aws.upbound.io` (cluster-scoped), `cloudwatchevents.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_cloudwatch_event_api_destination` | `APIDestination` | name | `name` |  | yes | low | none |
| `aws_cloudwatch_event_archive` | `Archive` | name | `name` |  | yes | low | none |
| `aws_cloudwatch_event_bus` | `Bus` | name | `name` |  | yes | low | none |
| `aws_cloudwatch_event_bus_policy` | `BusPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_cloudwatch_event_connection` | `Connection` | name | `name` |  | yes | low | none |
| `aws_cloudwatch_event_permission` | `Permission` | custom (base: provider-generated) | - | `{event_bus_name}/{statement_id}` | no | medium | none |
| `aws_cloudwatch_event_rule` | `Rule` | custom (base: parameter) | `name` | `{event_bus_name}/{name}` | yes | medium | none |
| `aws_cloudwatch_event_target` | `Target` | custom (base: provider-generated) | - | `{event_bus_name}/{rule}/{target_id}` | no | medium | none |
