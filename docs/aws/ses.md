# ses (AWS)

API groups: `ses.aws.upbound.io` (cluster-scoped), `ses.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_ses_active_receipt_rule_set` | `ActiveReceiptRuleSet` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ses_configuration_set` | `ConfigurationSet` | name | `name` |  | yes | low | none |
| `aws_ses_domain_dkim` | `DomainDKIM` | parameter | `domain` |  | yes | low | none |
| `aws_ses_domain_identity` | `DomainIdentity` | parameter | `domain` |  | yes | low | none |
| `aws_ses_domain_mail_from` | `DomainMailFrom` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ses_email_identity` | `EmailIdentity` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ses_event_destination` | `EventDestination` | name | `name` |  | yes | low | none |
| `aws_ses_identity_notification_topic` | `IdentityNotificationTopic` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ses_identity_policy` | `IdentityPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ses_receipt_filter` | `ReceiptFilter` | name | `name` |  | yes | low | none |
| `aws_ses_receipt_rule` | `ReceiptRule` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ses_receipt_rule_set` | `ReceiptRuleSet` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ses_template` | `Template` | name | `name` |  | yes | low | none |
