# iam (AWS)

API groups: `iam.aws.upbound.io` (cluster-scoped), `iam.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_iam_access_key` | `AccessKey` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_iam_account_alias` | `AccountAlias` | parameter | `account_alias` |  | yes | low | none |
| `aws_iam_account_password_policy` | `AccountPasswordPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_iam_group` | `Group` | name | `name` |  | yes | low | none |
| `aws_iam_group_membership` | `GroupMembership` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_iam_group_policy_attachment` | `GroupPolicyAttachment` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_iam_instance_profile` | `InstanceProfile` | name | `name` |  | yes | low | none |
| `aws_iam_openid_connect_provider` | `OpenIDConnectProvider` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_iam_policy` | `Policy` | custom (base: name) | - |  | no | medium | none |
| `aws_iam_role` | `Role` | name | `name` |  | yes | low | none |
| `aws_iam_role_policy` | `RolePolicy` | templated | `name` | `{role}:{name}` | yes | low | none |
| `aws_iam_role_policy_attachment` | `RolePolicyAttachment` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_iam_saml_provider` | `SAMLProvider` | templated | `name` | `arn:{partition}:iam::{accountId}:saml-provider/{name}` | yes | low | none |
| `aws_iam_server_certificate` | `ServerCertificate` | name | `name` |  | yes | low | none |
| `aws_iam_service_linked_role` | `ServiceLinkedRole` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_iam_service_specific_credential` | `ServiceSpecificCredential` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_iam_signing_certificate` | `SigningCertificate` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_iam_user` | `User` | name | `name` |  | yes | low | none |
| `aws_iam_user_group_membership` | `UserGroupMembership` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_iam_user_login_profile` | `UserLoginProfile` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_iam_user_policy_attachment` | `UserPolicyAttachment` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_iam_user_ssh_key` | `UserSSHKey` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_iam_virtual_mfa_device` | `VirtualMfaDevice` | provider-generated | cloud-generated ID |  | no | high | none |
