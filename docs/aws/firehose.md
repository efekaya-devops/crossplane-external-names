# firehose (AWS)

API groups: `firehose.aws.upbound.io` (cluster-scoped), `firehose.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_kinesis_firehose_delivery_stream` | `DeliveryStream` | provider-generated | cloud-generated ID |  | no | high | none |
