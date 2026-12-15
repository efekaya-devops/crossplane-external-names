# sns (AWS)

API groups: `sns.aws.m.upbound.io` (cluster-scoped), `sns.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_sns_platform_application` | `PlatformApplication` | custom (base: templated) | - | no | medium | none |
| `aws_sns_sms_preferences` | `SMSPreferences` | provider-generated | cloud-generated ID | no | high | none |
| `aws_sns_topic` | `Topic` | templated | `name` | yes | low | none |
| `aws_sns_topic_policy` | `TopicPolicy` | custom (base: provider-generated) | - | no | medium | none |
| `aws_sns_topic_subscription` | `TopicSubscription` | provider-generated | cloud-generated ID | no | high | none |
