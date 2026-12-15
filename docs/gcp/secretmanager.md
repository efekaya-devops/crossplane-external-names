# secretmanager (GCP)

API groups: `secretmanager.gcp.m.upbound.io` (cluster-scoped), `secretmanager.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_secret_manager_secret` | `Secret` | templated | `secret_id` | yes | low | none |
| `google_secret_manager_secret_iam_member` | `SecretIAMMember` | provider-generated | cloud-generated ID | no | high | [gcp#934](https://github.com/crossplane-contrib/provider-upjet-gcp/issues/934) closed; [gcp#936](https://github.com/crossplane-contrib/provider-upjet-gcp/issues/936) open |
| `google_secret_manager_secret_version` | `SecretVersion` | provider-generated | cloud-generated ID | no | high | none |
