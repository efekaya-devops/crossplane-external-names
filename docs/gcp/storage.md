# storage (GCP)

API groups: `storage.gcp.upbound.io` (cluster-scoped), `storage.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_storage_bucket` | `Bucket` | templated | `name` | `{project}/{name}` | yes | low | none |
| `google_storage_bucket_access_control` | `BucketAccessControl` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_storage_bucket_acl` | `BucketACL` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_storage_bucket_iam_member` | `BucketIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_storage_bucket_iam_policy` | `BucketIAMPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_storage_bucket_object` | `BucketObject` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_storage_default_object_access_control` | `DefaultObjectAccessControl` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_storage_default_object_acl` | `DefaultObjectACL` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_storage_hmac_key` | `HMACKey` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_storage_insights_report_config` | `InsightsReportConfig` | custom (base: provider-generated) | - |  | no | medium | none |
| `google_storage_managed_folder` | `ManagedFolder` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_storage_managed_folder_iam_member` | `ManagedFolderIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_storage_notification` | `Notification` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_storage_object_access_control` | `ObjectAccessControl` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_storage_object_acl` | `ObjectACL` | provider-generated | cloud-generated ID |  | no | high | none |
