# macie2 (AWS)

API groups: `macie2.aws.upbound.io` (cluster-scoped), `macie2.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_macie2_account` | `Account` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_macie2_classification_job` | `ClassificationJob` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_macie2_custom_data_identifier` | `CustomDataIdentifier` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_macie2_findings_filter` | `FindingsFilter` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_macie2_invitation_accepter` | `InvitationAccepter` | custom (base: provider-generated) | - | `{administrator_account_id}` | no | medium | none |
| `aws_macie2_member` | `Member` | custom (base: provider-generated) | - | `{account_id}` | no | medium | none |
