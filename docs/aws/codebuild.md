# codebuild (AWS)

API groups: `codebuild.aws.upbound.io` (cluster-scoped), `codebuild.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_codebuild_project` | `Project` | templated | `name` | `arn:{partition}:codebuild:{region}:{accountId}:project/{name}` | yes | low | none |
| `aws_codebuild_report_group` | `ReportGroup` | templated | `name` | `arn:{partition}:codebuild:{region}:{accountId}:report-group/{name}` | yes | low | none |
| `aws_codebuild_source_credential` | `SourceCredential` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_codebuild_webhook` | `Webhook` | custom (base: provider-generated) | - |  | no | medium | none |
