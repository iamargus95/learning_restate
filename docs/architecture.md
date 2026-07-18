# Architecture

## Runtime view

```mermaid
flowchart LR
    Client["HTTP client"] -->|"invoke"| Ingress["Restate ingress :8080"]
    Producer["Example event publisher"] -->|"Kafka REST :18082"| Redpanda["Redpanda / Kafka"]
    Redpanda -->|"orders.submitted.v1"| Subscription["Restate Kafka subscription"]
    Subscription -->|"record key = order ID"| Events["OrderEvents virtual object"]
    Ingress --> Workflow["OrderWorkflow"]
    Events --> Workflow
    Workflow -->|"request-response"| Inventory["Inventory virtual object"]
    Workflow -->|"request-response"| Payment["Payment virtual object"]
    Workflow -->|"one-way send"| Notification["Notification service"]
    Restate["Restate runtime\njournal + state + retries"] --- Ingress
    Restate --- Subscription
    Restate --- Workflow
    Restate --- Events
    Restate --- Inventory
    Restate --- Payment
```

The Go process on port `9080` hosts handlers but does not expose an application
REST API. Clients invoke port `8080`; Restate journals the invocation and routes
it to the discovered handler. That extra hop supplies durable execution,
reliable calls, state, retries, and observability.

## Why each Restate primitive is used

### Workflow: `OrderWorkflow`

The workflow ID is the order ID. A workflow's `Run` handler executes once for a
given ID and records progress between inventory, payment, compensation, and
notification steps. `Status` is a shared handler, so clients can query it
without mutating workflow state.

### Virtual objects: `Inventory`, `Payment`, and `OrderEvents`

A virtual object is an addressable state machine. Restate serializes exclusive
handlers for one key but runs different keys concurrently:

- Inventory key: SKU
- Payment key: order ID
- OrderEvents key: Kafka record key/order ID

This replaces local mutexes and avoids a separate database for coordination
state. Business query data can still be copied to a database in a real system.

### Basic service: `Notification`

Notification does not own keyed state. Its simulated external call is wrapped
in `restate.Run`, so a successful side effect is journaled and not repeated when
the handler replays.

## Event path

1. A producer validates a versioned `order-submitted.v1` JSON document.
2. It publishes raw UTF-8 `subject` as the Kafka key and JSON as the value.
3. Restate's Kafka subscription consumes the record and maps its key to an
   `OrderEvents` object key.
4. The object rejects key/subject mismatches and duplicate processing.
5. It invokes `OrderWorkflow/Run` using the same order ID.
6. A durable receipt makes asynchronous processing queryable.

Restate owns the consumer group, offsets, retries, and delivery to the handler.
The sample publisher uses Redpanda's REST proxy only to avoid teaching a Kafka
client library at the same time as Restate.

## Failure model

| Failure | Result |
| --- | --- |
| Go process stops | Restate retries and replays completed journal entries |
| Payment returns a retryable error | Invocation retries with durable progress |
| Payment returns an application failure | Workflow releases inventory |
| Kafka redelivers a record | Keyed event receipt prevents duplicate checkout |
| Same workflow ID is invoked twice | Existing workflow execution/result is reused |
| Concurrent requests use one SKU | Inventory mutations execute serially for that SKU |

The local deployment combines handlers in one process for fast development.
The AWS SAM template separates inventory, payment, and order/event handlers into
Lambda functions without changing service code.
