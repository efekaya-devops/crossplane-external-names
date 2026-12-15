# vertexai (GCP)

API groups: `vertexai.gcp.upbound.io` (cluster-scoped), `vertexai.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_vertex_ai_dataset` | `Dataset` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_vertex_ai_featurestore` | `Featurestore` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_vertex_ai_featurestore_entitytype` | `FeaturestoreEntitytype` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_vertex_ai_reasoning_engine` | `ReasoningEngine` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_vertex_ai_reasoning_engine_iam_binding` | `ReasoningEngineIAMBinding` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_vertex_ai_reasoning_engine_iam_member` | `ReasoningEngineIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_vertex_ai_reasoning_engine_iam_policy` | `ReasoningEngineIAMPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_vertex_ai_tensorboard` | `Tensorboard` | templated | `display_name` | `projects/{project}/locations/{region}/tensorboards/{name}` | yes | low | none |
