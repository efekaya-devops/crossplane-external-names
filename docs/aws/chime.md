# chime (AWS)

API groups: `chime.aws.upbound.io` (cluster-scoped), `chime.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_chime_voice_connector` | `VoiceConnector` | name | `name` |  | yes | low | none |
| `aws_chime_voice_connector_group` | `VoiceConnectorGroup` | name | `name` |  | yes | low | none |
| `aws_chime_voice_connector_logging` | `VoiceConnectorLogging` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_chime_voice_connector_origination` | `VoiceConnectorOrigination` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_chime_voice_connector_streaming` | `VoiceConnectorStreaming` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_chime_voice_connector_termination` | `VoiceConnectorTermination` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_chime_voice_connector_termination_credentials` | `VoiceConnectorTerminationCredentials` | provider-generated | cloud-generated ID |  | no | high | none |
