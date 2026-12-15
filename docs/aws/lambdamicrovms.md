# lambdamicrovms (AWS)

API groups: `lambdamicrovms.aws.upbound.io` (cluster-scoped), `lambdamicrovms.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_lambdamicrovms_image` | `Image` | custom (base: computed) | - |  | no | medium | none |
| `aws_lambdamicrovms_microvm` | `MicroVM` | computed | `microvm_id` |  | no | medium | none |
