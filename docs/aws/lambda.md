# lambda (AWS)

API groups: `lambda.aws.upbound.io` (cluster-scoped), `lambda.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_lambda_alias` | `Alias` | templated | `name` | `arn:{partition}:lambda:{region}:{accountId}:function:{function_name}:{name}` | yes | low | none |
| `aws_lambda_code_signing_config` | `CodeSigningConfig` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lambda_event_source_mapping` | `EventSourceMapping` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lambda_function` | `Function` | parameter | `function_name` |  | yes | low | none |
| `aws_lambda_function_event_invoke_config` | `FunctionEventInvokeConfig` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lambda_function_url` | `FunctionURL` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_lambda_invocation` | `Invocation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lambda_layer_version` | `LayerVersion` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lambda_layer_version_permission` | `LayerVersionPermission` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lambda_permission` | `Permission` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lambda_provisioned_concurrency_config` | `ProvisionedConcurrencyConfig` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lambda_runtime_management_config` | `RuntimeManagementConfig` | custom (base: provider-generated) | - |  | no | medium | none |
