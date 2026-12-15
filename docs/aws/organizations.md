# organizations (AWS)

API groups: `organizations.aws.m.upbound.io` (cluster-scoped), `organizations.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_organizations_account` | `Account` | provider-generated | cloud-generated ID | no | high | none |
| `aws_organizations_delegated_administrator` | `DelegatedAdministrator` | custom (base: provider-generated) | - | no | medium | none |
| `aws_organizations_organization` | `Organization` | provider-generated | cloud-generated ID | no | high | none |
| `aws_organizations_organizational_unit` | `OrganizationalUnit` | provider-generated | cloud-generated ID | no | high | none |
| `aws_organizations_policy` | `Policy` | provider-generated | cloud-generated ID | no | high | none |
| `aws_organizations_policy_attachment` | `PolicyAttachment` | custom (base: provider-generated) | - | no | medium | none |
