# datalossprevention (GCP)

API groups: `datalossprevention.gcp.upbound.io` (cluster-scoped), `datalossprevention.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_data_loss_prevention_deidentify_template` | `DeidentifyTemplate` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_data_loss_prevention_inspect_template` | `InspectTemplate` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_data_loss_prevention_job_trigger` | `JobTrigger` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_data_loss_prevention_stored_info_type` | `StoredInfoType` | provider-generated | cloud-generated ID |  | no | high | none |
