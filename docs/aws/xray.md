# xray (AWS)

API groups: `xray.aws.m.upbound.io` (cluster-scoped), `xray.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_xray_encryption_config` | `EncryptionConfig` | provider-generated | cloud-generated ID | no | high | none |
| `aws_xray_group` | `Group` | provider-generated | cloud-generated ID | no | high | none |
| `aws_xray_sampling_rule` | `SamplingRule` | parameter | `rule_name` | yes | low | none |
