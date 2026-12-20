locals {
  ip   = aws_instance.lab.public_ip
  host = var.expose_services ? aws_instance.lab.public_ip : "localhost"
}

output "public_ip" {
  description = "Changes after every stop/start: run `terraform apply -refresh-only` to update it."
  value       = local.ip
}

output "ssh" {
  value = "ssh -i ${var.ssh_private_key} ubuntu@${local.ip}"
}

output "allowed_cidrs" {
  description = "Who can reach the server."
  value       = local.allowed_cidrs
}

output "check_from_laptop" {
  description = "Checks every service, its data and the canaries."
  value = (var.expose_services
    ? "python3 ../lab/check.py ${local.ip}"
  : "../lab/tunnel.sh ubuntu@${local.ip} ${var.ssh_private_key}   then: cd ../lab && MLFLOW_PORT=5001 OLLAMA_PORT=11435 python3 check.py 127.0.0.1")
}

output "endpoints" {
  description = "Where to start enumerating each service (via tunnel.sh when expose_services = false)."
  value = {
    ollama        = "http://${local.host}:11434/api/tags"
    qdrant        = "http://${local.host}:6333/collections"
    chroma        = "http://${local.host}:8000/api/v2/tenants/default_tenant/databases/default_database/collections"
    weaviate      = "http://${local.host}:8080/v1/schema"
    mlflow        = "http://${local.host}:5000"
    minio_public  = "http://${local.host}:9000/public-datasets?list-type=2"
    minio_console = "http://${local.host}:9001"
    jupyter       = "http://${local.host}:8888/lab (token in lab/.env)"
    tfserving     = "http://${local.host}:8501/v1/models/half_plus_two"
    torchserve    = "http://${local.host}:8081/models (management API, no auth)"
    ray           = "http://${local.host}:8265/api/jobs/ (Jobs API)"
    milvus        = "${local.host}:19530 gRPC  /  http://${local.host}:9091/healthz"
    triton        = "http://${local.host}:8003/v2/models (only with COMPOSE_PROFILES=heavy)"
  }
}
