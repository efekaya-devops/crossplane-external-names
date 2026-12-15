# evidently (AWS)

API groups: `evidently.aws.m.upbound.io` (cluster-scoped), `evidently.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_evidently_feature` | `Feature` | templated | `name` | yes | low | none |
| `aws_evidently_project` | `Project` | provider-generated | cloud-generated ID | no | high | none |
| `aws_evidently_segment` | `Segment` | templated | `name` | yes | low | none |
