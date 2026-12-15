# kinesis (AWS)

API groups: `kinesis.aws.m.upbound.io` (cluster-scoped), `kinesis.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_kinesis_stream` | `Stream` | templated | `name` | yes | low | none |
| `aws_kinesis_stream_consumer` | `StreamConsumer` | provider-generated | cloud-generated ID | no | high | none |
