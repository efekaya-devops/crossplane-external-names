# privateca (GCP)

API groups: `privateca.gcp.m.upbound.io` (cluster-scoped), `privateca.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_privateca_ca_pool` | `CAPool` | templated | `name` | yes | low | none |
| `google_privateca_ca_pool_iam_member` | `CAPoolIAMMember` | provider-generated | cloud-generated ID | no | high | none |
| `google_privateca_certificate` | `Certificate` | templated | `name` | yes | low | none |
| `google_privateca_certificate_authority` | `CertificateAuthority` | templated | `certificate_authority_id` | yes | low | none |
| `google_privateca_certificate_template` | `CertificateTemplate` | templated | `name` | yes | low | none |
| `google_privateca_certificate_template_iam_member` | `CertificateTemplateIAMMember` | provider-generated | cloud-generated ID | no | high | none |
