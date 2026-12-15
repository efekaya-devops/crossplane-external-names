# firebaserules (GCP)

API groups: `firebaserules.gcp.m.upbound.io` (cluster-scoped), `firebaserules.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_firebaserules_release` | `Release` | templated | `name` | yes | low | none |
| `google_firebaserules_ruleset` | `Ruleset` | provider-generated | cloud-generated ID | no | high | none |
