# datastream (GCP)

API groups: `datastream.gcp.upbound.io` (cluster-scoped), `datastream.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_datastream_connection_profile` | `ConnectionProfile` | templated | `connection_profile_id` | `projects/{project}/locations/{location}/connectionProfiles/{name}` | yes | low | none |
| `google_datastream_private_connection` | `PrivateConnection` | templated | `private_connection_id` | `projects/{project}/locations/{location}/privateConnections/{name}` | yes | low | none |
| `google_datastream_stream` | `Stream` | templated | `stream_id` | `projects/{project}/locations/{location}/streams/{name}` | yes | low | none |
