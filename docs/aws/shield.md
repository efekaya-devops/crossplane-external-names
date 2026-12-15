# shield (AWS)

API groups: `shield.aws.upbound.io` (cluster-scoped), `shield.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_shield_protection` | `Protection` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_shield_protection_health_check_association` | `ProtectionHealthCheckAssociation` | templated | - | `{shield_protection_id}+{health_check_arn}` | no | low | none |
