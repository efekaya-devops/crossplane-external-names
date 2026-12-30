# crossplane-external-names

crossplane-external-names is an open dataset of Crossplane identity rules,
generated from the upstream [upjet](https://github.com/crossplane/upjet)
provider source trees.

For every Terraform resource type that an upjet provider knows how to give an
external name to, crossplane-external-names records how the external name
relates to the resource's cloud ID, so tools (and humans) can tell which
resources can be pinned to a name alone, and which ones wedge when the name
is lost.

Each provider gets one JSON document (`data/azure.json`, `data/aws.json`,
`data/gcp.json`): an array of records sorted by Terraform type. The record
shape is described by [`schema/record.schema.json`](schema/record.schema.json).
[`docs/README.md`](docs/README.md) renders the same data as markdown tables,
one file per API group.

![Terminal demo: look up the identity rule of a storage account and of a function app in the Altai dataset, then count the records by wedge risk.](docs/img/altai.gif)

## Use the data

The JSON files are plain data. Fetch one directly, for example:

```sh
curl -sO https://raw.githubusercontent.com/efekaya-devops/crossplane-external-names/main/data/azure.json
```

or clone the repository and read `data/`. The MCP server
[crossplane-identity-mcp](https://github.com/efekaya-devops/crossplane-identity-mcp)
embeds a copy of this data.

## Data source and version

Read statically from the Go source of provider-upjet-azure, provider-upjet-aws
and provider-upjet-gcp, with no cloud or cluster access. The provider versions
are in [`VERSIONS`](VERSIONS), the record counts in
[`docs/README.md`](docs/README.md). A weekly check opens a pull request when a
provider has a new release. The
`knownIssues` links come from a hand-maintained file,
`testdata/known-issues.json`. Expect gaps and some wrong rows: the generator
reads source code and does not run the providers, and the open points below
list the known cases. Please open an issue for any record you find wrong.

## How to run

```sh
./update.sh          # regenerate for the versions in VERSIONS
./update.sh latest   # move VERSIONS to the newest releases first
```

The script fetches the provider sources into `.upstream/` (git-ignored) and
runs the generator:

```sh
go run . -upstream .upstream -out data -markdown docs
```

Flags:

- `-upstream`: directory containing the `provider-upjet-*` trees (default `.upstream`)
- `-out`: output directory (default `data`)
- `-versions`: provider versions as comma-separated `key=value` pairs (default:
  the `VERSIONS` file)
- `-known-issues`: path to a JSON file mapping Terraform types to known
  upstream issues (default `testdata/known-issues.json`; a missing file means
  no known issues)
- `-markdown`: output directory for markdown tables, off by default
  (e.g. `-markdown docs` writes `docs/<provider>/<group>.md`)

The run prints, per provider, the entry count and the count per identity
class. Build and test:

```sh
go vet ./... && go test ./...
```

Tests skip automatically when `.upstream` is absent.

## Identity classes

Every record has an `identity`, one of six classes:

- **name**: the external name is the resource's name in the cloud
  (e.g. `aws_iam_role`). Losing the name loses the resource reference, but
  names are usually unique enough to find it again. Low wedge risk.
- **templated**: the cloud ID is a template over the name plus a few
  configuration values (subscription, resource group, project, parameters).
  The template is recorded in `idTemplate` with `{placeholder}` tokens, and
  the Azure ARM type in `cloudResourceType`. Low wedge risk.
- **parameter**: the external name is a Terraform parameter value (e.g.
  the S3 bucket name passed as `forProvider.bucket`). Recoverable from the
  manifest. Low wedge risk.
- **provider-generated**: the cloud assigns the ID; the provider
  records it (e.g. `aws_instance`). If the provider loses it, the resource
  wedges and must be looked up in the cloud. High wedge risk.
- **computed**: the ID is computed by a framework resource hook
  (`FrameworkResourceWithComputedIdentifier`). Medium wedge risk.
- **custom**: the provider wraps one of the above in its own code:
  provider-local helper functions that mutate the config before returning
  it, anonymous functions, or struct literals. `baseClass` is the underlying
  class, `overrides` lists the `ExternalName` fields the provider reassigns,
  and `upstreamFunc` / `upstreamArgs` preserve the original source so the
  rule can still be inspected. The ID may be rebuilt from other fields.
  Medium wedge risk.

Other fields:

- `externalNameFrom`: how the provider reads the external name from a Terraform
  state. `id` is the `id` attribute; `template` is the `{name}` part of
  `idTemplate`; `id:last:N` the last N `/`-separated parts of the ID;
  `id:trim:P` the ID without prefix P; `attributes:a,b` those attributes joined
  with `/`, empty ones left out. Empty when this dataset does not know.
- `observeFields`: the `spec.forProvider` fields that identify an existing
  resource next to its external name, with the Terraform attribute behind each.
  This is what an `Observe`-only resource needs.
- `pinnable`: true when setting the annotation before create takes effect as
  the cloud name. Always false for `custom` records (not analysed per record)
  and for templates that do not use the external name.
- `overrides`: `ExternalName` fields reassigned by the provider-local helper
  behind the map entry, or by a group configurator (`config/cluster/...`).
  `overriddenIn` is set only for the configurator case: file and line of the
  `AddResourceConfigurator` call, which runs after the map entry.
- `templateProblems`: fields the ID template reads but upstream cannot resolve.
- `knownIssues`: links to upstream GitHub issues about the external name,
  with their state at the time of writing.
- `cluster` / `namespaced`: the generated Crossplane kind for the Terraform
  type, with API group and versions; omitted when the provider has no kind
  for that scope (or no kind at all).

## Open points

- `{name}` in `idTemplate` is the external name, except in a few templates
  that use a parameter literally called `name` (e.g. `google_apigee_sync_authorization`,
  `aws_s3_bucket_inventory`); `upstreamArgs` has the original text.
- Upstream template mistakes are rendered as written, not fixed: two GCP templates
  read the legacy `.terraformProviderConfig.project`, which upstream renders as
  `<no value>`. Such records have `templateProblems`.
- A literal fallback in a template (`or <field> "/"`) is not shown in
  `idTemplate`; `upstreamArgs` has it. The `ToLower` pipe in
  `aws_networkfirewall_rule_group` is kept (`{type | ToLower}`).
- `custom` records only get an `idTemplate` when the helper takes literal
  arguments (`FormattedIdentifier*`, `TemplatedStringAs*`); for other helpers
  it is empty even when the base class is `templated`.
- `baseClass` follows the first `config.*` constructor in the helper, so
  `frameworkParameterAsIdentifier` reads as `provider-generated` although the
  external name is a parameter.
- Azure `cloudResourceType` is empty where the ID template starts from a parent ID or the ID is provider-generated; filling it would need an external mapping, which this dataset does not use.

## Attribution

Generated from [crossplane-contrib](https://github.com/crossplane-contrib)
`provider-upjet-azure`, `provider-upjet-aws` and `provider-upjet-gcp`
(Apache-2.0). crossplane-external-names itself is Apache-2.0. See
[LICENSE](LICENSE) and [NOTICE](NOTICE).