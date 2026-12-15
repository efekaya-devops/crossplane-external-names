# ssoadmin (AWS)

API groups: `ssoadmin.aws.upbound.io` (cluster-scoped), `ssoadmin.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_ssoadmin_account_assignment` | `AccountAssignment` | templated | - | `{principal_id},{principal_type},{target_id},{target_type},{permission_set_arn},{instance_arn}` | no | low | none |
| `aws_ssoadmin_customer_managed_policy_attachment` | `CustomerManagedPolicyAttachment` | templated | - | `{customer_managed_policy_reference[0].name},{customer_managed_policy_reference[0].path},{permission_set_arn},{instance_arn}` | no | low | none |
| `aws_ssoadmin_instance_access_control_attributes` | `InstanceAccessControlAttributes` | templated | - | `{instance_arn}` | no | low | none |
| `aws_ssoadmin_managed_policy_attachment` | `ManagedPolicyAttachment` | templated | - | `{managed_policy_arn},{permission_set_arn},{instance_arn}` | no | low | none |
| `aws_ssoadmin_permission_set` | `PermissionSet` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ssoadmin_permission_set_inline_policy` | `PermissionSetInlinePolicy` | templated | - | `{permission_set_arn},{instance_arn}` | no | low | none |
| `aws_ssoadmin_permissions_boundary_attachment` | `PermissionsBoundaryAttachment` | custom | - |  | no | medium | none |
