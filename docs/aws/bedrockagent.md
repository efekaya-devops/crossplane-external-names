# bedrockagent (AWS)

API groups: `bedrockagent.aws.upbound.io` (cluster-scoped), `bedrockagent.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_bedrockagent_agent` | `Agent` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_bedrockagent_agent_knowledge_base_association` | `AgentKnowledgeBaseAssociation` | templated | - | `{agent_id},DRAFT,{knowledge_base_id}` | no | low | none |
| `aws_bedrockagent_data_source` | `DataSource` | custom (base: computed) | - |  | no | medium | none |
| `aws_bedrockagent_flow` | `Flow` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_bedrockagent_knowledge_base` | `KnowledgeBase` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_bedrockagent_prompt` | `Prompt` | custom (base: provider-generated) | - |  | no | medium | none |
