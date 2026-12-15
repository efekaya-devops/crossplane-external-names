# acm (AWS)

API groups: `acm.aws.upbound.io` (cluster-scoped), `acm.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_acm_certificate` | `Certificate` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_acm_certificate_validation` | `CertificateValidation` | provider-generated | cloud-generated ID |  | no | high | none |
