# inspector (AWS)

API groups: `inspector.aws.m.upbound.io` (cluster-scoped), `inspector.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_inspector_assessment_target` | `AssessmentTarget` | provider-generated | cloud-generated ID | no | high | none |
| `aws_inspector_assessment_template` | `AssessmentTemplate` | provider-generated | cloud-generated ID | no | high | none |
| `aws_inspector_resource_group` | `ResourceGroup` | provider-generated | cloud-generated ID | no | high | none |
