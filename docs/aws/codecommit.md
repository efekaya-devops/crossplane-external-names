# codecommit (AWS)

API groups: `codecommit.aws.m.upbound.io` (cluster-scoped), `codecommit.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_codecommit_approval_rule_template` | `ApprovalRuleTemplate` | name | `name` | yes | low | none |
| `aws_codecommit_approval_rule_template_association` | `ApprovalRuleTemplateAssociation` | templated | - | no | low | none |
| `aws_codecommit_repository` | `Repository` | parameter | `repository_name` | yes | low | none |
| `aws_codecommit_trigger` | `Trigger` | provider-generated | cloud-generated ID | no | high | none |
