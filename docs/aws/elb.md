# elb (AWS)

API groups: `elb.aws.upbound.io` (cluster-scoped), `elb.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_app_cookie_stickiness_policy` | `AppCookieStickinessPolicy` | templated | `name` | `{load_balancer}:{lb_port}:{name}` | yes | low | none |
| `aws_elb` | `ELB` | name | `name` |  | yes | low | none |
| `aws_elb_attachment` | `Attachment` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lb_cookie_stickiness_policy` | `LBCookieStickinessPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lb_ssl_negotiation_policy` | `LBSSLNegotiationPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_load_balancer_backend_server_policy` | `BackendServerPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_load_balancer_listener_policy` | `ListenerPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_load_balancer_policy` | `Policy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_proxy_protocol_policy` | `ProxyProtocolPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
