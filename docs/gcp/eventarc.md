# eventarc (GCP)

API groups: `eventarc.gcp.upbound.io` (cluster-scoped), `eventarc.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_eventarc_channel` | `Channel` | templated | `name` | `projects/{project}/locations/{location}/channels/{name}` | yes | low | none |
| `google_eventarc_google_channel_config` | `GoogleChannelConfig` | templated | `name` | `projects/{project}/locations/{location}/googleChannelConfig` | no | low | none |
| `google_eventarc_trigger` | `Trigger` | templated | `name` | `projects/{project}/locations/{location}/triggers/{name}` | yes | low | none |
