# licensemanager (AWS)

API groups: `licensemanager.aws.m.upbound.io` (cluster-scoped), `licensemanager.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_licensemanager_association` | `Association` | custom (base: provider-generated) | - | no | medium | none |
| `aws_licensemanager_license_configuration` | `LicenseConfiguration` | provider-generated | cloud-generated ID | no | high | none |
