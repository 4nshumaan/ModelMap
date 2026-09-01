# ModelMap

ModelMap is a native Go CLI for finding exposed AI services and unsafe unauthenticated endpoints. Service knowledge lives in declarative YAML rules, so new services can be added without recompiling the engine.

## Phase 0 quick start

Only scan systems you own or are explicitly authorized to assess.

```sh
git clone https://github.com/4nshumaan/modelmap.git
cd modelmap
go run ./cmd/modelmap scan --authorized localhost:5000
```

The initial rule reports:

```text
mlflow | unauthenticated | HIGH | AML.T0007 | localhost:5000
```

To start the local MLflow lab:

```sh
docker compose up -d
GO111MODULE=on go run ./cmd/modelmap scan --authorized localhost:5000
docker compose down
```

JSON output is available with `--format json`:

```sh
go run ./cmd/modelmap scan --authorized --format json localhost:5000
```

## Rule contract

Rules are YAML data under [`rules/`](rules/). The engine currently supports HTTP probes, status matchers, and JSON-path existence matchers.

```yaml
id: mlflow-unauth
service: mlflow
severity: high
atlas: AML.T0007
probe:
  type: http
  method: GET
  path: /api/2.0/mlflow/experiments/search
matchers:
  - status: 200
  - body-json: { path: "$.experiments", exists: true }
```

## Development

```sh
go test ./...
go vet ./...
go build -o modelmap ./cmd/modelmap
```

The current implementation is the Phase 0 walking skeleton. The planned next steps are the native AI-port scanner, broader YAML rule catalog, MLflow enumeration, SARIF output, release packaging, and fixture-backed validation. Cloud discovery, Sigma rules, and the Envoy proxy are intentionally outside v1.
