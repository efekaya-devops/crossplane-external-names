# identityplatform (GCP)

API groups: `identityplatform.gcp.m.upbound.io` (cluster-scoped), `identityplatform.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_identity_platform_config` | `Config` | templated | - | no | low | none |
| `google_identity_platform_default_supported_idp_config` | `DefaultSupportedIdPConfig` | provider-generated | cloud-generated ID | no | high | none |
| `google_identity_platform_inbound_saml_config` | `InboundSAMLConfig` | provider-generated | cloud-generated ID | no | high | none |
| `google_identity_platform_oauth_idp_config` | `OAuthIdPConfig` | provider-generated | cloud-generated ID | no | high | none |
| `google_identity_platform_tenant` | `Tenant` | provider-generated | cloud-generated ID | no | high | none |
| `google_identity_platform_tenant_default_supported_idp_config` | `TenantDefaultSupportedIdPConfig` | provider-generated | cloud-generated ID | no | high | none |
| `google_identity_platform_tenant_inbound_saml_config` | `TenantInboundSAMLConfig` | provider-generated | cloud-generated ID | no | high | none |
| `google_identity_platform_tenant_oauth_idp_config` | `TenantOAuthIdPConfig` | provider-generated | cloud-generated ID | no | high | none |
