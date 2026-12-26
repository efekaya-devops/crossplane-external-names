# budgets (AWS)

API groups: `budgets.aws.upbound.io` (cluster-scoped), `budgets.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_budgets_budget` | `Budget` | templated | `name` | `{accountId}:{name}` | yes | low | none |
| `aws_budgets_budget_action` | `BudgetAction` | provider-generated | cloud-generated ID |  | no | high | none |
