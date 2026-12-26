# elastictranscoder (AWS)

API groups: `elastictranscoder.aws.upbound.io` (cluster-scoped), `elastictranscoder.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_elastictranscoder_pipeline` | `Pipeline` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_elastictranscoder_preset` | `Preset` | provider-generated | cloud-generated ID |  | no | high | none |
