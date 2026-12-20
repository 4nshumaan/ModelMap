# Probing and enumerating the lab services

Every command below was run against real servers loaded with this lab's data,
and the responses shown are what came back (shortened). Exceptions are marked.

Versions tested: Ollama 0.32.15 · Qdrant 1.20.2 · Chroma 1.5.9 · Weaviate 1.39.2 ·
MLflow 3.18.0 · MinIO RELEASE.2025-10-15 · Jupyter Server 2.21.1 (JupyterLab 4.6.6).
TF Serving could not be run in the test environment; its section is checked
against the official REST API documentation only.

The lab pulls `latest` images, so exact version strings may differ, but the
endpoints and response shapes are the same.

```bash
H=SERVER_IP          # or 127.0.0.1 through tunnel.sh
```

Add `| python3 -m json.tool` to any JSON command to pretty-print it.

---

## Quick fingerprint table

One unauthenticated request per port tells you what's running:

| Port | Request | Identifying response |
|---|---|---|
| 11434 | `GET /` | `Ollama is running` (text/plain) |
| 6333 | `GET /` | `{"title":"qdrant - vector search engine","version":"1.20.2",...}` |
| 8000 | `GET /api/v2/heartbeat` | `{"nanosecond heartbeat":...}` |
| 8080 | `GET /v1/meta` | `{"hostname":...,"modules":{...},"version":"1.39.2"}` |
| 5000 | `GET /version` | `3.18.0`, and `GET /health` returns `OK` |
| 9000 | `HEAD /` | `Server: MinIO` header |
| 9001 | `GET /` | `<title>MinIO Console` |
| 8888 | `GET /api` | `{"version": "2.21.1"}` (no token needed) |
| 8501 | `GET /v1/models/x` | 404 `{"error": "Servable not found for request: Latest(x)"}` (docs) |

---

## Ollama (11434), no authentication

```bash
curl http://$H:11434/                     # Ollama is running
curl http://$H:11434/api/version          # {"version":"0.32.15"}
curl http://$H:11434/api/tags             # every model: name, size, digest, family, quantization
curl http://$H:11434/v1/models            # same list, OpenAI-compatible format
curl http://$H:11434/api/ps               # models currently loaded in memory
curl http://$H:11434/api/show -d '{"model":"acme-support"}'
```

`/api/show` returns `modelfile`, `system`, `template`, `parameters`,
`model_info`, `capabilities` and `tensors`. The `system` field is the model's
system prompt:

```
You are the Acme Robotics support assistant. ... the 30% retention discount code is LAB-CANARY-OLLAMA-...
```

Findings to report rather than test: anyone can also call `/api/generate` (which
loads the model, after which it appears in `/api/ps`), `/api/pull` and
`/api/create`. `/api/pull` accepted an unauthenticated request in testing.

## Qdrant (6333 HTTP, 6334 gRPC), no API key set

```bash
curl http://$H:6333/                                   # title, version, commit
curl http://$H:6333/collections                        # {"result":{"collections":[{"name":"customer_profiles"},...]}}
curl http://$H:6333/collections/support_tickets        # points_count: 60, vectors: size 64, Cosine
curl http://$H:6333/collections/support_tickets/points/scroll \
  -H 'Content-Type: application/json' -d '{"limit":100,"with_payload":true}'
curl http://$H:6333/telemetry                          # "collections":{"number_of_collections":3}
curl http://$H:6333/metrics                            # Prometheus, app_info{name="qdrant",version="1.20.2"}
curl http://$H:6333/aliases                            # {"result":{"aliases":[]}}
curl http://$H:6333/collections/support_tickets/snapshots   # existing snapshots (none)
curl http://$H:6333/cluster                            # {"result":{"status":"disabled"}}
```

`scroll` pages through every point with its payload (ticket subject, body,
customer e-mail). Ticket 5018 holds the canary. A made-up `api-key` header is
ignored (HTTP 200), which confirms no key is configured.

