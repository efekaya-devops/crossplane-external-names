# ssm (AWS)

API groups: `ssm.aws.upbound.io` (cluster-scoped), `ssm.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_ssm_activation` | `Activation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ssm_association` | `Association` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ssm_default_patch_baseline` | `DefaultPatchBaseline` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ssm_document` | `Document` | name | `name` |  | yes | low | none |
| `aws_ssm_maintenance_window` | `MaintenanceWindow` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ssm_maintenance_window_target` | `MaintenanceWindowTarget` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ssm_maintenance_window_task` | `MaintenanceWindowTask` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ssm_parameter` | `Parameter` | name | `name` |  | yes | low | none |
| `aws_ssm_patch_baseline` | `PatchBaseline` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ssm_patch_group` | `PatchGroup` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ssm_resource_data_sync` | `ResourceDataSync` | name | `name` |  | yes | low | none |
| `aws_ssm_service_setting` | `ServiceSetting` | provider-generated | cloud-generated ID |  | no | high | none |
