# backcorner

Minimal Go HTTP server with liveness and readiness endpoints.

## Run

```sh
go run .
```

The server listens on `:8080` by default. Override with `PORT`:

```sh
PORT=9090 go run .
```

## Endpoints

| Path      | Purpose   | Success         | Failure                    |
| --------- | --------- | --------------- | -------------------------- |
| `/healthz` | Liveness | `200 {"status":"ok"}` | –                     |
| `/livez`   | Liveness | `200 {"status":"ok"}` | –                     |
| `/readyz`  | Readiness | `200 {"status":"ok"}` | `503 {"status":"unavailable"}` |

Readiness flips to `503` as soon as a shutdown signal is received, so load
balancers can drain the instance while in-flight requests finish.

## Test

```sh
go test ./...
```
