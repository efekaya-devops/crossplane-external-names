# oam (AWS)

API groups: `oam.aws.m.upbound.io` (cluster-scoped), `oam.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_oam_link` | `Link` | provider-generated | cloud-generated ID | no | high | none |
| `aws_oam_sink` | `Sink` | provider-generated | cloud-generated ID | no | high | none |
| `aws_oam_sink_policy` | `SinkPolicy` | provider-generated | cloud-generated ID | no | high | none |
