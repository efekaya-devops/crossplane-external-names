# devopsagent (AWS)

API groups: `devopsagent.aws.upbound.io` (cluster-scoped), `devopsagent.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_devopsagent_agent_space` | `AgentSpace` | computed | `agent_space_id` |  | no | medium | none |
| `aws_devopsagent_asset` | `Asset` | computed | `asset_id` |  | no | medium | none |
| `aws_devopsagent_association` | `Association` | computed | `association_id` |  | no | medium | none |
