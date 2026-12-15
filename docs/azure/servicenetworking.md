# servicenetworking (Azure)

API groups: `servicenetworking.azure.m.upbound.io` (cluster-scoped), `servicenetworking.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_application_load_balancer` | `ApplicationLoadBalancer` | templated | `name` | yes | low | none |
| `azurerm_application_load_balancer_frontend` | `ApplicationLoadBalancerFrontend` | templated | `name` | yes | low | none |
| `azurerm_application_load_balancer_security_policy` | `ApplicationLoadBalancerSecurityPolicy` | templated | `name` | yes | low | none |
| `azurerm_application_load_balancer_subnet_association` | `ApplicationLoadBalancerSubnetAssociation` | templated | `name` | yes | low | none |
