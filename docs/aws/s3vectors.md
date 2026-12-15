# s3vectors (AWS)

API groups: `s3vectors.aws.upbound.io` (cluster-scoped), `s3vectors.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_s3vectors_index` | `Index` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_s3vectors_vector_bucket` | `VectorBucket` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_s3vectors_vector_bucket_policy` | `VectorBucketPolicy` | custom (base: provider-generated) | - |  | no | medium | none |
