# medialive (AWS)

API groups: `medialive.aws.upbound.io` (cluster-scoped), `medialive.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_medialive_channel` | `Channel` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_medialive_input` | `Input` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_medialive_input_security_group` | `InputSecurityGroup` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_medialive_multiplex` | `Multiplex` | provider-generated | cloud-generated ID |  | no | high | none |
