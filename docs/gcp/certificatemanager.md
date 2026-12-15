# certificatemanager (GCP)

API groups: `certificatemanager.gcp.upbound.io` (cluster-scoped), `certificatemanager.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_certificate_manager_certificate` | `Certificate` | templated | `name` | `projects/{project}/locations/{location}/certificates/{name}` | yes | low | none |
| `google_certificate_manager_certificate_map` | `CertificateMap` | templated | `name` | `projects/{project}/locations/global/certificateMaps/{name}` | yes | low | none |
| `google_certificate_manager_certificate_map_entry` | `CertificateMapEntry` | templated | `name` | `projects/{project}/locations/global/certificateMaps/{map}/certificateMapEntries/{name}` | yes | low | none |
| `google_certificate_manager_dns_authorization` | `DNSAuthorization` | templated | `name` | `projects/{project}/locations/{location}/dnsAuthorizations/{name}` | yes | low | none |
| `google_certificate_manager_trust_config` | `TrustConfig` | templated | `name` | `projects/{project}/locations/{location}/trustConfigs/{name}` | yes | low | none |
