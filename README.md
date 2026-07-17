# Learning Restate with Go on AWS Lambda

> This is meant to be like Kubernetes from scratch, but for Restate. It is not a production-ready application, but rather a learning tool for understanding the Restate programming model and its Go SDK.

A hands-on repository for learning Restate's Go SDK by building durable,
serverless microservices for AWS Lambda.

The sample application is a small checkout system split into independently
deployable services:

| Service         | Restate type   | Responsibility                                      | AWS deployment   |
| --------------- | -------------- | --------------------------------------------------- | ---------------- |
| `OrderWorkflow` | Workflow       | Orchestrates checkout once per order ID             | Order Lambda     |
| `Inventory`     | Virtual Object | Serializes stock updates per SKU                    | Inventory Lambda |
| `Payment`       | Virtual Object | Makes charge/refund operations idempotent per order | Payment Lambda   |
| `Notification`  | Basic Service  | Demonstrates durable asynchronous work              | Order Lambda     |

All services run in one process during local development. On AWS they are
packaged as three Lambda functions, while their implementation remains
unchanged.

## What this demonstrates

- Durable execution and replay-safe side effects with `restate.Run`
- Consistent state without a separate database for workflow/object state
- Reliable request-response and one-way communication between services
- Single-writer concurrency for inventory and payment keys
- Exactly-once workflow execution for each order ID
- Compensation by releasing inventory when charging fails
- The different serving models required by HTTP/2 locally and Lambda on AWS
- Immutable Lambda version registration with Restate

## Prerequisites

- Go 1.25 or newer
- Docker Desktop or another Docker-compatible runtime
- The Restate CLI for deployment registration and inspection
- Optional for AWS: AWS CLI and AWS SAM CLI

Install the Restate server and CLI with Homebrew:

```bash
brew install restatedev/tap/restate-server restatedev/tap/restate
```

## Run locally

Start Restate:

```bash
docker compose up -d
```

Start the Go endpoint in another terminal:

```bash
go run ./cmd/local
```

Register the endpoint:

```bash
restate deployments register http://localhost:9080
```

Seed inventory for a product:

```bash
curl localhost:8080/Inventory/coffee-beans/Seed \
  --json '{"quantity":10}'
```

Start an order. The workflow key in this URL is the order ID:

```bash
curl localhost:8080/OrderWorkflow/order-1001/Run \
  --json '{
    "customerId":"customer-42",
    "sku":"coffee-beans",
    "quantity":2,
    "amountCents":2400
  }'
```

Inspect the result and remaining stock:

```bash
curl localhost:8080/OrderWorkflow/order-1001/Status
curl localhost:8080/Inventory/coffee-beans/Get
```

Open the Restate UI at [http://localhost:9070](http://localhost:9070) to
inspect the workflow journal, service calls, state, retries, and deployments.

## Useful commands

```bash
make test             # Format-check, vet, and test all Go packages
make build            # Build the local endpoint
make build-lambdas    # Cross-compile all Lambda bootstrap binaries
make package-lambdas  # Create zip files in dist/
sam build             # Build the AWS SAM application
```

## Repository map

```text
cmd/
  local/              Local HTTP/2 endpoint containing every service
  inventory-lambda/   Inventory Lambda entrypoint
  order-lambda/       Order workflow and notification Lambda entrypoint
  payment-lambda/     Payment Lambda entrypoint
internal/
  domain/             Requests, responses, and business status types
  inventory/          Stateful stock virtual object
  order/              Durable checkout workflow and notification service
  payment/            Idempotent payment virtual object
docs/
  aws-deployment.md    AWS packaging, IAM, versioning, and registration
  learning-path.md     Progressive exercises and showcase milestones
template.yaml         AWS SAM infrastructure definition
```

## AWS architecture

Restate invokes these Lambda functions directly; API Gateway is not placed
between Restate and the service handlers. Calls between handlers are routed
through Restate so they inherit durable delivery and execution semantics.

The Lambda entrypoints call `Bidirectional(false)` because Lambda uses a
request-response execution model rather than the bidirectional HTTP/2 model
used by the local endpoint. See [the AWS deployment guide](docs/aws-deployment.md)
for packaging and registration.

## Learning path

Start with the working checkout slice, then use the exercises in
[docs/learning-path.md](docs/learning-path.md) to introduce failures, timers,
signals, parallelism, AWS integrations, observability, and CI/CD one concept at
a time.

## References

- [Restate documentation](https://docs.restate.dev/)
- [Go SDK documentation](https://docs.restate.dev/develop/go/services)
- [Go serving and Lambda handlers](https://docs.restate.dev/develop/go/serving)
- [AWS Lambda deployment](https://docs.restate.dev/services/deploy/lambda)
- [Restate Go SDK](https://github.com/restatedev/sdk-go)
