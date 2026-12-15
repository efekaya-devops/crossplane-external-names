# healthcare (GCP)

API groups: `healthcare.gcp.m.upbound.io` (cluster-scoped), `healthcare.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_healthcare_consent_store` | `ConsentStore` | provider-generated | cloud-generated ID | no | high | none |
| `google_healthcare_dataset` | `Dataset` | provider-generated | cloud-generated ID | no | high | none |
| `google_healthcare_dataset_iam_member` | `DatasetIAMMember` | provider-generated | cloud-generated ID | no | high | none |
