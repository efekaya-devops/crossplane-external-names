# certificatemanager (GCP)

API groups: `certificatemanager.gcp.m.upbound.io` (cluster-scoped), `certificatemanager.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_certificate_manager_certificate` | `Certificate` | templated | `name` | yes | low | none |
| `google_certificate_manager_certificate_map` | `CertificateMap` | templated | `name` | yes | low | none |
| `google_certificate_manager_certificate_map_entry` | `CertificateMapEntry` | templated | `name` | yes | low | none |
| `google_certificate_manager_dns_authorization` | `DNSAuthorization` | templated | `name` | yes | low | none |
| `google_certificate_manager_trust_config` | `TrustConfig` | templated | `name` | yes | low | none |
