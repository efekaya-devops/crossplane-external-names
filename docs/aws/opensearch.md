# opensearch (AWS)

API groups: `opensearch.aws.upbound.io` (cluster-scoped), `opensearch.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_opensearch_authorize_vpc_endpoint_access` | `AuthorizeVPCEndpointAccess` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_opensearch_domain` | `Domain` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_opensearch_domain_policy` | `DomainPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_opensearch_domain_saml_options` | `DomainSAMLOptions` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_opensearch_vpc_endpoint` | `VPCEndpoint` | provider-generated | cloud-generated ID |  | no | high | none |
