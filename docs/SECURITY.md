# Security Model

## 1. Security objectives

Unified Cloud Buyer can interact with supplier APIs and may initiate purchases. Its design must protect credentials, prevent unintended spending, limit the impact of malicious provider definitions, and preserve an auditable record of order operations.

## 2. Secrets

- Store credentials outside ordinary YAML and source control.
- Support environment-variable references initially; consider an OS or external secret manager later.
- Never print tokens, passwords, cookies, private keys, or full authorization headers.
- Redact secrets from errors, HTTP traces, SQLite records, and debug logs.
- Do not commit real supplier credentials, customer information, or live order data.

## 3. Provider definition trust boundary

Provider YAML is untrusted configuration, even when it comes from a known contributor. It must not execute arbitrary shell commands, scripts, binaries, or dynamically loaded code.

The workflow interpreter must enforce:

- Verified HTTPS endpoints and explicit host allowlists.
- TLS certificate validation.
- Redirect restrictions.
- Connection, request, and total execution timeouts.
- Maximum request and response body sizes.
- Maximum retries, polling duration, delay, and loop iterations.
- Restricted, type-checked CEL expressions.
- No access to local files, environment enumeration, internal metadata services, or arbitrary network destinations.

## 4. SSRF and network controls

Resolve every request URL against the configured base URL and validate the final destination. Reject loopback, link-local, private, multicast, unspecified, and cloud metadata destinations unless a future explicitly reviewed feature requires a narrowly scoped exception. Revalidate redirects and DNS resolution to reduce rebinding risks.

## 5. Purchase controls

Any operation that can incur cost must be subject to policy checks:

- Maximum unit price and total spend.
- Allowed currency and billing period.
- Maximum quantity.
- Provider/product allowlists where configured.
- Explicit confirmation for real purchases by default.
- Clear display of supplier, product, quantity, price, currency, billing period, and known recurring charges.

Do not interpret a missing price as zero. Fail closed when required price or currency information is unavailable or ambiguous.

## 6. Idempotency and uncertain outcomes

Use supplier idempotency keys or stable client reference IDs whenever supported. Persist the local intent before submission.

If a request times out or the connection drops after submission may have occurred:

1. Mark the order outcome as unknown.
2. Query the supplier using the idempotency key/client reference or another documented lookup.
3. Reconcile the supplier state with the local record.
4. Only submit again when evidence establishes that the previous request was not accepted and the retry is safe.

Never automatically repeat a chargeable request merely because the client did not receive a response.

## 7. Data minimization and local state

Persist only fields needed for order reconciliation, resource management, and audit. Sanitize provider responses before storage. Apply retention rules to execution traces. Protect the SQLite database with operating-system file permissions; document backup and deletion behavior.

## 8. Logging and audit

Record operation ID, provider ID, workflow ID, step ID, timestamps, outcome, and safe correlation identifiers. Do not log full request/response bodies by default. Provide opt-in diagnostic logging with mandatory redaction.

## 9. AI-assisted provider authoring

AI output is untrusted draft configuration. Required gates:

- Schema and static validation.
- Restricted expression validation.
- Mock/sandbox contract tests.
- Human review.
- Explicit approval before enabling live purchase workflows.

AI must not be given live credentials unless a separately reviewed secure workflow explicitly requires it. It must not autonomously place orders as part of provider generation.

## 10. Open-source hygiene

- Keep secrets and real account/order data out of Git.
- Use sanitized fixtures.
- Review dependencies and pin/review versions.
- Include a vulnerability reporting channel before production adoption.
- Do not copy supplier documentation wholesale; link to official sources and write original integration notes.
