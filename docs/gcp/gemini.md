# gemini (GCP)

API groups: `gemini.gcp.upbound.io` (cluster-scoped), `gemini.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_gemini_code_repository_index` | `CodeRepositoryIndex` | templated | `code_repository_index_id` | `projects/{project}/locations/{location}/codeRepositoryIndexes/{name}` | yes | low | none |
| `google_gemini_code_tools_setting` | `CodeToolsSetting` | templated | `code_tools_setting_id` | `projects/{project}/locations/{location}/codeToolsSettings/{name}` | yes | low | none |
| `google_gemini_data_sharing_with_google_setting` | `DataSharingWithGoogleSetting` | templated | `data_sharing_with_google_setting_id` | `projects/{project}/locations/{location}/dataSharingWithGoogleSettings/{name}` | yes | low | none |
| `google_gemini_gemini_gcp_enablement_setting` | `GeminiGCPEnablementSetting` | templated | `gemini_gcp_enablement_setting_id` | `projects/{project}/locations/{location}/geminiGcpEnablementSettings/{name}` | yes | low | none |
| `google_gemini_logging_setting` | `LoggingSetting` | templated | `logging_setting_id` | `projects/{project}/locations/{location}/loggingSettings/{name}` | yes | low | none |
| `google_gemini_release_channel_setting` | `ReleaseChannelSetting` | templated | `release_channel_setting_id` | `projects/{project}/locations/{location}/releaseChannelSettings/{name}` | yes | low | none |
| `google_gemini_repository_group` | `RepositoryGroup` | templated | `repository_group_id` | `projects/{project}/locations/{location}/codeRepositoryIndexes/{code_repository_index}/repositoryGroups/{name}` | yes | low | none |