## Chroma (8000), no authentication

```bash
curl http://$H:8000/api/v2/heartbeat          # {"nanosecond heartbeat":...}
curl http://$H:8000/api/v2/version            # "1.0.0" (the API version, not the package version)
curl http://$H:8000/api/v2/auth/identity      # {"user_id":"","tenant":"default_tenant","databases":["default_database"]}
curl http://$H:8000/api/v2/tenants/default_tenant/databases
C=http://$H:8000/api/v2/tenants/default_tenant/databases/default_database
curl $C/collections_count                     # 3
curl $C/collections                           # names, ids, metadata, index config
curl $C/collections/internal_wiki             # a collection can be looked up by name...
curl $C/collections/<id>/count                # ...but count/get need its id: 30
curl $C/collections/<id>/get -H 'Content-Type: application/json' \
  -d '{"limit":100,"include":["documents","metadatas"]}'
curl http://$H:8000/openapi.json              # full API description ("title":"chroma-frontend")
```

`/api/v2/auth/identity` is the best starting point: it names the tenant and
databases to enumerate. Count and get by name fail with HTTP 400
`Collection ID is not a valid UUIDv4`, so take the `id` from the collection list. Old clients get HTTP 410 from `/api/v1/heartbeat`
(`"The v1 API is deprecated. Please use /v2 apis"`), which also fingerprints a
1.x server. The canary is in record `wiki-001` of `internal_wiki`.

## Weaviate (8080 REST/GraphQL, 50051 gRPC), anonymous access

```bash
curl http://$H:8080/v1/meta                       # version and enabled modules
curl http://$H:8080/v1/schema                     # every class with its properties
curl "http://$H:8080/v1/nodes?output=verbose"     # per-class shards with objectCount
curl "http://$H:8080/v1/objects?class=CustomerNote&limit=100"
curl http://$H:8080/v1/graphql -H 'Content-Type: application/json' \
  -d '{"query":"{ Aggregate { CustomerNote { meta { count } } } }"}'          # 25
curl http://$H:8080/v1/graphql -H 'Content-Type: application/json' \
  -d '{"query":"{ Get { CustomerNote(limit: 100) { customerId text } } }"}'
curl http://$H:8080/v1/.well-known/openid-configuration   # 404 = no OIDC login configured
```

`GET /` returns HTTP 301 with `{"links":{"href":"/v1",...}}`, another
fingerprint. The canary is in a `CustomerNote` object's `text`.

## MLflow (5000), no authentication

```bash
curl http://$H:5000/health                        # OK
curl http://$H:5000/version                       # 3.18.0
M=http://$H:5000/api/2.0/mlflow
curl "$M/experiments/search?max_results=100"      # ids, names, tags, artifact locations
curl "$M/experiments/get-by-name?experiment_name=fraud-detection"
curl $M/runs/search -H 'Content-Type: application/json' \
  -d '{"experiment_ids":["1"],"max_results":100}'           # params, metrics, tags, run ids
curl "$M/artifacts/list?run_id=<run_id>"                    # model_card.md, model/
curl "$M/artifacts/list?run_id=<run_id>&path=model"         # model/model.json
curl "http://$H:5000/get-artifact?path=model_card.md&run_uuid=<run_id>"   # downloads the file
curl "$M/registered-models/search?max_results=100"
curl "$M/model-versions/search?filter=name%3D%27fraud-classifier%27"
curl "$M/registered-models/alias?name=fraud-classifier&alias=champion"     # version 2
```

The UI's `/ajax-api/2.0/mlflow/...` paths answer the same requests. Search
runs by parameter to find leaked secrets, for example
`"filter":"params.warehouse_password != ''"`. The canary is that parameter's
value.

MLflow checks the `Host` header. A name it doesn't allow gets HTTP 403
`Invalid Host header - possible DNS rebinding attack detected`. When deployed
with Terraform the lab allows any host, so the public IP works.

