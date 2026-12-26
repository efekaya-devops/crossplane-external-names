# codecommit (AWS)

API groups: `codecommit.aws.upbound.io` (cluster-scoped), `codecommit.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_codecommit_approval_rule_template` | `ApprovalRuleTemplate` | name | `name` |  | yes | low | none |
| `aws_codecommit_approval_rule_template_association` | `ApprovalRuleTemplateAssociation` | templated | - | `{approval_rule_template_name},{repository_name}` | no | low | none |
| `aws_codecommit_repository` | `Repository` | parameter | `repository_name` |  | yes | low | none |
| `aws_codecommit_trigger` | `Trigger` | provider-generated | cloud-generated ID |  | no | high | none |
