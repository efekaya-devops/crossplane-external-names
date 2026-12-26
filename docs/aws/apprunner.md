# apprunner (AWS)

API groups: `apprunner.aws.upbound.io` (cluster-scoped), `apprunner.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_apprunner_auto_scaling_configuration_version` | `AutoScalingConfigurationVersion` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_apprunner_connection` | `Connection` | parameter | `connection_name` |  | yes | low | none |
| `aws_apprunner_observability_configuration` | `ObservabilityConfiguration` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_apprunner_service` | `Service` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_apprunner_vpc_connector` | `VPCConnector` | provider-generated | cloud-generated ID |  | no | high | none |
