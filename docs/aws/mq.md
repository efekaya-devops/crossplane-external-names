# mq (AWS)

API groups: `mq.aws.m.upbound.io` (cluster-scoped), `mq.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_mq_broker` | `Broker` | provider-generated | cloud-generated ID | no | high | none |
| `aws_mq_configuration` | `Configuration` | provider-generated | cloud-generated ID | no | high | none |
| `aws_mq_user` | `User` | custom (base: provider-generated) | - | no | medium | none |
