# datasync (AWS)

API groups: `datasync.aws.upbound.io` (cluster-scoped), `datasync.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_datasync_location_s3` | `LocationS3` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_datasync_task` | `Task` | provider-generated | cloud-generated ID |  | no | high | none |
