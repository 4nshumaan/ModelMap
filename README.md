# ModelMap

ModelMap is a native Go CLI that scans a host for exposed **AI/ML services** and,
optionally, **enumerates** what an unauthenticated attacker could reach on them —
models, collections, buckets, notebooks, secrets, and remote-code-execution surface.

> ⚠️ **Only scan systems you own or are explicitly authorized to assess.**

## Build & run

```sh
git clone https://github.com/4nshumaan/ModelMap.git
cd ModelMap
go build -o modelmap ./cmd/modelmap

./modelmap -target 3.85.94.250                       # identify services only
./modelmap -target 3.85.94.250 -enumerate            # identify + enumerate
./modelmap -target 10.0.0.5 -mode full -enumerate    # scan all 65535 ports
```

### Flags

| Flag | Default | Meaning |
|------|---------|---------|
| `-target` | *(required)* | Host or IP to scan, e.g. `3.85.94.250` |
| `-mode` | `quick` | `quick` = known AI/ML ports; `full` = every port 1–65535 |
| `-enumerate` | `false` | After identifying a service, pull data / secrets / compromise surface |
| `-workers` | `100` | How many ports to check at the same time (higher = faster, more connections) |

`-workers` controls the concurrency of the port scan: ModelMap starts that many
goroutines that check ports in parallel. A `full` scan with a single worker would
take ~55 minutes; with 100+ workers it finishes in seconds. Raise it for speed,
lower it if a target or your network can't handle many simultaneous connections.

## What it detects

**Over HTTP** (`cmd/modelmap/detection/router.go`): Ollama, Qdrant, Chroma,
Weaviate, MLflow, MinIO (+ console), Jupyter, TensorFlow Serving, Ray, TorchServe.
Each service has a tiny `Check(body, header)` function keyed off a distinctive
response.

**Over gRPC** (`grpc.go`): TensorFlow Serving, Triton, Qdrant, Milvus — probed by
calling a known method and reading the gRPC status code.

**GraphQL** (`graphql.go`): any endpoint that answers a `{__typename}` probe like a
GraphQL server.

## What `-enumerate` reports

For each identified service, enumeration returns a structured `Finding`:

- **Items** — what was listed (models, collections, buckets, files), each with the
  URL where you can see it.
- **Secrets** — API keys / passwords / planted lab canaries found in the data, with
  their source URL.
- **Compromise** — what gives an attacker control (default credentials, open write
  endpoints, code-execution APIs). *ModelMap reports this surface; it never exercises
  it — no code is run on the target, no models are loaded.*
- **Notes** — anything else, including errors.

gRPC servers are enumerated with **server reflection** (lists every service) and
GraphQL with **introspection** (lists every query and mutation).

## Test lab — `ai_lab/`

The repo ships an isolated, deliberately-vulnerable lab so you can validate the
scanner against real services. It is **for systems you own only.**

- `ai_lab/terraform/` — Terraform that stands up one EC2 instance, opens the lab
  ports to your IP, and installs everything.
- `ai_lab/lab/` — the `docker-compose.yml`, `.env`, and seed data that run on the
  instance.

```sh
cd ai_lab/terraform
cp terraform.tfvars.example terraform.tfvars   # set your SSH key etc.
terraform init
terraform apply                                # prints the public IP + endpoints

# ...scan it...
./modelmap -target "$(terraform output -raw public_ip)" -enumerate

terraform destroy                              # ⚠️ do this when done — it bills hourly
```

The lab runs Ollama, Qdrant, Chroma, Weaviate, MLflow, MinIO, Jupyter, TF Serving,
TorchServe, Ray, and Milvus by default. **Triton** is large and opt-in:

```sh
COMPOSE_PROFILES=heavy docker compose up -d    # needs a bigger instance
```

The lab plants fake secrets of the form `LAB-CANARY-<SERVICE>-<HEXID>`; enumeration
succeeding means it recovered them (see `ai_lab/lab/expected.json`). `vLLM` and
`Kubeflow` are **not** in the lab — vLLM needs a GPU and Kubeflow needs Kubernetes.

## Development

```sh
go build -o modelmap ./cmd/modelmap
go vet ./cmd/modelmap/...
go test ./cmd/modelmap/detection/              # unit tests

# live tests run only when you point them at a deployed lab:
MODELMAP_LAB=<ip> go test ./cmd/modelmap/detection/ -run TestLiveLab -v
MODELMAP_LAB=<ip> go test ./cmd/modelmap/detection/ -run TestLiveEnumerate -v
```

## Contributing

Issues and pull requests are welcome — please read
[CONTRIBUTING.md](CONTRIBUTING.md) first. Open a bug report or feature request
from the [Issues](../../issues/new/choose) page (the templates there walk you
through what to include). ModelMap is a security tool: **only scan systems you
own or are authorized to assess**, and never put real target data or secrets in
an issue.

## License

[MIT](LICENSE) © 2026 Anshumaan Mishra.

## Layout

```
cmd/modelmap/
  logic.go            CLI entry point (flags, port scan, output)
  detection/          the scanner engine
    router.go         HTTP service registry
    <service>.go      one identify function per service
    enum.go           enumeration framework (Finding, helpers)
    enum_<service>.go one enumerator per service
    grpc.go graphql.go + enum_grpc.go enum_graphql.go
  helper/             HTTPS/HTTP connection helpers
ai_lab/               the test lab (Terraform + docker-compose)
```
