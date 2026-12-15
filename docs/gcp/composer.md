# composer (GCP)

API groups: `composer.gcp.upbound.io` (cluster-scoped), `composer.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_composer_environment` | `Environment` | templated | `name` | `projects/{project}/locations/{region}/environments/{name}` | yes | low | none |
