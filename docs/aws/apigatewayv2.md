# apigatewayv2 (AWS)

API groups: `apigatewayv2.aws.upbound.io` (cluster-scoped), `apigatewayv2.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_apigatewayv2_api` | `API` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_apigatewayv2_api_mapping` | `APIMapping` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_apigatewayv2_authorizer` | `Authorizer` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_apigatewayv2_deployment` | `Deployment` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_apigatewayv2_domain_name` | `DomainName` | parameter | `domain_name` |  | yes | low | none |
| `aws_apigatewayv2_integration` | `Integration` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_apigatewayv2_integration_response` | `IntegrationResponse` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_apigatewayv2_model` | `Model` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_apigatewayv2_route` | `Route` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_apigatewayv2_route_response` | `RouteResponse` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_apigatewayv2_routing_rule` | `RoutingRule` | computed | `routing_rule_id` |  | no | medium | none |
| `aws_apigatewayv2_stage` | `Stage` | name | `name` |  | yes | low | none |
| `aws_apigatewayv2_vpc_link` | `VPCLink` | provider-generated | cloud-generated ID |  | no | high | none |
