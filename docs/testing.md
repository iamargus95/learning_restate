# Testing strategy

The repository uses a test pyramid that keeps most feedback fast while still
proving the behavior of the real Restate and Kafka runtimes.

## 1. Unit tests

`go test ./...` covers deterministic Go logic and adapters without Docker:

- order request validation;
- strict event decoding and semantic validation;
- binary Kafka REST key/value encoding;
- idempotent subscription lookup.

HTTP adapters use custom `http.RoundTripper` fakes rather than listening on
ports. Tests are fast, parallel-friendly, and do not need network access.

## 2. Contract tests

`contracts/order-submitted-v1.schema.json` is the producer-facing artifact.
`internal/contracts` is the consumer enforcement point. Its tests check a valid
example and reject unknown fields, wrong versions/types, missing identifiers,
invalid timestamps, and invalid order data.

Run only this layer with:

```bash
make test-contract
```

In an enterprise repository, publish the schema to a central registry and add a
CI compatibility check. Use additive optional fields for a compatible v1
change; publish a new event type/topic for a breaking change.

## 3. Integration tests

`make test-integration` starts real Redpanda and Restate containers, builds and
starts the Go endpoint, performs service discovery, installs the subscription,
and runs two scenarios:

- synchronous ingress -> workflow -> inventory/payment;
- Kafka REST -> Redpanda -> Restate subscription -> event object -> workflow.

The tests use unique keys, poll only the asynchronous boundary, and assert
business state through public Restate ingress. They do not inspect implementation
state or sleep for a fixed “probably long enough” duration.

Integration tests intentionally carry the `integration` build tag so ordinary
`go test ./...` stays fast. To point them at an already-running remote test
environment:

```bash
RESTATE_INGRESS_URL=https://restate.example \
KAFKA_REST_URL=https://kafka-rest.example \
go test -tags=integration ./test/integration
```

## 4. Recommended production additions

- Consumer-driven compatibility checks against every supported producer.
- Failure-injection tests that stop the Go process between journal entries.
- A fake payment provider that can return retryable and terminal failures.
- Load tests proving serialization for one key and parallelism across keys.
- OpenTelemetry assertions linking Kafka metadata, invocation IDs, and order IDs.
- Lambda smoke tests against versioned functions in a disposable AWS account.

Avoid mocking Restate contexts for orchestration semantics. Pure functions are
excellent unit-test targets; journal, replay, state, and routing guarantees are
best verified against a real Restate runtime.
