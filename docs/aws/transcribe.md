# transcribe (AWS)

API groups: `transcribe.aws.m.upbound.io` (cluster-scoped), `transcribe.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_transcribe_language_model` | `LanguageModel` | parameter | `model_name` | yes | low | none |
| `aws_transcribe_vocabulary` | `Vocabulary` | parameter | `vocabulary_name` | yes | low | none |
| `aws_transcribe_vocabulary_filter` | `VocabularyFilter` | parameter | `vocabulary_filter_name` | yes | low | none |
