# botservice (Azure)

API groups: `botservice.azure.m.upbound.io` (cluster-scoped), `botservice.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_bot_channel_alexa` | `BotChannelAlexa` | templated | - | no | low | none |
| `azurerm_bot_channel_directline` | `BotChannelDirectLine` | templated | - | no | low | none |
| `azurerm_bot_channel_line` | `BotChannelLine` | templated | - | no | low | none |
| `azurerm_bot_channel_ms_teams` | `BotChannelMSTeams` | templated | - | no | low | none |
| `azurerm_bot_channel_slack` | `BotChannelSlack` | templated | - | no | low | none |
| `azurerm_bot_channel_sms` | `BotChannelSMS` | templated | - | no | low | none |
| `azurerm_bot_channel_web_chat` | `BotChannelWebChat` | templated | - | no | low | none |
| `azurerm_bot_channels_registration` | `BotChannelsRegistration` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_bot_connection` | `BotConnection` | templated | `name` | yes | low | none |
| `azurerm_bot_web_app` | `BotWebApp` | templated | `name` | yes | low | none |
