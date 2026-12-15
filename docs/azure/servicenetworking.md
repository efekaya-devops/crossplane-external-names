# servicenetworking (Azure)

API groups: `servicenetworking.azure.upbound.io` (cluster-scoped), `servicenetworking.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_application_load_balancer` | `ApplicationLoadBalancer` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.ServiceNetworking/trafficControllers/{name}` | yes | low | none |
| `azurerm_application_load_balancer_frontend` | `ApplicationLoadBalancerFrontend` | templated | `name` | `{application_load_balancer_id}/frontends/{name}` | yes | low | none |
| `azurerm_application_load_balancer_security_policy` | `ApplicationLoadBalancerSecurityPolicy` | templated | `name` | `{application_load_balancer_id}/securityPolicies/{name}` | yes | low | none |
| `azurerm_application_load_balancer_subnet_association` | `ApplicationLoadBalancerSubnetAssociation` | templated | `name` | `{application_load_balancer_id}/associations/{name}` | yes | low | none |
