# lexmodels (AWS)

API groups: `lexmodels.aws.upbound.io` (cluster-scoped), `lexmodels.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_lex_bot` | `Bot` | name | `name` |  | yes | low | none |
| `aws_lex_bot_alias` | `BotAlias` | custom (base: parameter) | `name` | `{bot_name}:{name}` | yes | medium | none |
| `aws_lex_intent` | `Intent` | name | `name` |  | yes | low | none |
| `aws_lex_slot_type` | `SlotType` | name | `name` |  | yes | low | none |
