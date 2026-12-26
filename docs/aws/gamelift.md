# gamelift (AWS)

API groups: `gamelift.aws.upbound.io` (cluster-scoped), `gamelift.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_gamelift_alias` | `Alias` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_gamelift_build` | `Build` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_gamelift_fleet` | `Fleet` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_gamelift_game_session_queue` | `GameSessionQueue` | name | `name` |  | yes | low | none |
| `aws_gamelift_script` | `Script` | provider-generated | cloud-generated ID |  | no | high | none |
