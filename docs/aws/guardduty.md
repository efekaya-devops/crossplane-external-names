# guardduty (AWS)

API groups: `guardduty.aws.upbound.io` (cluster-scoped), `guardduty.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_guardduty_detector` | `Detector` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_guardduty_filter` | `Filter` | templated | `name` | `{detector_id}:{name}` | yes | low | none |
| `aws_guardduty_malware_protection_plan` | `MalwareProtectionPlan` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_guardduty_member` | `Member` | provider-generated | cloud-generated ID |  | no | high | none |
