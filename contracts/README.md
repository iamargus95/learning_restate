# Event contracts

`order-submitted-v1.schema.json` is the public contract for the
`orders.submitted.v1` topic. `examples/order-submitted-v1.json` is both a
copy-paste producer example and a contract-test fixture.

Producer rules:

1. Set the Kafka record key to `subject` (the order ID) as raw UTF-8.
2. Serialize the value as JSON.
3. Generate a globally unique event `id`.
4. Keep `type` fixed for the lifetime of v1.
5. Send money as integer cents, never floating point.

Consumer rules:

- Strictly reject unknown fields and malformed envelopes.
- Treat a key/subject mismatch as a terminal poison message.
- Use order ID for idempotency; Kafka delivery itself may be repeated.
- Never reinterpret an existing field. Add optional fields or publish v2.

For a real Confluent deployment, publish this schema to Schema Registry and add
backward-compatibility checks to CI. The reference app keeps that infrastructure
out of the critical learning path.
