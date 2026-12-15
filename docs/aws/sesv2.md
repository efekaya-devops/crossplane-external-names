# sesv2 (AWS)

API groups: `sesv2.aws.upbound.io` (cluster-scoped), `sesv2.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_sesv2_configuration_set` | `ConfigurationSet` | parameter | `configuration_set_name` |  | yes | low | none |
| `aws_sesv2_configuration_set_event_destination` | `ConfigurationSetEventDestination` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_sesv2_dedicated_ip_pool` | `DedicatedIPPool` | parameter | `pool_name` |  | yes | low | none |
| `aws_sesv2_email_identity` | `EmailIdentity` | parameter | `email_identity` |  | yes | low | none |
| `aws_sesv2_email_identity_feedback_attributes` | `EmailIdentityFeedbackAttributes` | parameter | `email_identity` |  | yes | low | none |
| `aws_sesv2_email_identity_mail_from_attributes` | `EmailIdentityMailFromAttributes` | parameter | `email_identity` |  | yes | low | none |
| `aws_sesv2_tenant` | `Tenant` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_sesv2_tenant_resource_association` | `TenantResourceAssociation` | custom (base: provider-generated) | - |  | no | medium | none |
