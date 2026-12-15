# crossplane-external-names

This dataset describes how each Crossplane managed resource derives its
cloud identity, read statically from the upstream upjet provider source.
Each provider has a table of every record and its identity class.

- [Azure](azure/README.md) — provider-upjet-azure v3.0.0, 766 records
- [AWS](aws/README.md) — provider-upjet-aws v2.10.0, 1083 records
- [GCP](gcp/README.md) — provider-upjet-gcp v3.2.0, 443 records

## Identity classes

- **name**: the external name *is* the resource's name in the cloud.
  Losing the name loses the resource reference, but names are usually
  unique enough to find it again. Low wedge risk.
- **templated**: the cloud ID is a template over the name plus a few
  configuration values (subscription, resource group, project,
  parameters). The template is recorded in `idTemplate` with
  `{placeholder}` tokens, and the Azure ARM type in
  `cloudResourceType`. Low wedge risk.
- **parameter**: the external name is a Terraform *parameter* value.
  Recoverable from the manifest. Low wedge risk.
- **provider-generated**: the cloud assigns the ID; the provider just
  records it. If the provider loses it, the resource wedges and must be
  looked up in the cloud. High wedge risk.
- **computed**: the ID is computed by a framework resource hook.
  Medium wedge risk.
- **custom**: the provider wraps one of the above in its own code;
  `baseClass` is the underlying class, and the ID may be rebuilt from
  other fields. Medium wedge risk.

## How to read the tables

**Identity** is the class from the list above; `custom` records also
carry the underlying `baseClass`.

**External-name is** says what the annotation value is: the resource
name, a parameter, or the cloud-generated ID. A dash means no single
field: the provider builds the ID in its own code or from several fields.

**ID template** is the cloud ID as the provider builds it. `{name}` is the
external name (see the [open points](../README.md#open-points) for
parameters that are literally called `name`); other `{x}` tokens are
resource parameters, and `{subscriptionId}`, `{project}`, `{region}`,
`{partition}` and `{accountId}` come from the provider configuration.
Empty when the ID is not built from a template.

**Pinnable** means the annotation can be set before create and takes
effect as the cloud name. It is always `no` for `custom` records.

**Wedge risk** is how badly a lost external-name annotation hurts.

**Known issues** links to upstream GitHub issues with their state at
the time of writing.

## Source

Generated from crossplane-contrib provider-upjet-azure v3.0.0,
provider-upjet-aws v2.10.0 and provider-upjet-gcp v3.2.0 (Apache-2.0). The
dataset itself is Apache-2.0 — see [LICENSE](../LICENSE).
