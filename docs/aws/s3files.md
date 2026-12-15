# s3files (AWS)

API groups: `s3files.aws.upbound.io` (cluster-scoped), `s3files.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_s3files_access_point` | `AccessPoint` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_s3files_file_system` | `FileSystem` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_s3files_file_system_policy` | `FileSystemPolicy` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_s3files_mount_target` | `MountTarget` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_s3files_synchronization_configuration` | `SynchronizationConfiguration` | custom (base: provider-generated) | - |  | no | medium | none |
