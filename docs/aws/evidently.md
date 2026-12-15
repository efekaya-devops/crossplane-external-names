# evidently (AWS)

API groups: `evidently.aws.upbound.io` (cluster-scoped), `evidently.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_evidently_feature` | `Feature` | templated | `name` | `{name}:{project}` | yes | low | none |
| `aws_evidently_project` | `Project` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_evidently_segment` | `Segment` | templated | `name` | `arn:{partition}:evidently:{region}:{accountId}:segment/{name}` | yes | low | none |
