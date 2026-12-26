# sns (AWS)

API groups: `sns.aws.upbound.io` (cluster-scoped), `sns.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_sns_platform_application` | `PlatformApplication` | custom (base: templated) | - |  | no | medium | none |
| `aws_sns_sms_preferences` | `SMSPreferences` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_sns_topic` | `Topic` | templated | `name` | `arn:{partition}:sns:{region}:{accountId}:{name}` | yes | low | none |
| `aws_sns_topic_policy` | `TopicPolicy` | custom (base: provider-generated) | - | `{arn}` | no | medium | none |
| `aws_sns_topic_subscription` | `TopicSubscription` | provider-generated | cloud-generated ID |  | no | high | none |
