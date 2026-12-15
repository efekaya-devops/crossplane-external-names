# elasticsearch (AWS)

API groups: `elasticsearch.aws.m.upbound.io` (cluster-scoped), `elasticsearch.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_elasticsearch_domain` | `Domain` | templated | `domain_name` | yes | low | none |
| `aws_elasticsearch_domain_policy` | `DomainPolicy` | provider-generated | cloud-generated ID | no | high | none |
| `aws_elasticsearch_domain_saml_options` | `DomainSAMLOptions` | parameter | `domain_name` | yes | low | none |
