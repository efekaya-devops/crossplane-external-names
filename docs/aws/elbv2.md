# elbv2 (AWS)

API groups: `elbv2.aws.upbound.io` (cluster-scoped), `elbv2.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_lb` | `LB` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lb_listener` | `LBListener` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lb_listener_certificate` | `LBListenerCertificate` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lb_listener_rule` | `LBListenerRule` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lb_target_group` | `LBTargetGroup` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lb_target_group_attachment` | `LBTargetGroupAttachment` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lb_trust_store` | `LBTrustStore` | provider-generated | cloud-generated ID |  | no | high | none |
