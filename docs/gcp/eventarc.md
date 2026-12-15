# eventarc (GCP)

API groups: `eventarc.gcp.m.upbound.io` (cluster-scoped), `eventarc.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_eventarc_channel` | `Channel` | templated | `name` | yes | low | none |
| `google_eventarc_google_channel_config` | `GoogleChannelConfig` | templated | `name` | no | low | none |
| `google_eventarc_trigger` | `Trigger` | templated | `name` | yes | low | none |
