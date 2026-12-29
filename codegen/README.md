<div align="center">

</div>

# SumUp Java SDK Codegen

Custom Go-based generator that reads the repository’s `openapi.json` and emits the Java SDK in a tag-based structure. Each tag becomes its own client and the runtime is kept intentionally small so we can iterate quickly.

## Java SDK

The `generate` command reads `openapi.json` and generates the Java client, grouped API clients, models, and supporting source files. Generate the SDK from the repository root with:

```bash
just generate
```

### CLI flags

- `--spec` (default `../openapi.json`) – path to the OpenAPI document.
- `--output` (default `../src/main/java`) – directory where Java sources are written.
- `--package` (default `com.sumup.sdk`) – base package for generated classes.

The command is idempotent; rerunning it rewrites the generated clients in-place. Continuous Integration runs the same invocation and fails when the working tree is dirty afterward.

Named scalar schemas use the same Java types as inline schemas: `String`, boxed
numbers and booleans, or the existing date/time and UUID format mappings. They do
not generate wrapper records. Enum schemas retain their open enum classes, and
structured schemas retain their models. This applies to parameters, request and
response fields, and code samples.

## Java Code Samples

The `samples` command generates a deterministic, versioned JSON catalog of Java examples from the same intermediate representation used to generate the SDK. Each request sample contains a complete Java program. Named OpenAPI request examples produce separate entries.

Each webhook sample uses the POST operation ID as its ID and includes the event name in `eventType` instead of a request `path`. It shows which event to select in the SumUp Dashboard and how to register a callback for it.

Generate a catalog from the repository root with:

```bash
just generate-codesamples
```

The recipe writes `code-samples.json` in the repository root by default. Pass another path as its argument to use a different destination. Every generated program is compiled in Continuous Integration. When an SDK release is published, the release workflow regenerates the catalog from that tag and opens or updates a pull request in `sumup/sumup-developer`; the generated JSON is not committed to this repository.

Event classes, notification parsing, and callback registration methods are generated from
OpenAPI 3.1 `webhooks` entries and their `x-object` references. Signature verification
and resource-fetching support live in the handwritten `events` runtime.
