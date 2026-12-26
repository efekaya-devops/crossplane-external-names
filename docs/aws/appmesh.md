# appmesh (AWS)

API groups: `appmesh.aws.upbound.io` (cluster-scoped), `appmesh.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_appmesh_gateway_route` | `GatewayRoute` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_appmesh_mesh` | `Mesh` | name | `name` |  | yes | low | none |
| `aws_appmesh_route` | `Route` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_appmesh_virtual_gateway` | `VirtualGateway` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_appmesh_virtual_node` | `VirtualNode` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_appmesh_virtual_router` | `VirtualRouter` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_appmesh_virtual_service` | `VirtualService` | provider-generated | cloud-generated ID |  | no | high | none |
