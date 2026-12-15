# apigee (GCP)

API groups: `apigee.gcp.m.upbound.io` (cluster-scoped), `apigee.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_apigee_addons_config` | `AddonsConfig` | provider-generated | cloud-generated ID | no | high | none |
| `google_apigee_endpoint_attachment` | `EndpointAttachment` | templated | `endpoint_attachment_id` | yes | low | none |
| `google_apigee_env_keystore` | `EnvKeystore` | templated | `name` | yes | low | none |
| `google_apigee_env_references` | `EnvReferences` | templated | `name` | yes | low | none |
| `google_apigee_envgroup` | `Envgroup` | templated | `name` | yes | low | none |
| `google_apigee_envgroup_attachment` | `EnvgroupAttachment` | custom (base: provider-generated) | - | no | medium | none |
| `google_apigee_environment` | `Environment` | templated | `name` | yes | low | none |
| `google_apigee_environment_iam_member` | `EnvironmentIAMMember` | provider-generated | cloud-generated ID | no | high | none |
| `google_apigee_instance` | `Instance` | templated | `name` | yes | low | none |
| `google_apigee_instance_attachment` | `InstanceAttachment` | custom (base: provider-generated) | - | no | medium | none |
| `google_apigee_keystores_aliases_key_cert_file` | `KeystoresAliasesKeyCertFile` | custom (base: templated) | - | no | medium | none |
| `google_apigee_nat_address` | `NATAddress` | templated | `name` | yes | low | none |
| `google_apigee_organization` | `Organization` | custom (base: provider-generated) | - | no | medium | none |
| `google_apigee_sync_authorization` | `SyncAuthorization` | templated | - | no | low | none |
| `google_apigee_target_server` | `TargetServer` | templated | `name` | yes | low | none |
