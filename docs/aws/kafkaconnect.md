# kafkaconnect (AWS)

API groups: `kafkaconnect.aws.upbound.io` (cluster-scoped), `kafkaconnect.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_mskconnect_connector` | `Connector` | custom (base: templated) | - |  | no | medium | none |
| `aws_mskconnect_custom_plugin` | `CustomPlugin` | custom (base: templated) | - |  | no | medium | none |
| `aws_mskconnect_worker_configuration` | `WorkerConfiguration` | custom (base: templated) | - |  | no | medium | none |
