# mq (AWS)

API groups: `mq.aws.upbound.io` (cluster-scoped), `mq.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_mq_broker` | `Broker` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_mq_configuration` | `Configuration` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_mq_user` | `User` | custom (base: provider-generated) | - |  | no | medium | none |
