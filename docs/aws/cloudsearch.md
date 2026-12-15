# cloudsearch (AWS)

API groups: `cloudsearch.aws.m.upbound.io` (cluster-scoped), `cloudsearch.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_cloudsearch_domain` | `Domain` | name | `name` | yes | low | none |
| `aws_cloudsearch_domain_service_access_policy` | `DomainServiceAccessPolicy` | provider-generated | cloud-generated ID | no | high | none |
