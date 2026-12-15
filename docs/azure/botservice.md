# botservice (Azure)

API groups: `botservice.azure.upbound.io` (cluster-scoped), `botservice.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_bot_channel_alexa` | `BotChannelAlexa` | templated | - | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.BotService/botServices/{bot_name}/channels/AlexaChannel` | no | low | none |
| `azurerm_bot_channel_directline` | `BotChannelDirectLine` | templated | - | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.BotService/botServices/{bot_name}/channels/DirectLineChannel` | no | low | none |
| `azurerm_bot_channel_line` | `BotChannelLine` | templated | - | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.BotService/botServices/{bot_name}/channels/LineChannel` | no | low | none |
| `azurerm_bot_channel_ms_teams` | `BotChannelMSTeams` | templated | - | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.BotService/botServices/{bot_name}/channels/MsTeamsChannel` | no | low | none |
| `azurerm_bot_channel_slack` | `BotChannelSlack` | templated | - | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.BotService/botServices/{bot_name}/channels/SlackChannel` | no | low | none |
| `azurerm_bot_channel_sms` | `BotChannelSMS` | templated | - | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.BotService/botServices/{bot_name}/channels/SmsChannel` | no | low | none |
| `azurerm_bot_channel_web_chat` | `BotChannelWebChat` | templated | - | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.BotService/botServices/{bot_name}/channels/WebChatChannel` | no | low | none |
| `azurerm_bot_channels_registration` | `BotChannelsRegistration` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_bot_connection` | `BotConnection` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.BotService/botServices/{bot_name}/connections/{name}` | yes | low | none |
| `azurerm_bot_web_app` | `BotWebApp` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.BotService/botServices/{name}` | yes | low | none |
