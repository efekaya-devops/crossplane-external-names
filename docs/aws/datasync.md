# datasync (AWS)

API groups: `datasync.aws.m.upbound.io` (cluster-scoped), `datasync.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_datasync_location_s3` | `LocationS3` | provider-generated | cloud-generated ID | no | high | none |
| `aws_datasync_task` | `Task` | provider-generated | cloud-generated ID | no | high | none |
