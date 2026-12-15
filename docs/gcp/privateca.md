# privateca (GCP)

API groups: `privateca.gcp.upbound.io` (cluster-scoped), `privateca.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_privateca_ca_pool` | `CAPool` | templated | `name` | `projects/{project}/locations/{location}/caPools/{name}` | yes | low | none |
| `google_privateca_ca_pool_iam_member` | `CAPoolIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_privateca_certificate` | `Certificate` | templated | `name` | `projects/{project}/locations/{location}/caPools/{pool}/certificates/{name}` | yes | low | none |
| `google_privateca_certificate_authority` | `CertificateAuthority` | templated | `certificate_authority_id` | `projects/{project}/locations/{location}/caPools/{pool}/certificateAuthorities/{name}` | yes | low | none |
| `google_privateca_certificate_template` | `CertificateTemplate` | templated | `name` | `projects/{project}/locations/{location}/certificateTemplates/{name}` | yes | low | none |
| `google_privateca_certificate_template_iam_member` | `CertificateTemplateIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
