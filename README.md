# ModelMap

ModelMap is a native Go CLI for finding exposed AI services and unsafe unauthenticated endpoints. Service knowledge lives in declarative YAML rules, so new services can be added without recompiling the engine.

## Quick start

Only scan systems you own or are explicitly authorized to assess.

```sh
git clone https://github.com/4nshumaan/modelmap.git
cd modelmap
go run ./cmd/modelmap scan --authorized localhost
```

ModelMap probes the built-in AI and data-service rule catalog and reports both inventory and security findings. To limit the scan to specific ports:

```text
go run ./cmd/modelmap scan --authorized --ports 5000,8000,11434 localhost
```

To start the local MLflow lab:

```sh
docker compose up -d
GO111MODULE=on go run ./cmd/modelmap scan --authorized localhost:5000
docker compose down
```

## Recon validation lab

The repository includes a broader, isolated lab in
[`docker-compose.lab.yml`](docker-compose.lab.yml). It is intended only for
systems you own or are explicitly authorized to assess. The default Compose
profile starts the CPU-friendly core services (MLflow, Qdrant, Weaviate,
MinIO, and Jupyter):

```sh
docker compose -f docker-compose.lab.yml up -d
```

If port `5000` is already in use on your host, choose another host port while
keeping MLflow's container port unchanged:

```sh
MLFLOW_HOST_PORT=5001 docker compose -f docker-compose.lab.yml up -d
go run ./cmd/modelmap scan --authorized localhost:5001
```

`MLFLOW_HOST_PORT` only changes the host-side port. The default remains
`5000`, and the other lab services are unaffected.

The complete profile adds Triton, TensorFlow Serving, TorchServe, Ollama,
vLLM, Ray, Milvus, Kubeflow Pipelines, and Prometheus. Some of these images
are large and may require an NVIDIA runtime or a local model fixture:

```sh
docker compose -f docker-compose.lab.yml --profile all up -d
./scripts/check-lab.sh
docker compose -f docker-compose.lab.yml --profile all down -v
```

Host ports are intentionally remapped where upstream services conflict:
Weaviate uses `8083`, vLLM uses `8003`, and the Compose Kubeflow endpoint uses
`8084`. The canonical target list is
[`lab/targets.local`](lab/targets.local); use it instead of scanning every
default port on localhost. The lab profile is intentionally vulnerable for
finding validation: anonymous MLflow, Weaviate, Jupyter, MinIO, and service
metadata endpoints are not production configurations. The `minio` lab service
uses the current RustFS S3-compatible image because the former `minio/minio`
Docker Hub image is no longer available; its service name, S3 ports, console
port, and MinIO-compatible health endpoint are retained for rule validation.

The Kubeflow Pipelines entry in this recon lab is a lightweight protocol
fixture that preserves the documented API path; deploy the upstream Kubeflow
Pipelines manifests separately when testing the full control plane, identity,
metadata, and execution services.

### Kubernetes

The Kubernetes deployment is namespace-scoped and uses ClusterIP services by
default. Apply the CPU/base profile to an authorized cluster:

```sh
kubectl apply -k deploy/kubernetes
kubectl -n modelmap-lab get pods
```

For nodes labeled `accelerator=nvidia`, use the optional GPU overlay:

```sh
kubectl apply -k deploy/kubernetes/gpu
```

For a deny-by-default validation profile, use the hardened overlay instead of
the vulnerable base:

```sh
kubectl apply -k deploy/kubernetes/hardened
```

The hardened profile disables anonymous Weaviate access and blocks pod ingress;
add service-specific authentication, TLS, and policy configuration before
using it as a production security baseline.

Ingress is deliberately separate from the base deployment. Install an ingress
controller, review its allowlist and TLS policy, then apply
[`deploy/kubernetes/ingress.yaml`](deploy/kubernetes/ingress.yaml) only inside
an authorized network. Do not expose this lab directly to the public
internet. Remove the namespace and its persistent data when finished:

```sh
kubectl delete namespace modelmap-lab
```

The manifests pin service images and provide readiness checks, resource
boundaries where applicable, persistent volumes for stateful services, and an
ingress-deny network policy. Kubeflow Pipelines and GPU-backed serving
components should be sized and validated against the target cluster before
using them as production-like load fixtures.

JSON and SARIF output are available for automation:

```sh
go run ./cmd/modelmap scan --authorized --format json localhost:5000
go run ./cmd/modelmap scan --authorized --format sarif localhost:5000 > modelmap.sarif
```

For an approved authenticated assessment, credentials can be supplied without putting them on the command line:

```sh
MODEL_API_TOKEN=... go run ./cmd/modelmap scan --authorized \
  --bearer-token-env MODEL_API_TOKEN localhost
```

For file-based credentials, use `--bearer-token-file` or `--api-key-file`. Credentials are only held in memory and are not included in output.

The scanner supports bounded concurrency, retries, and timeouts:

```sh
go run ./cmd/modelmap scan --authorized --concurrency 64 --retries 1 \
  --timeout 3s 10.0.0.25
```

## Rule contract

Rules are YAML data under [`rules/`](rules/). The engine supports HTTP and TCP reachability probes, status matchers, JSON-path existence matchers, headers, extractors, and service-specific ports.

```yaml
id: mlflow-unauth
service: mlflow
ports: [5000]
protocol: http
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

Set `detect: true` for an inventory-only rule. A successful rule always creates an inventory record; rules without `detect: true` also create a security finding. Keep probes read-only and avoid credentials in YAML.

## Development

```sh
go test ./...
go vet ./...
go build -o modelmap ./cmd/modelmap
```

The scanner intentionally accepts explicit hosts and ports; CIDR expansion, live-host discovery, cloud discovery, Sigma rules, and the Envoy proxy are outside the current release. Future integrations should consume the versioned JSON/SARIF contracts or add output adapters rather than coupling to the probe engine.
