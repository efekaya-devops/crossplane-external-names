# gemini (GCP)

API groups: `gemini.gcp.m.upbound.io` (cluster-scoped), `gemini.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_gemini_code_repository_index` | `CodeRepositoryIndex` | templated | `code_repository_index_id` | yes | low | none |
| `google_gemini_code_tools_setting` | `CodeToolsSetting` | templated | `code_tools_setting_id` | yes | low | none |
| `google_gemini_data_sharing_with_google_setting` | `DataSharingWithGoogleSetting` | templated | `data_sharing_with_google_setting_id` | yes | low | none |
| `google_gemini_gemini_gcp_enablement_setting` | `GeminiGCPEnablementSetting` | templated | `gemini_gcp_enablement_setting_id` | yes | low | none |
| `google_gemini_logging_setting` | `LoggingSetting` | templated | `logging_setting_id` | yes | low | none |
| `google_gemini_release_channel_setting` | `ReleaseChannelSetting` | templated | `release_channel_setting_id` | yes | low | none |
| `google_gemini_repository_group` | `RepositoryGroup` | templated | `repository_group_id` | yes | low | none |
