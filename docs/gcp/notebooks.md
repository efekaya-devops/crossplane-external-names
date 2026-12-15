# notebooks (GCP)

API groups: `notebooks.gcp.m.upbound.io` (cluster-scoped), `notebooks.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_notebooks_environment` | `Environment` | templated | `name` | yes | low | none |
| `google_notebooks_instance` | `Instance` | templated | `name` | yes | low | none |
| `google_notebooks_instance_iam_member` | `InstanceIAMMember` | provider-generated | cloud-generated ID | no | high | none |
| `google_notebooks_runtime` | `Runtime` | templated | `name` | yes | low | none |
| `google_notebooks_runtime_iam_member` | `RuntimeIAMMember` | provider-generated | cloud-generated ID | no | high | none |
