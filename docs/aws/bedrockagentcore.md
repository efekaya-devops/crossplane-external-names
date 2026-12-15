# bedrockagentcore (AWS)

API groups: `bedrockagentcore.aws.upbound.io` (cluster-scoped), `bedrockagentcore.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_bedrockagentcore_agent_runtime` | `AgentRuntime` | computed | `agent_runtime_id` |  | no | medium | none |
| `aws_bedrockagentcore_agent_runtime_endpoint` | `AgentRuntimeEndpoint` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_bedrockagentcore_api_key_credential_provider` | `APIKeyCredentialProvider` | custom (base: name) | - |  | no | medium | none |
| `aws_bedrockagentcore_browser` | `Browser` | computed | `browser_id` |  | no | medium | none |
| `aws_bedrockagentcore_browser_profile` | `BrowserProfile` | computed | `profile_id` |  | no | medium | none |
| `aws_bedrockagentcore_code_interpreter` | `CodeInterpreter` | computed | `code_interpreter_id` |  | no | medium | none |
| `aws_bedrockagentcore_evaluator` | `Evaluator` | computed | `evaluator_id` |  | no | medium | none |
| `aws_bedrockagentcore_gateway` | `Gateway` | computed | `gateway_id` |  | no | medium | none |
| `aws_bedrockagentcore_gateway_rule` | `GatewayRule` | computed | `rule_id` |  | no | medium | none |
| `aws_bedrockagentcore_gateway_target` | `GatewayTarget` | computed | `target_id` |  | no | medium | none |
| `aws_bedrockagentcore_harness` | `Harness` | computed | `harness_id` |  | no | medium | none |
| `aws_bedrockagentcore_memory` | `Memory` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_bedrockagentcore_memory_strategy` | `MemoryStrategy` | computed | `memory_strategy_id` |  | no | medium | none |
| `aws_bedrockagentcore_oauth2_credential_provider` | `Oauth2CredentialProvider` | custom (base: name) | - |  | no | medium | none |
| `aws_bedrockagentcore_online_evaluation_config` | `OnlineEvaluationConfig` | computed | `online_evaluation_config_id` |  | no | medium | none |
| `aws_bedrockagentcore_policy` | `Policy` | computed | `policy_id` |  | no | medium | none |
| `aws_bedrockagentcore_policy_engine` | `PolicyEngine` | computed | `policy_engine_id` |  | no | medium | none |
| `aws_bedrockagentcore_resource_policy` | `ResourcePolicy` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_bedrockagentcore_token_vault_cmk` | `TokenVaultCmk` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_bedrockagentcore_workload_identity` | `WorkloadIdentity` | custom (base: name) | - |  | no | medium | none |
