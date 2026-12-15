# s3control (AWS)

API groups: `s3control.aws.upbound.io` (cluster-scoped), `s3control.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_s3_access_point` | `AccessPoint` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_s3_account_public_access_block` | `AccountPublicAccessBlock` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_s3control_access_point_policy` | `AccessPointPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_s3control_multi_region_access_point` | `MultiRegionAccessPoint` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_s3control_multi_region_access_point_policy` | `MultiRegionAccessPointPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_s3control_object_lambda_access_point` | `ObjectLambdaAccessPoint` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_s3control_object_lambda_access_point_policy` | `ObjectLambdaAccessPointPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_s3control_storage_lens_configuration` | `StorageLensConfiguration` | provider-generated | cloud-generated ID |  | no | high | none |
