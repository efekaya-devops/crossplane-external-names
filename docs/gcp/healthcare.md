# healthcare (GCP)

API groups: `healthcare.gcp.upbound.io` (cluster-scoped), `healthcare.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_healthcare_consent_store` | `ConsentStore` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_healthcare_dataset` | `Dataset` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_healthcare_dataset_iam_member` | `DatasetIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
