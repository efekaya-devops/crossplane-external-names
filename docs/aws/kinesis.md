# kinesis (AWS)

API groups: `kinesis.aws.upbound.io` (cluster-scoped), `kinesis.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_kinesis_stream` | `Stream` | templated | `name` | `arn:{partition}:kinesis:{region}:{accountId}:stream/{name}` | yes | low | none |
| `aws_kinesis_stream_consumer` | `StreamConsumer` | provider-generated | cloud-generated ID |  | no | high | none |
