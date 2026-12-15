# connect (AWS)

API groups: `connect.aws.m.upbound.io` (cluster-scoped), `connect.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_connect_bot_association` | `BotAssociation` | templated | - | no | low | none |
| `aws_connect_contact_flow` | `ContactFlow` | provider-generated | cloud-generated ID | no | high | none |
| `aws_connect_contact_flow_module` | `ContactFlowModule` | provider-generated | cloud-generated ID | no | high | none |
| `aws_connect_hours_of_operation` | `HoursOfOperation` | provider-generated | cloud-generated ID | no | high | none |
| `aws_connect_instance` | `Instance` | provider-generated | cloud-generated ID | no | high | none |
| `aws_connect_instance_storage_config` | `InstanceStorageConfig` | provider-generated | cloud-generated ID | no | high | none |
| `aws_connect_lambda_function_association` | `LambdaFunctionAssociation` | templated | - | no | low | none |
| `aws_connect_phone_number` | `PhoneNumber` | provider-generated | cloud-generated ID | no | high | none |
| `aws_connect_queue` | `Queue` | provider-generated | cloud-generated ID | no | high | none |
| `aws_connect_quick_connect` | `QuickConnect` | provider-generated | cloud-generated ID | no | high | none |
| `aws_connect_routing_profile` | `RoutingProfile` | provider-generated | cloud-generated ID | no | high | none |
| `aws_connect_security_profile` | `SecurityProfile` | provider-generated | cloud-generated ID | no | high | none |
| `aws_connect_user` | `User` | provider-generated | cloud-generated ID | no | high | none |
| `aws_connect_user_hierarchy_structure` | `UserHierarchyStructure` | provider-generated | cloud-generated ID | no | high | none |
| `aws_connect_vocabulary` | `Vocabulary` | provider-generated | cloud-generated ID | no | high | none |
