# apigee (GCP)

API groups: `apigee.gcp.upbound.io` (cluster-scoped), `apigee.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_apigee_addons_config` | `AddonsConfig` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_apigee_endpoint_attachment` | `EndpointAttachment` | templated | `endpoint_attachment_id` | `{org_id}/endpointAttachments/{name}` | yes | low | none |
| `google_apigee_env_keystore` | `EnvKeystore` | templated | `name` | `{env_id}/keystores/{name}` | yes | low | none |
| `google_apigee_env_references` | `EnvReferences` | templated | `name` | `{env_id}/references/{name}` | yes | low | none |
| `google_apigee_envgroup` | `Envgroup` | templated | `name` | `{org_id}/envgroups/{name}` | yes | low | none |
| `google_apigee_envgroup_attachment` | `EnvgroupAttachment` | custom (base: provider-generated) | - |  | no | medium | none |
| `google_apigee_environment` | `Environment` | templated | `name` | `{org_id}/environments/{name}` | yes | low | none |
| `google_apigee_environment_iam_member` | `EnvironmentIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_apigee_instance` | `Instance` | templated | `name` | `{org_id}/instances/{name}` | yes | low | none |
| `google_apigee_instance_attachment` | `InstanceAttachment` | custom (base: provider-generated) | - |  | no | medium | none |
| `google_apigee_keystores_aliases_key_cert_file` | `KeystoresAliasesKeyCertFile` | custom (base: templated) | - |  | no | medium | none |
| `google_apigee_nat_address` | `NATAddress` | templated | `name` | `{instance_id}/natAddresses/{name}` | yes | low | none |
| `google_apigee_organization` | `Organization` | custom (base: provider-generated) | - |  | no | medium | none |
| `google_apigee_sync_authorization` | `SyncAuthorization` | templated | - | `organizations/{param.name}/syncAuthorization` | no | low | none |
| `google_apigee_target_server` | `TargetServer` | templated | `name` | `{env_id}/targetservers/{name}` | yes | low | none |
