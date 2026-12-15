# cloudquotas (GCP)

API groups: `cloudquotas.gcp.upbound.io` (cluster-scoped), `cloudquotas.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_cloud_quotas_quota_preference` | `QuotaPreference` | templated | `name` | `{parent}/locations/global/quotaPreferences/{name}` | yes | low | none |
