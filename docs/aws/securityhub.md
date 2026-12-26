# securityhub (AWS)

API groups: `securityhub.aws.upbound.io` (cluster-scoped), `securityhub.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_securityhub_account` | `Account` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_securityhub_action_target` | `ActionTarget` | templated | `identifier` | `arn:{partition}:securityhub:{region}:{accountId}:action/custom/{name}` | yes | low | none |
| `aws_securityhub_finding_aggregator` | `FindingAggregator` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_securityhub_insight` | `Insight` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_securityhub_invite_accepter` | `InviteAccepter` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_securityhub_member` | `Member` | custom (base: provider-generated) | - | `{account_id}` | no | medium | none |
| `aws_securityhub_product_subscription` | `ProductSubscription` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_securityhub_standards_subscription` | `StandardsSubscription` | custom (base: provider-generated) | - | `{standards_arn}` | no | medium | none |
