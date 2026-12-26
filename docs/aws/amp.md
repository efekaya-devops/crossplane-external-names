# amp (AWS)

API groups: `amp.aws.upbound.io` (cluster-scoped), `amp.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_prometheus_alert_manager_definition` | `AlertManagerDefinition` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_prometheus_rule_group_namespace` | `RuleGroupNamespace` | templated | `name` | `arn:{partition}:aps:{region}:{accountId}:rulegroupsnamespace/{workspace_id}/{name}` | yes | low | none |
| `aws_prometheus_scraper` | `Scraper` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_prometheus_workspace` | `Workspace` | provider-generated | cloud-generated ID |  | no | high | none |
