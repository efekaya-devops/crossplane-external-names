# appstream (AWS)

API groups: `appstream.aws.m.upbound.io` (cluster-scoped), `appstream.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_appstream_directory_config` | `DirectoryConfig` | provider-generated | cloud-generated ID | no | high | none |
| `aws_appstream_fleet` | `Fleet` | provider-generated | cloud-generated ID | no | high | none |
| `aws_appstream_fleet_stack_association` | `FleetStackAssociation` | templated | - | no | low | none |
| `aws_appstream_image_builder` | `ImageBuilder` | name | `name` | yes | low | none |
| `aws_appstream_stack` | `Stack` | provider-generated | cloud-generated ID | no | high | none |
| `aws_appstream_user` | `User` | templated | `user_name` | yes | low | none |
| `aws_appstream_user_stack_association` | `UserStackAssociation` | templated | - | no | low | none |
