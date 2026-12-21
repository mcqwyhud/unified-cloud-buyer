# Architecture

## 1. Runtime model

Unified Cloud Buyer is a command-oriented program, not a resident service. A CLI invocation:

1. Parses arguments and applies command-level policy.
2. Loads configuration and provider definitions.
3. Validates configuration and resolves secrets.
4. Opens local SQLite state when persistence is needed.
5. Executes an application use case.
6. Persists order and execution state.
7. Emits structured logs and a user-facing result, then exits.

Supplier-side processing may continue after the CLI exits. A later invocation can query the supplier and reconcile the order state.

Cron or systemd timers may invoke the CLI for scheduled checks. The application itself does not need an internal scheduler in the first release.

## 2. Logical layers

```text
CLI
 |
Application services
 |
Domain model and policies
 |
Provider runtime / workflow interpreter
 |
HTTP client, SQLite, secrets, clock
```

- **CLI:** argument parsing, presentation, exit codes. It should not contain purchasing rules.
- **Application:** use cases such as search products, quote, create order, query order, and list resources.
- **Domain:** normalized resources, money, order states, purchase policies, and invariants.
- **Provider runtime:** validates and executes declarative workflow definitions.
- **Infrastructure:** HTTP transport, SQLite repositories, secret resolution, logging, and time.

The application layer must not depend on Cobra or terminal output. This allows a future HTTP API to reuse the same services.

## 3. Core concepts

- **Provider:** supplier identity, API base settings, authentication references, capabilities, and workflow references.
- **Product:** normalized offering, such as VPS or residential IP, plus supplier-specific product identifiers.
- **Quote:** a time-bounded price and availability observation. A quote is not an order guarantee unless the supplier explicitly guarantees it.
- **Order:** a purchase request with local identity, supplier order identity, idempotency metadata, and lifecycle state.
- **Resource:** a provisioned item returned by the supplier, normalized while retaining a safe provider-specific metadata envelope.
- **Workflow:** a bounded sequence/graph of typed steps that performs a provider operation.

## 4. Resource taxonomy

Do not collapse all IP-related products into one category. At minimum distinguish:

- VPS
- Residential IP
- ISP static IP
- Datacenter IP

A normalized product should describe attributes that are meaningful for its resource type. Type-specific attributes should be explicit and validated rather than inferred from display names.

## 5. Provider configuration boundary

Provider YAML may declare:

- API base URL and allowed hosts.
- Authentication method and secret references.
- Endpoint method/path/header/query/body templates.
- Response extraction and normalized field mappings.
- Workflow steps and transitions.
- Timeouts, retry policies, polling limits, and validation constraints.

Provider YAML must not declare or execute arbitrary Go, JavaScript, shell, or dynamically loaded binaries. Expressions use a restricted CEL environment with documented variables and functions.

Core code must not contain supplier-name conditionals for ordinary endpoint or field differences. If a supplier requires a genuinely new capability, add a reviewed generic workflow primitive or capability with tests.

## 6. Workflow execution

Every step has a stable machine identifier. Transitions refer to identifiers, never to display labels. A workflow should declare:

- Input and output contracts.
- Step identifiers and step types.
- Explicit success, failure, and conditional transitions.
- Per-step timeout and bounded retry behavior.
- Maximum iterations for loops and polling.
- Required output validation.

Proposed step types include HTTP request, condition, data transformation, polling, delay, retry, loop, validation, and result mapping. The interpreter must reject unknown step types and invalid references before execution.

## 7. Order lifecycle and uncertain outcomes

A local order state should distinguish at least:

- draft
- awaiting_confirmation
- submitting
- submitted
- processing
- succeeded
- failed
- unknown

If an HTTP request times out after an order may have reached the supplier, mark the outcome as **unknown** and reconcile by querying the supplier using an idempotency key or a supplier order lookup. Never blindly repeat a potentially chargeable create-order request.

Persist enough data to resume status checks across separate CLI invocations. Do not persist secrets or unnecessary sensitive response fields.

## 8. Persistence

SQLite is the proposed local state store for:

- Local order records and supplier order identifiers.
- Execution history and sanitized step outcomes.
- Idempotency keys and reconciliation metadata.
- Optional cached product/quote observations with timestamps.

Treat supplier responses as untrusted input. Apply retention limits and redact credentials, tokens, personal data, and payment data from logs and stored payloads.

## 9. Error model

Errors should be typed by operational meaning, for example:

- configuration or schema error
- authentication error
- supplier rejection
- rate limit
- network/timeout error
- response decoding or mapping error
- policy rejection
- uncertain order outcome

Expose actionable messages without leaking secret values. Preserve safe diagnostic context such as provider ID, workflow ID, step ID, HTTP status, and correlation ID.

## 10. Testing strategy

- Unit tests for domain policies and normalized models.
- Schema tests for valid and invalid provider fixtures.
- Workflow interpreter tests for transitions, loops, limits, and errors.
- HTTP contract tests against a local mock server.
- Golden tests for response mappings.
- End-to-end tests that never call live purchasing endpoints.
- Explicit tests proving that uncertain order outcomes do not trigger blind resubmission.
