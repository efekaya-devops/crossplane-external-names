# bedrock (AWS)

API groups: `bedrock.aws.upbound.io` (cluster-scoped), `bedrock.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_bedrock_custom_model` | `CustomModel` | computed | `job_arn` |  | no | medium | none |
| `aws_bedrock_evaluation_job` | `EvaluationJob` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_bedrock_foundation_model_agreement` | `FoundationModelAgreement` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_bedrock_guardrail` | `Guardrail` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_bedrock_guardrail_version` | `GuardrailVersion` | computed | `version` |  | no | medium | none |
| `aws_bedrock_inference_profile` | `InferenceProfile` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_bedrock_model_invocation_job` | `ModelInvocationJob` | computed | `job_arn` |  | no | medium | none |
| `aws_bedrock_model_invocation_logging_configuration` | `ModelInvocationLoggingConfiguration` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_bedrock_provisioned_model_throughput` | `ProvisionedModelThroughput` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_bedrock_use_case_for_model_access` | `UseCaseForModelAccess` | custom (base: provider-generated) | - |  | no | medium | none |
