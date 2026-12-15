# notebooks (GCP)

API groups: `notebooks.gcp.upbound.io` (cluster-scoped), `notebooks.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_notebooks_environment` | `Environment` | templated | `name` | `projects/{project}/locations/{location}/environments/{name}` | yes | low | none |
| `google_notebooks_instance` | `Instance` | templated | `name` | `projects/{project}/locations/{location}/instances/{name}` | yes | low | none |
| `google_notebooks_instance_iam_member` | `InstanceIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_notebooks_runtime` | `Runtime` | templated | `name` | `projects/{project}/locations/{location}/runtimes/{name}` | yes | low | none |
| `google_notebooks_runtime_iam_member` | `RuntimeIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
