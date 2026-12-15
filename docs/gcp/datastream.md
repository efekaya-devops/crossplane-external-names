# datastream (GCP)

API groups: `datastream.gcp.m.upbound.io` (cluster-scoped), `datastream.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_datastream_connection_profile` | `ConnectionProfile` | templated | `connection_profile_id` | yes | low | none |
| `google_datastream_private_connection` | `PrivateConnection` | templated | `private_connection_id` | yes | low | none |
| `google_datastream_stream` | `Stream` | templated | `stream_id` | yes | low | none |
