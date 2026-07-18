# Restate Ranger Academy

This is the onboarding course for Go developers who are new to Restate. Every
mission changes or observes the working reference service. Keep a scorecard in
your pull request description and attach the requested evidence.

## Rules of play

- Start each mission from a green `make test`.
- Work in order; later missions assume earlier concepts.
- Claim base points only when the verification command passes.
- Claim the bonus only when you add an automated test.
- Restore intentionally broken code before moving to the next mission.
- A reviewer awards the badge after the learner explains the behavior without
  using “Restate just handles it” as the answer.

| Rank | Points | Title |
| --- | ---: | --- |
| 0 | 0 | Go Traveler |
| 1 | 20 | Journal Scout |
| 2 | 50 | Object Keeper |
| 3 | 90 | Event Wrangler |
| 4 | 140 | Failure Tamer |
| 5 | 200 | Restate Ranger |

## Before mission one

Run the system using the three-terminal sequence in the repository README:

```bash
make infra-up
make run          # terminal 2
make setup-local  # terminal 3
```

Bookmark the Restate UI at [http://localhost:9070](http://localhost:9070).

---

## Mission 1: Map the territory — 20 points

**Goal:** distinguish a basic service, virtual object, and workflow.

1. Open `cmd/local/main.go` and list the five discovered services.
2. Find the context type used by each public handler.
3. Invoke `Inventory/Seed`, `OrderWorkflow/Run`, and `Notification/Send` from
   the UI playground.
4. Write one sentence explaining why each service has its current Restate type.

Simple example:

```go
func (Inventory) Get(ctx restate.ObjectSharedContext) (...)
```

`ObjectSharedContext` means a read-only handler can run concurrently; it cannot
mutate object state.

**Proof:** screenshot the UI service list and include your three sentences.

**Bonus +5:** explain why `Payment` is keyed by order ID rather than customer ID.

Badge: **Primitive Cartographer**.

---

## Mission 2: Catch the duplicate — 20 points

**Goal:** observe workflow and virtual-object idempotency.

1. Seed `mission-two-sku` with five units.
2. invoke `OrderWorkflow/mission-two-order/Run` twice with the same input.
3. Query inventory and payment.
4. Inspect the journal and identify which work did not execute twice.

Simple example:

```bash
curl localhost:8080/OrderWorkflow/mission-two-order/Run \
  --json '{"customerId":"c-2","sku":"mission-two-sku","quantity":1,"amountCents":100}'
```

Expected invariant: available inventory is four, not three, and the same
payment receipt is returned.

**Proof:** response bodies plus the journal entry that supplies idempotency.

**Bonus +5:** add an integration assertion that repeats the invocation.

Badge: **Duplicate Detective**.

---

## Mission 3: Guard the key — 25 points

**Goal:** prove per-key serialization.

1. Seed one SKU with one unit.
2. Send two reservations concurrently for that SKU.
3. Confirm exactly one succeeds.
4. Repeat with two different SKUs and compare the invocation timeline.

Simple example:

```bash
curl localhost:8080/Inventory/rare-sku/Reserve --json '{"quantity":1}' &
curl localhost:8080/Inventory/rare-sku/Reserve --json '{"quantity":1}' &
wait
```

The key is in the URL. Restate serializes exclusive handlers for `rare-sku` but
does not impose a global inventory lock.

**Proof:** responses and a short explanation of “single writer per key.”

**Bonus +5:** write a small Go load test instead of relying on shell jobs.

Badge: **Object Keeper**.

---

## Mission 4: Ride the event stream — 25 points

**Goal:** follow a Kafka record across the durable event path.

1. Copy `contracts/examples/order-submitted-v1.json` and give it unique IDs.
2. Seed the referenced SKU.
3. Publish it with the example producer.
4. Query both the event receipt and workflow result.
5. Find Kafka metadata and the subscription-origin invocation in the UI.

Simple example:

```bash
go run ./cmd/event-publisher -file /tmp/my-order-event.json
curl localhost:8080/OrderEvents/<order-id>/Get
```

**Trap:** publish with a Kafka key that differs from `subject` by temporarily
calling `eventing.Publisher` directly. The handler must reject the message as a
terminal contract error rather than retrying forever.

**Proof:** receipt for the valid event and error for the poisoned event.

**Bonus +5:** expose selected Kafka headers in `OrderEventReceipt`.

Badge: **Event Wrangler**.

---

## Mission 5: Defend the contract — 25 points

**Goal:** prevent silent producer/consumer drift.

1. Run `make test-contract`.
2. Add an unknown top-level field to the example payload and observe rejection.
3. Add a new optional `correlationId` to the JSON Schema.
4. Update the Go type and contract tests so old and new v1 events both pass.

Simple test shape:

```go
if _, err := contracts.DecodeOrderSubmitted(strings.NewReader(payload)); err == nil {
    t.Fatal("expected unknown field to fail")
}
```

**Proof:** a table showing old producer/new consumer and new producer/new
consumer compatibility.

**Bonus +5:** add a schema-registry compatibility check in a separate Docker
Compose profile.

Badge: **Contract Guardian**.

---

## Mission 6: Break time, not correctness — 30 points

**Goal:** understand durable side effects and replay.

1. Add a two-second delay immediately after the payment `restate.Run` block.
2. Start an order and stop the Go process during that delay.
3. Restart it and re-register with `make setup-local`.
4. Confirm the payment-provider log line appears once while the workflow
   completes.

Simple experiment code:

```go
restate.Sleep(ctx, 2*time.Second)
```

Use a Restate durable timer for the experiment, not `time.Sleep`; the former is
journaled and survives process loss.

**Proof:** before/after logs and the replayed journal.

**Bonus +10:** create a deterministic failure-injection flag and automate this
scenario without adding nondeterministic branching inside the workflow.

Badge: **Replay Rider**.

---

## Mission 7: Discover and evolve — 25 points

**Goal:** understand Restate's registry and service revisions.

1. Read `docs/service-discovery.md` and inspect `/deployments`.
2. Add a read-only `Health` handler to `Notification`.
3. Restart the Go process and run `make setup-local`.
4. Verify the new handler appears in the UI.
5. Explain the difference between Docker DNS finding port 9080 and Restate
   discovering the handlers behind it.

Simple inspection:

```bash
curl localhost:9070/deployments
curl localhost:9070/subscriptions
```

**Proof:** discovery response before and after the handler addition.

**Bonus +5:** add `restate.WithDocumentation` metadata and find it in the UI.

Badge: **Registry Ranger**.

---

## Mission 8: Build the compensation gauntlet — 35 points

**Goal:** test a saga failure path, not only the happy path.

1. Add a local fake payment provider interface.
2. Make it fail terminally for customer `declined-customer`.
3. Keep the provider call inside `restate.Run`.
4. Submit an order for that customer.
5. Prove the workflow is cancelled and reserved inventory is released exactly
   once.

Simple boundary:

```go
type PaymentProvider interface {
    Charge(context.Context, domain.ChargePaymentRequest) (string, error)
}
```

Do not inject a random failure directly into durable handler control flow. A
failure decision from an external provider belongs inside the journaled run
block, where its result becomes replay-safe.

**Proof:** automated integration test covering cancellation and inventory.

**Bonus +10:** model retryable failure twice, success on the third attempt, and
assert a single final receipt.

Badge: **Failure Tamer**.

---

## Capstone: Production-readiness review — 40 points

Prepare a short design review that maps this local reference to your company's
AWS serverless platform. Cover:

- versioned Lambda registration and least-privilege invoker roles;
- MSK or Confluent connectivity, authentication, and contract registry;
- request identity, ingress authentication, and Admin API isolation;
- retryable versus terminal errors and poison-event operations;
- logs, metrics, traces, alerts, and correlation IDs;
- state retention, deployment compatibility, rollback, and cost boundaries.

Run both final gates:

```bash
make test
make test-integration
```

**Proof:** design review, green CI link, and a five-minute failure demo.

Badge: **Restate Ranger**.

## Reviewer scorecard

```text
[ ] 20  Primitive Cartographer
[ ] 20  Duplicate Detective
[ ] 25  Object Keeper
[ ] 25  Event Wrangler
[ ] 25  Contract Guardian
[ ] 30  Replay Rider
[ ] 25  Registry Ranger
[ ] 35  Failure Tamer
[ ] 40  Capstone
[ ] ___ Bonus points
Total: ___ / 245 + bonus
```
