# efs (AWS)

API groups: `efs.aws.upbound.io` (cluster-scoped), `efs.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_efs_access_point` | `AccessPoint` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_efs_backup_policy` | `BackupPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_efs_file_system` | `FileSystem` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_efs_file_system_policy` | `FileSystemPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_efs_mount_target` | `MountTarget` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_efs_replication_configuration` | `ReplicationConfiguration` | provider-generated | cloud-generated ID |  | no | high | none |
