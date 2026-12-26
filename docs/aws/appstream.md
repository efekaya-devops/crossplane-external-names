# appstream (AWS)

API groups: `appstream.aws.upbound.io` (cluster-scoped), `appstream.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_appstream_directory_config` | `DirectoryConfig` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_appstream_fleet` | `Fleet` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_appstream_fleet_stack_association` | `FleetStackAssociation` | templated | - | `{fleet_name}/{stack_name}` | no | low | none |
| `aws_appstream_image_builder` | `ImageBuilder` | name | `name` |  | yes | low | none |
| `aws_appstream_stack` | `Stack` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_appstream_user` | `User` | templated | `user_name` | `{name}/{authentication_type}` | yes | low | none |
| `aws_appstream_user_stack_association` | `UserStackAssociation` | templated | - | `{user_name}/{authentication_type}/{stack_name}/` | no | low | none |
