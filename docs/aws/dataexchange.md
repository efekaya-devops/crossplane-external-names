# dataexchange (AWS)

API groups: `dataexchange.aws.upbound.io` (cluster-scoped), `dataexchange.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_dataexchange_data_set` | `DataSet` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_dataexchange_revision` | `Revision` | provider-generated | cloud-generated ID |  | no | high | none |
