# altai

altai is an open dataset of Crossplane identity rules, generated from the
upstream [upjet](https://github.com/crossplane/upjet) provider source trees.

For every Terraform resource type that an upjet provider knows how to give an
external name to, altai records *how* the external name relates to the
resource's cloud ID — so tools (and humans) can tell which resources can be
pinned to a name alone, and which ones wedge when the name is lost.

Each provider gets one JSON document (`data/azure.json`, `data/aws.json`,
`data/gcp.json`): an array of records sorted by Terraform type. The record
shape is described by [`schema/record.schema.json`](schema/record.schema.json).

## How to run

The generator needs the upstream provider trees in `.upstream/` (read-only;
git-ignored). Put `provider-upjet-azure`, `provider-upjet-aws` and
`provider-upjet-gcp` there, then:

```sh
go run -ldflags=-linkmode=external . -upstream .upstream -out data
```

Flags:

- `-upstream` — directory containing the `provider-upjet-*` trees (default `.upstream`)
- `-out` — output directory (default `data`)
- `-versions` — provider versions as `key=value` pairs (default
  `azure=v3.0.0,aws=v2.10.0,gcp=v3.2.0`)

The run prints, per provider, the entry count and the count per identity
class. Build and test:

```sh
go vet ./... && go test -ldflags=-linkmode=external ./...
```

Tests skip automatically when `.upstream` is absent.

## Identity classes

Every record has an `identity` — one of six classes, in plain words:

- **name** — the external name *is* the resource's name in the cloud
  (e.g. `aws_iam_role`). Losing the name loses the resource reference, but
  names are usually unique enough to find it again. Low wedge risk.
- **templated** — the cloud ID is a template over the name plus a few
  configuration values (subscription, resource group, project, parameters).
  The template is recorded in `idTemplate` with `{placeholder}` tokens, and
  the Azure ARM type in `cloudResourceType`. Low wedge risk.
- **parameter** — the external name is a Terraform *parameter* value (e.g.
  the S3 bucket name passed as `forProvider.bucket`). Recoverable from the
  manifest. Low wedge risk.
- **provider-generated** — the cloud assigns the ID; the provider just
  records it (e.g. `aws_instance`). If the provider loses it, the resource
  wedges and must be looked up in the cloud. High wedge risk.
- **computed** — the ID is computed by a framework resource hook
  (`FrameworkResourceWithComputedIdentifier`). Medium wedge risk.
- **custom** — anything else: provider-local helper functions that mutate
  the config before returning it, anonymous functions, or struct literals.
  `upstreamFunc` and `upstreamArgs` preserve the original source so the
  rule can still be inspected. Medium wedge risk.

Other fields worth knowing:

- `pinnable` — true when the external name alone can locate the resource.
- `tested` — false when the entry only appears in the provider's
  `externalnamenottested.go` (upstream has no reconciliation test for it).
- `cluster` / `namespaced` — the generated Crossplane kind for the Terraform
  type, with API group and versions; omitted when the provider has no kind
  for that scope (or no kind at all).

## Attribution

Generated from [crossplane-contrib](https://github.com/crossplane-contrib)
`provider-upjet-azure`, `provider-upjet-aws` and `provider-upjet-gcp`
(Apache-2.0). altai itself is Apache-2.0 — see [LICENSE](LICENSE).