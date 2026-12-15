# osis (AWS)

API groups: `osis.aws.upbound.io` (cluster-scoped), `osis.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_osis_pipeline` | `Pipeline` | parameter | `pipeline_name` |  | yes | low | none |