## MinIO (9000 S3 API, 9001 console)

```bash
curl -sI http://$H:9000/                          # Server: MinIO
curl http://$H:9000/                              # 403 <Code>AccessDenied</Code> (anonymous)
curl -o /dev/null -w '%{http_code}\n' http://$H:9000/minio/health/live      # 200, no auth
curl http://$H:9000/minio/v2/metrics/cluster      # 403: metrics need credentials
curl "http://$H:9000/public-datasets?list-type=2" # anonymous listing works: 3 keys
curl http://$H:9000/public-datasets/.env.backup   # OPENAI_API_KEY=LAB-CANARY-MINIO-...
curl "http://$H:9000/ml-models?list-type=2"       # 403 AccessDenied: private

# default credentials, signed with curl's built-in AWS SigV4 support
S=(--aws-sigv4 "aws:amz:us-east-1:s3" --user minioadmin:minioadmin)
curl "${S[@]}" http://$H:9000/                         # all buckets
curl "${S[@]}" "http://$H:9000/ml-models?list-type=2"  # private bucket contents
curl "${S[@]}" "http://$H:9000/public-datasets?policy" # the policy that makes it public
curl http://$H:9001/api/v1/login                  # {"loginStrategy":"form",...} (console)
```

A wrong password returns 403 `SignatureDoesNotMatch`, which tells a failed
login apart from AccessDenied.

**Bucket names can't be guessed anonymously on this version.** A private bucket
and a bucket that doesn't exist both return 403 AccessDenied, to GET and HEAD
alike, so without credentials only public buckets with known names are visible.

## Jupyter (8888), token `lab-token`

Without a token:

```bash
curl http://$H:8888/api                 # {"version": "2.21.1"}: fingerprint, no auth needed
curl http://$H:8888/api/status          # 403 {"message": "Forbidden", "reason": null}
curl http://$H:8888/api/contents        # 403, same for a wrong token
```

`GET /` redirects to `/lab`, and the login page title is `Jupyter Server`.

With the token, as a header or `?token=` in the URL:

```bash
J=(-H "Authorization: token lab-token")
curl "${J[@]}" http://$H:8888/api/status          # {"connections":0,"kernels":1,...}
curl "${J[@]}" http://$H:8888/api/contents/work   # directory listing; recurse into each "directory"
curl "${J[@]}" http://$H:8888/api/contents/work/projects/fraud-detection/02-train-model.ipynb
curl "${J[@]}" http://$H:8888/api/kernels         # running kernels
curl "${J[@]}" http://$H:8888/api/sessions
curl "${J[@]}" http://$H:8888/api/kernelspecs     # includes the Python path on the server
curl "${J[@]}" http://$H:8888/api/terminals
curl "${J[@]}" http://$H:8888/api/me              # identity and permissions
```

Notebook content comes back as JSON, so secrets in code cells are plain text.
The canary is a database URL in `02-train-model.ipynb`. A valid token also
gives kernel and terminal access, which means code execution on the server.
Report that as the finding; there's no need to exercise it.

## TF Serving (8501 REST, 8500 gRPC), no authentication (documentation only)

```bash
curl http://$H:8501/v1/models/half_plus_two            # model_version_status: version "123", state AVAILABLE
curl http://$H:8501/v1/models/half_plus_two/metadata   # signature: input and output tensors
curl http://$H:8501/v1/models/nonexistent              # 404 {"error": "Servable not found for request: Latest(nonexistent)"}
```

There is no endpoint that lists models, so a scanner has to guess names. The
"Servable not found" error tells it guesses apart from other HTTP servers.
`/versions/<n>` or `/labels/<label>` can follow the model name.

---

## Checking your own scanner

`python3 check.py --json` prints what the lab holds; `expected.json` lists every
collection, count and the 7 canaries with the request that reveals each. Each
canary is stored in exactly one service, so finding it proves your scanner read
that service's data.
