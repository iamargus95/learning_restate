# Deploying the Go services to AWS Lambda

The SAM template creates three independent Lambda functions. Restate invokes
them directly by ARN, so these functions do not need API Gateway routes.

## 1. Build and deploy

```bash
sam build
sam deploy --guided
```

The functions use the Amazon Linux 2023 custom runtime and arm64 binaries. The
root `Makefile` implements the SAM makefile build targets and writes a binary
named `bootstrap` into each function artifact directory.

## 2. Create the Restate invoker role

Restate Cloud requires a role in your AWS account that it can assume and that
grants `lambda:InvokeFunction` for these functions. This is separate from each
function's execution role.

Create the role from **Developers > Security > AWS Lambda** in the Restate
Cloud dashboard. That flow supplies the environment-specific principal and
trust conditions; avoid copying a generic trust policy into a real account.

## 3. Publish immutable Lambda versions

Restate recommends registering a numbered Lambda version, never `$LATEST`.
Publish each deployed function and capture the `FunctionArn` returned by AWS:

```bash
aws lambda publish-version \
  --function-name <inventory-function-name> \
  --query FunctionArn \
  --output text
```

Repeat for the order and payment functions.

## 4. Register each deployment

Register every version ARN with the same invoker role:

```bash
restate deployments register \
  arn:aws:lambda:<region>:<account>:function:<function-name>:<version> \
  --assume-role-arn arn:aws:iam::<account>:role/<restate-invoker-role>
```

Registration performs service discovery:

- Inventory Lambda discovers `Inventory`.
- Payment Lambda discovers `Payment`.
- Order Lambda discovers `OrderWorkflow`, `OrderEvents`, and `Notification`.

For an event-driven AWS deployment, configure Restate's Kafka cluster for
Amazon MSK or Confluent Cloud and point the same `orders.submitted.v1`
subscription at `service://OrderEvents/OnOrderSubmitted`. Kafka invokes the
Restate handler through the registered Lambda deployment; no Lambda event-source
mapping or custom consumer is required.

## 5. Invoke and inspect

Invoke services through the Restate ingress URL, not the Lambda Invoke API.
For Restate Cloud, replace the local `localhost:8080` URLs in the main README
with your environment ingress URL and authentication settings.

Use the Restate UI and CLI to inspect deployment versions, workflow journals,
state, and failures. CloudWatch contains the logs emitted by Lambda itself.

## Production hardening exercises

- Restrict the invoker role to versioned ARNs for these functions.
- Use GitHub Actions OIDC rather than long-lived AWS credentials.
- Publish a version after deployment and register it automatically.
- Validate Restate request identity in every Lambda endpoint.
- Replace the simulated payment/notification side effects with sandbox AWS or
  vendor integrations and appropriate retry policies.
- Add CloudWatch alarms, X-Ray/OTel export, reserved concurrency, and budgets.
- Pin the Restate server/container and Go dependencies to reviewed versions.

References:

- [Restate AWS Lambda deployment](https://docs.restate.dev/services/deploy/lambda)
- [Connecting AWS Lambda to Restate Cloud](https://docs.restate.dev/cloud/connecting-services)
- [Restate service versioning](https://docs.restate.dev/services/versioning)
