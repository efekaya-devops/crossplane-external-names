# accessanalyzer (AWS)

API groups: `accessanalyzer.aws.upbound.io` (cluster-scoped), `accessanalyzer.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_accessanalyzer_analyzer` | `Analyzer` | parameter | `analyzer_name` |  | yes | low | none |
| `aws_accessanalyzer_archive_rule` | `ArchiveRule` | templated | `rule_name` | `{analyzer_name}/{name}` | yes | low | none |
