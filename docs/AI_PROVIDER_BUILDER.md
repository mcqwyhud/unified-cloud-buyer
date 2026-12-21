# AI Provider Builder Guide

This document is written for an AI assistant or human contributor preparing a new provider integration. Its purpose is to make supplier onboarding repeatable, auditable, and safe.

> **Important:** AI-generated provider YAML is a draft. It must pass schema validation, static checks, mock tests, and human review. It must never be enabled for real purchases solely because an AI generated it.

## 1. Inputs to collect

Read these sources in order of authority:

1. This repository's README and architecture/security documents.
2. The current provider format and the exact schema version implemented by the target runtime.
3. The supplier's official API documentation.
4. Official OpenAPI/Swagger specifications, if available.
5. Official examples and changelogs.
6. Carefully labeled secondary sources only when official documentation is incomplete.

Record the source URL, retrieval date, document version, and relevant endpoint/field references in the provider integration notes. Do not copy large portions of copyrighted supplier documentation into this repository.

## 2. Research checklist

Extract facts; do not guess:

- API base URL and environment (production/sandbox).
- Authentication flow, token lifetime, refresh behavior, and required scopes.
- Required headers and content types.
- Product listing and pagination behavior.
- Product identifiers and variant identifiers.
- Availability/stock semantics.
- Price, currency, billing period, taxes, and renewal behavior.
- Create-order request and response.
- Idempotency support or client reference fields.
- Order status query and status vocabulary.
- Resource listing and provisioning completion behavior.
- Rate limits, retry guidance, and error formats.
- API versioning and deprecation policy.

For every uncertain item, add an explicit open question. Never invent an endpoint, request field, product ID, authentication parameter, or response mapping.

## 3. Normalize product data

Map supplier offerings to the project's resource taxonomy:

- vps
- residential_ip
- isp_static_ip
- datacenter_ip

Keep the supplier's original product/variant ID. Use explicit units and preserve the original raw value when a safe normalized conversion cannot be made. Do not silently convert monthly pricing into hourly pricing or conflate setup fees with recurring charges.

## 4. Draft provider files

Create the directory:

```text
providers/<provider-id>/
  provider.yaml
  products.yaml
  workflows/
```

Create only workflows supported by verified supplier documentation. Common workflows are authentication, product list, stock check, create order, order query, and resource query.

Use stable step IDs. Transitions must reference IDs, not display labels. Keep product catalog mappings in products.yaml; keep API execution behavior in workflow files.

Use only the exact format version and step types supported by the target runtime. If the runtime schema is not available or a needed capability is unsupported, stop and report the gap rather than inventing new syntax.

## 5. Security and purchasing safeguards

- Put credentials behind secret references; never include real secrets in generated files or examples.
- Restrict API hosts to verified supplier hosts.
- Use bounded timeouts, response sizes, retries, polling, and loops.
- Do not retry create-order blindly.
- If order submission times out, query by idempotency key/client reference before deciding whether another submission is safe.
- Preserve an unknown state when the supplier outcome cannot be established.
- Never bypass budget checks, confirmation policy, or operator approval.
- Do not add arbitrary shell/JavaScript/Go execution.

## 6. Validation pipeline

Run the project's implemented checks (names are illustrative until commands exist):

```text
buyer config validate --provider <provider-id>
buyer provider test <provider-id> --mock
buyer workflow test <provider-id>
```

The review should include:

1. YAML syntax and duplicate-key checks.
2. JSON Schema validation.
3. Missing/duplicate step IDs and invalid transitions.
4. CEL expression type checking and restricted-environment checks.
5. URL allowlist and redirect policy checks.
6. Timeout, retry, payload, loop, and polling bounds.
7. Response mapping tests using sanitized supplier fixtures.
8. Mocked authentication and order lifecycle tests.
9. Negative tests for malformed responses, rate limits, and timeouts.
10. A test proving that an uncertain create-order outcome is not blindly resubmitted.

If the runtime or schema is not yet implemented, label the provider draft as **unvalidated / not executable**.

## 7. Human review checklist

Before merging:

- [ ] All API behavior is traceable to official supplier sources.
- [ ] Source URLs and retrieval date are recorded.
- [ ] No credentials, personal data, or live customer/order data are present.
- [ ] Product type, units, currency, and billing period are explicit.
- [ ] All workflow references and step IDs are valid.
- [ ] Host restrictions and execution limits are present.
- [ ] Order idempotency and unknown-outcome handling are tested.
- [ ] Mock tests pass.
- [ ] A maintainer has reviewed the generated YAML and mappings.
- [ ] Live purchasing is disabled until a separate controlled acceptance test is approved.

## 8. Expected AI output

When asked to add a supplier, produce:

1. A short evidence report with official source links and unresolved questions.
2. A list of verified endpoints and authentication requirements.
3. The proposed normalized product mapping.
4. The complete provider YAML files.
5. Sanitized fixtures and mock test cases where possible.
6. Validation results, clearly distinguishing executed tests from reasoning-only checks.
7. A list of assumptions and risks requiring human decisions.

Do not claim tests passed unless they were actually executed. Do not claim an integration is production-ready without a maintainer's approval and controlled end-to-end verification.
