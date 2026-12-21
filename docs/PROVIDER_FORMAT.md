# Provider Definition Format (Proposed)

> This document describes the intended format, not a finalized or implemented schema. Do not treat the illustrative YAML as production-ready. The JSON Schemas and interpreter contract must be versioned before provider packs are considered stable.

## 1. Directory layout

```text
providers/<provider-id>/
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

Keep provider identity, product catalog mappings, and executable workflow descriptions separate.

## 2. provider.yaml

Contains provider metadata and shared API settings:

```yaml
schema_version: "0.1"
provider:
  id: "example-vps"
  name: "Example VPS"
  website: "https://provider.example"
api:
  base_url: "https://api.provider.example"
  allowed_hosts:
    - "api.provider.example"
  default_timeout: "15s"
authentication:
  workflow: "workflows/authentication.yaml"
  secret_refs:
    api_token: "env:EXAMPLE_VPS_API_TOKEN"
workflows:
  product_list: "workflows/product-list.yaml"
  stock_check: "workflows/stock-check.yaml"
  create_order: "workflows/create-order.yaml"
  order_query: "workflows/order-query.yaml"
  resource_query: "workflows/resource-query.yaml"
```

The example domain is reserved for documentation. Replace it only with a supplier's verified official endpoint.

## 3. products.yaml

Maps supplier product identifiers to the normalized catalog. It does not describe API execution steps.

```yaml
schema_version: "0.1"
products:
  - id: "example-basic-us"
    type: "vps"
    name: "Example Basic US"
    provider_product_id: "sku-123"
    attributes:
      region: "us-west"
      cpu_cores: 2
      memory_mib: 2048
      storage_gib: 40
      bandwidth_gib: 1000
    pricing:
      currency: "USD"
      billing_period: "monthly"
```

Use explicit units in attribute names. Do not infer currency, billing period, or resource type from a product name.

## 4. Workflow file

A workflow has stable step IDs and explicit transitions. The following is conceptual pseudocode in YAML form:

```yaml
schema_version: "0.1"
workflow:
  id: "product-list"
  inputs:
    type: "object"
  start: "request_products"
  steps:
    - id: "request_products"
      type: "http_request"
      request:
        method: "GET"
        path: "/v1/products"
      timeout: "10s"
      on_success: "map_products"
      on_failure: "request_failed"

    - id: "map_products"
      type: "transform"
      # Mapping syntax is intentionally not standardized yet.
      on_success: "return_products"

    - id: "request_failed"
      type: "return_error"

    - id: "return_products"
      type: "return"
```

This snippet is illustrative only. Exact field names, expression syntax, transition semantics, and supported step properties must be defined by the future JSON Schema and runtime implementation.

## 5. Stable identifiers

- Step IDs are unique within a workflow.
- IDs are machine-facing, lowercase snake_case or kebab-case, and must remain stable across display-name changes.
- All transitions reference step IDs.
- No transition may target a missing step.
- The start step must exist.
- Unreachable steps should be reported by validation.
- Loops must declare a finite maximum iteration count.

## 6. Proposed step types

| Type | Purpose | Required safeguards |
|---|---|---|
| http_request | Call a provider API | Host allowlist, timeout, body limit |
| condition | Branch on validated data | Restricted CEL |
| transform | Normalize data | Typed input/output |
| poll | Repeatedly query status | Max attempts and total duration |
| delay | Wait | Maximum delay |
| retry | Retry a safe operation | Retryable error allowlist |
| loop | Iterate over a collection | Max iterations |
| validate | Check data constraints | Fail closed |
| return | Return normalized result | Output contract |
| return_error | Return a typed failure | Secret redaction |

The first implementation may support only a subset. Unsupported types must fail validation rather than be ignored.

## 7. HTTP and expression rules

- HTTP methods and paths must be declared explicitly.
- Resolve paths against the configured base URL and enforce the host allowlist after resolution.
- TLS certificate verification remains enabled.
- Redirects must be restricted to allowed hosts.
- Do not permit arbitrary file, local-network, metadata-service, or Unix-socket access.
- CEL variables and functions must be documented and type checked.
- No dynamic code evaluation, shell execution, filesystem access, or arbitrary network calls from expressions.

## 8. Authentication and secrets

Use secret references such as environment-variable references. Never put real tokens, passwords, cookies, private keys, or account credentials in provider YAML. Redact authorization headers and secret-bearing fields from logs and persisted execution traces.

## 9. Validation and compatibility

Before loading a provider:

1. Validate YAML syntax and reject duplicate keys.
2. Validate against the schema version's JSON Schema.
3. Check references, identifiers, transitions, and expression types.
4. Enforce URL and host policy.
5. Enforce timeout, retry, polling, loop, and payload limits.
6. Run provider contract tests with sanitized fixtures or a mock server.

A future release should publish schemas under a versioned path and define compatibility rules. Until then, provider definitions are experimental.
