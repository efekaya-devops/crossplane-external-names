# ssoadmin (AWS)

API groups: `ssoadmin.aws.m.upbound.io` (cluster-scoped), `ssoadmin.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_ssoadmin_account_assignment` | `AccountAssignment` | templated | - | no | low | none |
| `aws_ssoadmin_customer_managed_policy_attachment` | `CustomerManagedPolicyAttachment` | templated | - | no | low | none |
| `aws_ssoadmin_instance_access_control_attributes` | `InstanceAccessControlAttributes` | templated | - | no | low | none |
| `aws_ssoadmin_managed_policy_attachment` | `ManagedPolicyAttachment` | templated | - | no | low | none |
| `aws_ssoadmin_permission_set` | `PermissionSet` | provider-generated | cloud-generated ID | no | high | none |
| `aws_ssoadmin_permission_set_inline_policy` | `PermissionSetInlinePolicy` | templated | - | no | low | none |
| `aws_ssoadmin_permissions_boundary_attachment` | `PermissionsBoundaryAttachment` | custom | - | no | medium | none |
