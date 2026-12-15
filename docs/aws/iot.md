# iot (AWS)

API groups: `iot.aws.upbound.io` (cluster-scoped), `iot.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_iot_authorizer` | `Authorizer` | name | `name` |  | yes | low | none |
| `aws_iot_certificate` | `Certificate` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_iot_domain_configuration` | `DomainConfiguration` | name | `name` |  | yes | low | none |
| `aws_iot_indexing_configuration` | `IndexingConfiguration` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_iot_logging_options` | `LoggingOptions` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_iot_policy` | `Policy` | name | `name` |  | yes | low | none |
| `aws_iot_policy_attachment` | `PolicyAttachment` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_iot_provisioning_template` | `ProvisioningTemplate` | name | `name` |  | yes | low | none |
| `aws_iot_role_alias` | `RoleAlias` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_iot_thing` | `Thing` | name | `name` |  | yes | low | none |
| `aws_iot_thing_group` | `ThingGroup` | name | `name` |  | yes | low | none |
| `aws_iot_thing_group_membership` | `ThingGroupMembership` | custom (base: provider-generated) | - | `{thing_group_name}/{thing_name}` | no | medium | none |
| `aws_iot_thing_principal_attachment` | `ThingPrincipalAttachment` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_iot_thing_type` | `ThingType` | custom (base: provider-generated) | - | `{param.name}` | no | medium | none |
| `aws_iot_topic_rule` | `TopicRule` | name | `name` |  | yes | low | none |
| `aws_iot_topic_rule_destination` | `TopicRuleDestination` | custom (base: templated) | - |  | no | medium | none |
