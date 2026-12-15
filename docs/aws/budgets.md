# budgets (AWS)

API groups: `budgets.aws.m.upbound.io` (cluster-scoped), `budgets.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_budgets_budget` | `Budget` | templated | `name` | yes | low | none |
| `aws_budgets_budget_action` | `BudgetAction` | provider-generated | cloud-generated ID | no | high | none |
