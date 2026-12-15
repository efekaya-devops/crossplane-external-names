# apigateway (AWS)

API groups: `apigateway.aws.upbound.io` (cluster-scoped), `apigateway.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_api_gateway_account` | `Account` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_api_gateway_api_key` | `APIKey` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_api_gateway_authorizer` | `Authorizer` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_api_gateway_base_path_mapping` | `BasePathMapping` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_api_gateway_client_certificate` | `ClientCertificate` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_api_gateway_deployment` | `Deployment` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_api_gateway_documentation_part` | `DocumentationPart` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_api_gateway_documentation_version` | `DocumentationVersion` | custom (base: provider-generated) | - | `{rest_api_id}/{version}` | no | medium | none |
| `aws_api_gateway_domain_name` | `DomainName` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_api_gateway_domain_name_access_association` | `DomainNameAccessAssociation` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_api_gateway_gateway_response` | `GatewayResponse` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_api_gateway_integration` | `Integration` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_api_gateway_integration_response` | `IntegrationResponse` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_api_gateway_method` | `Method` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_api_gateway_method_response` | `MethodResponse` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_api_gateway_method_settings` | `MethodSettings` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_api_gateway_model` | `Model` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_api_gateway_request_validator` | `RequestValidator` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_api_gateway_resource` | `Resource` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_api_gateway_rest_api` | `RestAPI` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_api_gateway_rest_api_policy` | `RestAPIPolicy` | custom (base: provider-generated) | - | `{rest_api_id}` | no | medium | none |
| `aws_api_gateway_stage` | `Stage` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_api_gateway_usage_plan` | `UsagePlan` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_api_gateway_usage_plan_key` | `UsagePlanKey` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_api_gateway_vpc_link` | `VPCLink` | provider-generated | cloud-generated ID |  | no | high | none |
