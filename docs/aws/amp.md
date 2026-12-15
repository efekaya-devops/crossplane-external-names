# amp (AWS)

API groups: `amp.aws.m.upbound.io` (cluster-scoped), `amp.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_prometheus_alert_manager_definition` | `AlertManagerDefinition` | provider-generated | cloud-generated ID | no | high | none |
| `aws_prometheus_rule_group_namespace` | `RuleGroupNamespace` | templated | `name` | yes | low | none |
| `aws_prometheus_scraper` | `Scraper` | custom (base: provider-generated) | - | no | medium | none |
| `aws_prometheus_workspace` | `Workspace` | provider-generated | cloud-generated ID | no | high | none |
