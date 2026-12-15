# binaryauthorization (GCP)

API groups: `binaryauthorization.gcp.upbound.io` (cluster-scoped), `binaryauthorization.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_binary_authorization_attestor` | `Attestor` | templated | `name` | `projects/{project}/attestors/{name}` | yes | low | none |
| `google_binary_authorization_policy` | `Policy` | templated | - | `projects/{project}` | no | low | none |
