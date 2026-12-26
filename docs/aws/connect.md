# connect (AWS)

API groups: `connect.aws.upbound.io` (cluster-scoped), `connect.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_connect_bot_association` | `BotAssociation` | templated | - | `{instance_id}:{lex_bot[0].name}:{lex_bot[0].lex_region}` | no | low | none |
| `aws_connect_contact_flow` | `ContactFlow` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_connect_contact_flow_module` | `ContactFlowModule` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_connect_hours_of_operation` | `HoursOfOperation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_connect_instance` | `Instance` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_connect_instance_storage_config` | `InstanceStorageConfig` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_connect_lambda_function_association` | `LambdaFunctionAssociation` | templated | - | `{instance_id},{function_arn}` | no | low | none |
| `aws_connect_phone_number` | `PhoneNumber` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_connect_queue` | `Queue` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_connect_quick_connect` | `QuickConnect` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_connect_routing_profile` | `RoutingProfile` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_connect_security_profile` | `SecurityProfile` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_connect_user` | `User` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_connect_user_hierarchy_structure` | `UserHierarchyStructure` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_connect_vocabulary` | `Vocabulary` | provider-generated | cloud-generated ID |  | no | high | none |
