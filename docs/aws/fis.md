# fis (AWS)

API groups: `fis.aws.upbound.io` (cluster-scoped), `fis.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_fis_experiment_template` | `ExperimentTemplate` | provider-generated | cloud-generated ID |  | no | high | none |
