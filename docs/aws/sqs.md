# sqs (AWS)

API groups: `sqs.aws.upbound.io` (cluster-scoped), `sqs.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_sqs_queue` | `Queue` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_sqs_queue_policy` | `QueuePolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_sqs_queue_redrive_allow_policy` | `QueueRedriveAllowPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_sqs_queue_redrive_policy` | `QueueRedrivePolicy` | provider-generated | cloud-generated ID |  | no | high | none |
