# codebuild (AWS)

API groups: `codebuild.aws.m.upbound.io` (cluster-scoped), `codebuild.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_codebuild_project` | `Project` | templated | `name` | yes | low | none |
| `aws_codebuild_report_group` | `ReportGroup` | templated | `name` | yes | low | none |
| `aws_codebuild_source_credential` | `SourceCredential` | provider-generated | cloud-generated ID | no | high | none |
| `aws_codebuild_webhook` | `Webhook` | custom (base: provider-generated) | - | no | medium | none |
