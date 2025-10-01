# Mini-Atlas

A simplified distributed database inspired by MongoDB Atlas. This repo currently provides a runnable skeleton with clear extension points for Raft, sharding, security, and metrics.

## Features (Skeleton)

- Go module (`go mod init mini-atlas`)
- Services: Router (HTTP), Shard node (HTTP + gRPC), Control Plane (HTTP)
- Minimal in-memory KV store
- Raft interfaces (no logic yet)
- Health endpoints at `/health` for all services
- Docker Compose: 3 shard nodes, 1 router, 1 control plane
- Makefile for build/test/run

## Project Layout

```
/cmd
  /router          # HTTP client API and request routing
  /shard           # shard node; HTTP health + gRPC server for internal comms
  /controlplane    # cluster metadata/control
/pkg
  /kvstore         # in-memory KV store
  /raft            # Raft interfaces (stubs)
  /shard           # shard metadata types
  /router          # router service wiring
  /security        # TLS/basic auth placeholders
  /metrics         # observability placeholders
  /logging         # basic stdout logger
/configs           # example YAML configs
/deploy            # docker-compose for local cluster
```

## Quickstart

### Prereqs

- Go 1.22+
- Docker + Docker Compose

### Local run (without containers)

```
make run-control &
make run-shard &
make run-router &
```

Check health:

```
curl -s localhost:8082/health
curl -s localhost:8081/health
curl -s localhost:8080/health
```

### Docker Compose cluster

```
make compose-up
# to stop
make compose-down
```

### Sample Requests via Router

- PUT a value:

```
curl -X PUT localhost:8080/kv/hello -d 'world'
```

- GET the value:

```
curl localhost:8080/kv/hello
```

Response:

```
{"key":"hello","value":"world"}
```

## Notes and TODOs

- Router currently serves a local in-memory store. Future work: route by shard key and forward to shard nodes via gRPC.
- Shard nodes expose HTTP `/health` and a gRPC server. Define and register gRPC services for replication and client ops.
- Raft module only defines interfaces. Implement Raft or integrate a library.
- Security and metrics packages are placeholders. Integrate TLS, basic auth, and metrics.

## Building

```
make build
```

## Testing

```
make test
```

## License

MIT
