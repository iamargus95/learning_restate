# Service discovery and routing

Restate service discovery is an application-protocol registry, not DNS service
discovery. DNS, Cloud Map, or a service mesh tells one process where another
process is. Restate registration discovers which named services and handlers an
endpoint implements, their types, schemas, protocol versions, and invocation
settings; Restate then routes durable calls to the correct deployment revision.

## Local bootstrap

After `make run`, `make setup-local` performs three operations:

1. Creates the Kafka topic with `rpk` if it does not exist.
2. `POST /deployments` registers `http://host.docker.internal:9080` with the
   Restate Admin API. The container hostname matters: `localhost:9080` inside
   the Restate container would point back to Restate, not the host Go process.
3. Lists existing subscriptions, then creates the source/sink pair only when it
   is absent.

`config/restate.toml` also assigns a stable local node name. Without it, Docker
container recreation changes the default hostname and Restate correctly refuses
to attach the old node's persistent volume.

The implementation is in `cmd/local-setup` and `internal/restateadmin`. It uses
`force: true` because local endpoint code changes in place. Do not copy that
policy blindly into production: immutable revisions let in-flight durable
invocations finish on the code version where they started.

Inspect the registry directly:

```bash
curl localhost:9070/deployments
curl localhost:9070/subscriptions
```

The equivalent CLI exploration is:

```bash
restate deployments list
restate services list
```

## Production mapping

| Environment | Deployment address | Network discovery | Restate discovery |
| --- | --- | --- | --- |
| Local Docker | `host.docker.internal:9080` | Docker host mapping | Admin API registration |
| ECS/Fargate | Internal load balancer or service URL | Cloud Map/DNS | Register stable or immutable endpoint |
| EKS | Kubernetes Service URL | Kubernetes DNS | Register endpoint/revision |
| AWS Lambda | Versioned function ARN | Lambda control plane | Register ARN and invoker role |

For Lambda, register numbered versions rather than `$LATEST`. For containers,
prefer immutable deployment URLs or revisions. Existing durable invocations are
pinned to their deployment; new invocations route to the latest compatible
service revision.

The Admin API has operational power and should not be public in production.
Restrict it to trusted automation/operators, and enable Restate request identity
validation if service endpoints are reachable by untrusted callers.
