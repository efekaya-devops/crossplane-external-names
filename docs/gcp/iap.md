# iap (GCP)

API groups: `iap.gcp.m.upbound.io` (cluster-scoped), `iap.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_iap_app_engine_service_iam_member` | `AppEngineServiceIAMMember` | provider-generated | cloud-generated ID | no | high | none |
| `google_iap_app_engine_version_iam_member` | `AppEngineVersionIAMMember` | provider-generated | cloud-generated ID | no | high | none |
| `google_iap_tunnel_iam_member` | `TunnelIAMMember` | templated | - | no | low | none |
| `google_iap_web_backend_service_iam_member` | `WebBackendServiceIAMMember` | provider-generated | cloud-generated ID | no | high | none |
| `google_iap_web_iam_member` | `WebIAMMember` | provider-generated | cloud-generated ID | no | high | none |
| `google_iap_web_type_app_engine_iam_member` | `WebTypeAppEngineIAMMember` | provider-generated | cloud-generated ID | no | high | none |
| `google_iap_web_type_compute_iam_member` | `WebTypeComputeIAMMember` | provider-generated | cloud-generated ID | no | high | none |
