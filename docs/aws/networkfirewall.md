# networkfirewall (AWS)

API groups: `networkfirewall.aws.upbound.io` (cluster-scoped), `networkfirewall.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_networkfirewall_container_association` | `ContainerAssociation` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_networkfirewall_firewall` | `Firewall` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_networkfirewall_firewall_policy` | `FirewallPolicy` | templated | `name` | `arn:{partition}:network-firewall:{region}:{accountId}:firewall-policy/{name}` | yes | low | none |
| `aws_networkfirewall_logging_configuration` | `LoggingConfiguration` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_networkfirewall_rule_group` | `RuleGroup` | templated | - | `arn:{partition}:network-firewall:{region}:{accountId}:{type \| ToLower}-rulegroup/{name}` | yes | low | none |
