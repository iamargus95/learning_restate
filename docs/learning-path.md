# Learning and showcase path

For the step-by-step, points-based onboarding course, use
[`exercises/README.md`](../exercises/README.md). This document is the advanced
follow-on backlog after completing that course.

Each milestone should end with runnable code, tests, a short explanation of the
failure being handled, and screenshots or traces from the Restate UI.

## Phase 1: Foundations

1. Run the checkout application locally and inspect service discovery.
2. Compare a Basic Service, Virtual Object, and Workflow in this repository.
3. Inspect the workflow journal after a successful order.
4. Invoke the same order workflow ID twice and explain the result.
5. Send concurrent reservations for one SKU and observe per-key serialization.

## Phase 2: Durable execution

1. Inject a transient failure into the simulated payment provider.
2. Show that the successful inventory reservation is replayed, not repeated.
3. Crash the Go process between service calls and restart it.
4. Replace `fmt.Printf` side effects with sandbox HTTP/AWS SDK calls inside
   `restate.Run`.
5. Add bounded retry policies and distinguish retryable from terminal errors.

## Phase 3: Coordination patterns

1. Add a durable payment timeout.
2. Add a human approval signal for high-value orders.
3. Schedule an abandoned-order reminder with a delayed message.
4. Reserve multiple SKUs concurrently and compensate successful reservations
   when one fails.
5. Add an idempotent webhook receiver for payment callbacks.

## Phase 4: Testing and observability

1. Add handler integration tests with `github.com/restatedev/sdk-go/testing`.
2. Test retries, duplicate requests, insufficient stock, and compensation.
3. Query Restate system tables with the SQL introspection API.
4. Export OpenTelemetry traces and correlate them with Lambda/X-Ray traces.
5. Add load tests that prove parallelism across keys and serialization per key.

## Phase 5: AWS serverless

1. Deploy the three SAM functions and register immutable version ARNs.
2. Replace notifications with Amazon SNS or SES.
3. Add a DynamoDB integration only for business/query data; keep Restate
   workflow and object state in Restate.
4. Configure least-privilege execution and Restate invoker roles.
5. Add GitHub Actions OIDC deployment, version publishing, registration, and
   rollback.

## Capstone evidence

The final project should include:

- An architecture diagram showing Restate ingress, services, Lambdas, and AWS
  dependencies.
- A recorded failure demo proving recovery without duplicate side effects.
- Automated tests for orchestration and state consistency.
- Deployment and security documentation with no committed credentials.
- Cost, scaling, concurrency, and operational trade-off notes.
- A release tag linked to immutable Lambda and Restate deployment versions.
