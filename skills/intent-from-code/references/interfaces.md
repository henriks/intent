# Discover and specify external interfaces

An independent replacement needs exact external contracts as well as behavioral
intent. Prefer machine-readable contracts where the interface fits an established
format. Existing definitions are evidence to check, not automatically complete or
authoritative. Missing definitions are a discovery task, not a reason to omit the
interface or ask the user to supply all its mechanics.

## Infer a contract when no solid definition exists

1. **Find the actual boundaries.** Identify commands, routes, message handlers,
   exported operations, public files, and outbound integrations. Follow framework
   registration, configuration, and callers so aliases, defaults, and less obvious
   entry points are included. Do not expose internal endpoints merely because
   they appear in a generated handler inventory.
2. **Trace input to output.** Inspect parsing, validation, normalization, auth checks,
   serialization, error translation, and relevant client expectations. Separate
   internal model fields from values callers can actually send or receive.
   Record the operation's distinctions in the
   [compatibility matrix](coverage.md#compatibility-matrix) before drafting it.
3. **Collect examples and contrary evidence.** Inspect tests, fixtures, documentation,
   clients, and controlled runs. Include missing fields, nulls, invalid types,
   unknown properties, boundary values, errors, and different roles where relevant.
   An example demonstrates one accepted or emitted shape, not all allowed shapes.
4. **Draft the supported shape and behavior.** Apply the relevance gate before
   making fields, parser quirks, formatting, or diagnostic precision binding.
   Identify the public contract, security/data dependency, consumer, or user Decision
   behind each consequential constraint. Source observation alone is insufficient.
   Keep inferred constraints and
   material unknowns in the discovery record and interview. Do not infer that a
   field is required because it appears in every sample, that observed strings
   exhaust an enum, or that unseen properties must be rejected.
5. **Resolve consequential uncertainty with the user.** For example: the server
   ignores extra input fields but the existing schema rejects them; which contract
   should the replacement preserve? Bring findings and concrete alternatives,
   rather than asking the user to reverse-engineer handlers. Clear facts can be
   drafted within an established relevant contract without seeking approval for each field.
6. **Reconcile the complete boundary.** Include success and failure behavior,
   authentication and authorization expectations, omitted versus null values,
   defaults, normalization, ordering, pagination, versions, and compatibility
   requirements. Record intended deviations from the observed application.

For a remote dependency whose implementation is unavailable, specify what this
application sends, accepts, and relies upon. Leave unsupported guarantees as
Assumptions or open questions. Do not invent the provider's behavior.

## Choose a suitable representation

| Interface | Useful representation |
| --- | --- |
| HTTP API | OpenAPI, including operations, parameters, bodies, responses, and security schemes |
| JSON request, response, event payload, or public file | JSON Schema, including standalone shapes shared between operations |
| Event-driven interface | AsyncAPI where useful, with payload schemas and the relevant protocol bindings |
| Existing RPC or query protocol | Its native interface definition, such as a protobuf service definition or GraphQL schema |
| CLI or UI workflow | Precise behavioral requirements; use schemas for structured data they consume or emit when helpful |

Prefer existing supported formats and toolchains. Declare the document version
or schema dialect explicitly and preserve its semantics; do not incidentally
migrate an API's contract version. Check the corresponding official specification
when a dialect or format detail matters.

Do not force every interface into OpenAPI or JSON Schema. A payload schema alone
does not define command grammar, stdout framing, HTTP status selection, message
delivery, state transitions, or permissions. Keep those obligations in the relevant
Requirements and capability actions, and point to the structural contract.

## Define each schema's role and validation entrypoint

For every native or inline schema, state what it describes: accepted requests,
emitted responses, issued credentials, accepted credentials, persisted records,
or another explicit boundary. Identify the operation and relevant configuration
or version. Define separate shapes when their constraints differ; reuse shared
definitions without conflating their acceptance rules. Issuing a value in one
canonical form does not prove that other forms are rejected on input.

Distinguish records that must remain representable during migration from records
that permit successful authentication. Do not tighten a compatibility schema
merely to encode authentication validity. Keep state-dependent validity and
authorization rules in the governing behavioral specification when a structural
schema cannot express them.

Every schema must identify an explicit validation entrypoint: its document root
when directly applicable, or the exact named definition, JSON Pointer, or native
format location a consumer must select. For a definition library, identify the
required named definitions and map each consumer to the applicable definition.
A library containing definitions must not be presented as a complete operation
validator. A root that imposes no constraints does not validate a request merely
because its definitions are valid. Link the native file normally and put native
pointers in prose, as described below.

In the governing Requirement, state which checks the selected entrypoint covers
and which behavioral conditions remain outside it. When example-conformance
checks are available, run them against the actual entrypoint for that role,
including examples that should be rejected. Meta-validating a schema library
does not establish payload conformance or authentication validity.

## Keep one authoritative contract

Use a native file when a contract is substantial, shared, or consumed by other
tools. Reuse the repository's established contract location, or use a directory
such as `specs/contracts/`. JSON Schema files named `*.schema.json`,
`*.schema.yaml`, or `*.schema.yml` are recognized by the current Intent validator.
OpenAPI documents keep their own native form, such as `openapi.yaml`.

A small schema local to one requirement can instead live in a closed fence labelled
`json-schema` or `yaml-schema`. For example, this illustrative JSON request shape
requires a name; that constraint must come from evidence or a user decision in a
real specification:

```json-schema
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "type": "object",
  "properties": {"name": {"type": "string"}},
  "required": ["name"]
}
```

Do not duplicate the same authoritative schema in a native file and a block.
Use format-supported references for shared shapes and retain the local dependency
files needed to understand the contract without the original source tree.

The governing Requirement identifies the operation, applicable request/response
or message, and the contract's role. Link to a native contract as an ordinary file,
for example `[Request shape](../contracts/create.schema.json)` from a requirement
in `specs/requirements/`. Name an OpenAPI
`operationId` or a JSON Pointer in prose when useful. Do not append JSON Pointer
fragments to non-Markdown file links: the current graph link checker interprets
fragments as Markdown section references. Native schema `$ref` pointers still use
their format's normal syntax.

Native contracts have no Intent front matter and are not extra entity types.
Before revising a shared contract, use `intent backlinks --file PATH` when useful
to find specification references to that file. Pass its filesystem path relative
to the working directory or an absolute path. This does not find application
`$ref` dependencies inside other contracts.
Avoid putting ordinary non-entity Markdown documentation inside the entity root.
Keep implementation evidence and unresolved interpretations in the discovery
record; ensure the accepted contract stands on its own.

## Review constraints, not just field names

Check required versus optional and omitted versus null separately. Make bounds,
units, precision, encodings, discriminated alternatives, and unknown-property
behavior explicit when they affect compatibility. Avoid tightening permissive
behavior merely to make a tidy schema. Keep one canonical definition for shared
data instead of independently transcribing it into several contracts.

JSON Schema's `default` is an annotation; meta-schema validity does not establish
that defaults will be inserted. Keyword and `format` behavior depends on dialect
and validator configuration. State application defaults and normalization in the
behavioral requirements. Likewise, document cross-resource and temporal invariants
as Requirements; schema shape alone does not establish them.

## Check the contracts as part of the specification

Run `intent validate` after coherent edits when the utility is available. It checks
recognized native JSON Schema files under the root and matching files linked by
entities, plus `json-schema` and `yaml-schema` blocks in entity bodies. Ordinary
`json` or `yaml` example blocks are not treated as schemas. Inspect coverage and
findings; an older v2 executable may not include contract checking yet.

The bundled check uses the supported JSON Schema meta-schema. It reports declared
or defaulted dialects, source locations, and JSON Pointers for keyword violations.
It does not validate example payloads, resolve application `$ref` targets, prove
behavioral correctness, or validate whole OpenAPI/AsyncAPI documents. Do not label
one of those documents as a JSON Schema to obtain a misleading pass.

Use the project's format-specific validators or example-conformance checks when
available and useful. Check referenced contract dependencies and representative
valid and invalid examples; report unavailable checks honestly. Do not make a new
tooling stack a prerequisite for the interview, weaken contracts to silence a
validator, or present structural success as proof the interface was inferred
correctly. Resolve missing material contract details through the interview before
claiming reconstruction sufficiency.

## Official references

- [OpenAPI specification](https://spec.openapis.org/oas/latest.html)
- [JSON Schema object constraints](https://json-schema.org/understanding-json-schema/reference/object)
- [JSON Schema annotations and defaults](https://json-schema.org/understanding-json-schema/reference/annotations)
- [AsyncAPI specification](https://www.asyncapi.com/docs/reference/specification/latest)
