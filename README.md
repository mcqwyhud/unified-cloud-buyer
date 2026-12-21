# Unified Cloud Buyer

A configuration-driven CLI for purchasing and managing cloud resources such as VPS instances and IP services through provider-specific YAML definitions.

> **Project status:** design and documentation baseline. The runtime, provider schema, workflow engine, and JSON Schema validation are not implemented yet. Examples in this repository are illustrative and are not a compatibility guarantee.

## Goals

- One CLI and one normalized resource model across multiple suppliers.
- Keep supplier-specific API details in versioned YAML rather than provider-specific branches in core code.
- Run on demand; no always-on daemon is required.
- Make purchasing safe through budgets, confirmation, idempotency, and explicit handling of uncertain order outcomes.
- Let an AI-assisted provider builder draft YAML from supplier documentation, with validation and human review before use.

## Non-goals for the first version

- Microservices or a mandatory web dashboard.
- Arbitrary code execution inside provider definitions.
- Automatically placing real orders from AI-generated configuration.
- Hiding supplier-specific limitations behind misleadingly uniform behavior.

## Proposed technology

| Area | Proposal |
|---|---|
| Language | Go |
| CLI | Cobra |
| Configuration | YAML + JSON Schema |
| Expressions | CEL, with a restricted environment |
| HTTP | net/http |
| Local state | SQLite |
| Logging | slog |

These are architectural choices for the initial implementation and may be refined through ADRs.

## Design principles

1. **CLI-first, on-demand execution.** Each command loads configuration and local state, performs a bounded operation, persists its result, and exits.
2. **Modular monolith.** Keep domain, application, provider runtime, infrastructure, and CLI boundaries clear without introducing distributed services.
3. **Reusable application layer.** Future HTTP or other interfaces should call the same application services rather than reimplement business logic.
4. **Declarative provider integration.** Provider YAML describes endpoints, mappings, and workflow steps. Core code implements a small, reviewed set of capabilities.
5. **Secrets stay outside YAML.** Use environment variables or an external secret reference mechanism.
6. **Safe failure semantics.** A timeout after order submission is not proof that the order failed. Query status before considering another submission.

## Documentation

- [Architecture](docs/ARCHITECTURE.md)
- [Provider definition format](docs/PROVIDER_FORMAT.md)
- [AI provider builder guide](docs/AI_PROVIDER_BUILDER.md)
- [Security model](docs/SECURITY.md)

## Planned CLI shape

The exact command names are subject to implementation, but the intended interface is similar to:

```text
buyer provider list
buyer product list
buyer product search --type vps
buyer quote --product <product-id>
buyer order create --product <product-id> --quantity 1
buyer order status <order-id>
buyer resource list
buyer config validate
```

A command should be safe to run repeatedly where possible. Any command that can spend money must expose the relevant price, currency, quantity, and confirmation policy before submission.

## Provider directory convention

```text
providers/
  <provider-id>/
    provider.yaml
    products.yaml
    workflows/
      authentication.yaml
      product-list.yaml
      stock-check.yaml
      create-order.yaml
      order-query.yaml
      resource-query.yaml
```

File names are lowercase kebab-case. Provider identifiers are stable and unique. See the provider format guide for the proposed structure.

## Development status

This repository currently defines the design contract. Implementation should proceed in small increments:

1. Finalize JSON Schemas and representative fixtures.
2. Implement configuration loading and validation.
3. Implement the workflow interpreter with strict resource limits.
4. Add provider contract tests and a mock HTTP server.
5. Implement normalized product, quote, order, and resource models.
6. Add SQLite persistence and CLI commands.
7. Add a reviewable AI-assisted provider authoring workflow.

## License

Apache License 2.0. See [LICENSE](LICENSE).
