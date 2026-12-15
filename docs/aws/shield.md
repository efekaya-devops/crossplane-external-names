# shield (AWS)

API groups: `shield.aws.m.upbound.io` (cluster-scoped), `shield.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_shield_protection` | `Protection` | provider-generated | cloud-generated ID | no | high | none |
| `aws_shield_protection_health_check_association` | `ProtectionHealthCheckAssociation` | templated | - | no | low | none |
