# licensemanager (AWS)

API groups: `licensemanager.aws.upbound.io` (cluster-scoped), `licensemanager.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_licensemanager_association` | `Association` | custom (base: provider-generated) | - | `{resource_arn},{license_configuration_arn}` | no | medium | none |
| `aws_licensemanager_license_configuration` | `LicenseConfiguration` | provider-generated | cloud-generated ID |  | no | high | none |
