# configservice (AWS)

API groups: `configservice.aws.upbound.io` (cluster-scoped), `configservice.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_config_config_rule` | `ConfigRule` | name | `name` |  | yes | low | none |
| `aws_config_configuration_aggregator` | `ConfigurationAggregator` | name | `name` |  | yes | low | none |
| `aws_config_configuration_recorder` | `ConfigurationRecorder` | name | `name` |  | yes | low | none |
| `aws_config_configuration_recorder_status` | `AWSConfigurationRecorderStatus` | name | `name` |  | yes | low | none |
| `aws_config_conformance_pack` | `ConformancePack` | name | `name` |  | yes | low | none |
| `aws_config_delivery_channel` | `DeliveryChannel` | name | `name` |  | yes | low | none |
| `aws_config_remediation_configuration` | `RemediationConfiguration` | parameter | `config_rule_name` |  | yes | low | none |
