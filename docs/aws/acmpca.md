# acmpca (AWS)

API groups: `acmpca.aws.m.upbound.io` (cluster-scoped), `acmpca.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_acmpca_certificate` | `Certificate` | provider-generated | cloud-generated ID | no | high | none |
| `aws_acmpca_certificate_authority` | `CertificateAuthority` | provider-generated | cloud-generated ID | no | high | none |
| `aws_acmpca_certificate_authority_certificate` | `CertificateAuthorityCertificate` | provider-generated | cloud-generated ID | no | high | none |
| `aws_acmpca_permission` | `Permission` | provider-generated | cloud-generated ID | no | high | none |
| `aws_acmpca_policy` | `Policy` | provider-generated | cloud-generated ID | no | high | none |
