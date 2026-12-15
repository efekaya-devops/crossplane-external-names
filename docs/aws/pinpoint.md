# pinpoint (AWS)

API groups: `pinpoint.aws.m.upbound.io` (cluster-scoped), `pinpoint.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_pinpoint_app` | `App` | provider-generated | cloud-generated ID | no | high | none |
| `aws_pinpoint_sms_channel` | `SMSChannel` | custom (base: provider-generated) | - | no | medium | none |
