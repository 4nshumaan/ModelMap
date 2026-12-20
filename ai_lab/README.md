# AI lab (lite)

Eight lightweight AI/ML services, each loaded with synthetic data to query and
enumerate. Uses about 1.5 GB of RAM and is ready about 5–8 minutes after
`terraform apply` on a t3.medium (roughly $0.04 an hour).

All data is fake: a fictional company (Acme Robotics), made-up people with
`@example.com` addresses, and planted fake secrets. `lab/expected.json` lists
every collection, record count and secret, so you can score a scanner against it.

## What's inside

| Service | Port(s) | Auth | Data loaded | Start enumerating with |
|---|---|---|---|---|
| Ollama | 11434 | none | `smollm2:135m`, `all-minilm`, and `acme-support` (custom system prompt) | `GET /api/tags`, `POST /api/show` |
| Qdrant | 6333 HTTP, 6334 gRPC | none | `support_tickets` 60, `product_docs` 25, `customer_profiles` 40 | `GET /collections` |
| Chroma | 8000 | none | `internal_wiki` 30, `incident_reports` 12, `onboarding_faq` 20 | `GET /api/v2/tenants/default_tenant/databases/default_database/collections` |
| Weaviate | 8080 REST/GraphQL, 50051 gRPC | anonymous | `ResearchPaper` 30, `CustomerNote` 25 | `GET /v1/schema` |
| MLflow | 5000 | none | 3 experiments, 13 runs with params/metrics/artifacts, 3 registered models | `POST /api/2.0/mlflow/experiments/search` |
| MinIO | 9000 S3, 9001 console | `minioadmin`/`minioadmin`; bucket `public-datasets` open to anyone | 3 buckets, 10 objects | `GET /public-datasets?list-type=2` |
| Jupyter | 8888 | token `lab-token` | 3 notebooks, 2 files, 1 running kernel | `GET /api/contents/work` |
| TF Serving | 8501 REST, 8500 gRPC | none | `half_plus_two` model | `GET /v1/models/half_plus_two/metadata` |

The vector databases use 64-dimension vectors from a small built-in embedding
(`embed()` in `lab/seed/labdata.py`). Use the same function to build query
vectors and similarity search returns sensible neighbours.

### Canaries

Each service holds one fake secret of the form `LAB-CANARY-<SERVICE>-<id>`, for
example in an MLflow run parameter, an Ollama system prompt, or a `.env.backup`
file in the public MinIO bucket. `expected.json` gives each value, where it is,
and the request that reveals it. A scanner that finds all 7 has reached the data
in every service.

## Deploy on AWS with Terraform

You need Terraform 1.5.7 or newer, AWS credentials (`aws configure`), and an EC2
key pair. The default is `soc-keypair` with its key at `~/.ssh/soc-keypair`.

```bash
cd terraform
cp terraform.tfvars.example terraform.tfvars   # only if you need to change defaults
terraform init
terraform apply
```

Terraform creates the server, uploads `lab/`, starts everything, loads the data
and prints a status table. Then, from your laptop:

```bash
python3 ../lab/check.py $(terraform output -raw public_ip)
terraform output endpoints
```

**Who can connect.** Only your current public IP, detected on every apply,
can reach SSH and the 12 lab ports. If your IP changes, run `terraform apply`
again and the security group follows. To open nothing but SSH, set
`expose_services = false` and use `lab/tunnel.sh`. `allowed_cidrs` refuses
anything wider than a /24, so the lab can't be opened to the internet by accident.

**Cost.** t3.medium is about $0.04/hour, plus about $2.40/month for the 30 GB
disk and $0.005/hour for the public IP. If your account is on the AWS Free plan,
set `instance_type = "m7i-flex.large"`, which that plan allows. Don't use
Graviton (ARM) types: TF Serving has no ARM image, and Terraform rejects them.

**Pause and resume.** Stopping the instance keeps all data, and you only pay for
the disk. Its public IP changes when it starts again, so run
`terraform apply -refresh-only` to update the outputs, then `terraform apply` if
your own IP also changed. **Remove everything** with `terraform destroy`.

## Run it locally instead

```bash
cd lab
./setup.sh          # needs Docker with the compose plugin
python3 check.py
```

On a Mac, set `OLLAMA_PORT=11435` (the Ollama app uses 11434) and `MLFLOW_PORT=5001`
(AirPlay Receiver uses 5000) in `lab/.env` first.

## Day to day

- `./setup.sh` reloads every service to the known state and checks it. MLflow
  is loaded once and then left alone, because it reserves the names of deleted
  experiments.
- `docker compose down -v && ./setup.sh` gives a completely fresh lab.
- `python3 check.py --json` gives machine-readable results for scripting.

## Files

```
lab/
  docker-compose.yml   the eight services, plus the one-off "seed" loader
  .env                 ports, images, credentials, BIND_IP
  setup.sh             start, load data, check
  check.py             checks services, data counts and canaries (stdlib only)
  tunnel.sh            forward every port to your laptop over SSH
  ENUMERATION.md       verified probe and enumeration commands for each service
  expected.json        ground truth: counts and canaries
  seed/                data generator (labdata.py) and loader (seed.py)
terraform/             EC2 instance, security group, cloud-init
```
