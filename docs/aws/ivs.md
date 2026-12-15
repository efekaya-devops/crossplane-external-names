# ivs (AWS)

API groups: `ivs.aws.upbound.io` (cluster-scoped), `ivs.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_ivs_channel` | `Channel` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ivs_recording_configuration` | `RecordingConfiguration` | provider-generated | cloud-generated ID |  | no | high | none |
