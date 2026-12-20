provider "aws" {
  region = var.aws_region

  default_tags {
    tags = {
      Project   = var.name
      ManagedBy = "terraform"
    }
  }
}

# Your current public IP, used when allowed_cidrs is empty. Re-run
# `terraform apply` after your IP changes and the security group follows.
data "http" "my_ip" {
  count = length(var.allowed_cidrs) == 0 ? 1 : 0
  url   = "https://checkip.amazonaws.com"
}

locals {
  allowed_cidrs = (length(var.allowed_cidrs) > 0 ? var.allowed_cidrs
  : ["${trimspace(data.http.my_ip[0].response_body)}/32"])

  # Must match the ports in lab/.env
  lab_ports = {
    ollama         = 11434
    qdrant         = 6333
    qdrant_grpc    = 6334
    chroma         = 8000
    weaviate       = 8080
    weaviate_grpc  = 50051
    mlflow         = 5000
    minio          = 9000
    minio_console  = 9001
    jupyter        = 8888
    tfserving_grpc = 8500
    tfserving_rest = 8501
    # Added services (host ports; see lab/.env for the standard-vs-remapped note)
    triton_http        = 8003
    triton_grpc        = 8001
    triton_metrics     = 8002
    torchserve_infer   = 8180
    torchserve_mgmt    = 8081
    torchserve_metrics = 8082
    ray_dashboard      = 8265
    milvus             = 19530
    milvus_metrics     = 9091
  }

  ingress = merge(
    { for c in local.allowed_cidrs : "ssh ${c}" => { cidr = c, port = 22, name = "ssh" } },
    var.expose_services ? {
      for pair in setproduct(local.allowed_cidrs, keys(local.lab_ports)) :
      "${pair[1]} ${pair[0]}" => { cidr = pair[0], port = local.lab_ports[pair[1]], name = pair[1] }
    } : {}
  )

  lab_dir = "${path.module}/../lab"

  # Listen on all interfaces (the security group still limits who gets in),
  # and let MLflow answer requests addressed to the public IP.
  expose_cmd = (var.expose_services
    ? "sed -i -e 's/^BIND_IP=.*/BIND_IP=0.0.0.0/' -e 's/^MLFLOW_ALLOWED_HOSTS=.*/MLFLOW_ALLOWED_HOSTS=*/' .env"
  : "true")
}

data "aws_ami" "ubuntu" {
  most_recent = true
  owners      = ["099720109477"] # Canonical

  filter {
    name   = "name"
    values = ["ubuntu/images/hvm-ssd-gp3/ubuntu-noble-24.04-amd64-server-*"]
  }

  filter {
    name   = "virtualization-type"
    values = ["hvm"]
  }
}

data "aws_vpc" "default" {
  default = true
}

# Some zones don't offer every instance type (us-east-1e has no t3, for example),
# so only pick default subnets in zones that do.
data "aws_ec2_instance_type_offerings" "zones" {
  location_type = "availability-zone"

  filter {
    name   = "instance-type"
    values = [var.instance_type]
  }
}

data "aws_subnets" "default" {
  filter {
    name   = "vpc-id"
    values = [data.aws_vpc.default.id]
  }

  filter {
    name   = "default-for-az"
    values = ["true"]
  }

  filter {
    name   = "availability-zone"
    values = data.aws_ec2_instance_type_offerings.zones.locations
  }
}

resource "aws_security_group" "lab" {
  name_prefix = "${var.name}-"
  description = "AI lab: SSH and lab ports from allowed IPs only"
  vpc_id      = data.aws_vpc.default.id

  tags = {
    Name = "${var.name}-sg"
  }

  lifecycle {
    create_before_destroy = true
  }
}

resource "aws_vpc_security_group_ingress_rule" "lab" {
  for_each = local.ingress

  security_group_id = aws_security_group.lab.id
  cidr_ipv4         = each.value.cidr
  from_port         = each.value.port
  to_port           = each.value.port
  ip_protocol       = "tcp"
  description       = "${each.value.name} from ${each.value.cidr}"
}

resource "aws_vpc_security_group_egress_rule" "all" {
  security_group_id = aws_security_group.lab.id
  cidr_ipv4         = "0.0.0.0/0"
  ip_protocol       = "-1"
  description       = "Outbound for packages, container images and models"
}

resource "aws_instance" "lab" {
  ami                         = data.aws_ami.ubuntu.id
  instance_type               = var.instance_type
  subnet_id                   = sort(data.aws_subnets.default.ids)[0]
  key_name                    = var.ssh_key_name
  vpc_security_group_ids      = [aws_security_group.lab.id]
  associate_public_ip_address = true
  user_data                   = file("${path.module}/cloud-init.yaml")
  user_data_replace_on_change = true

  metadata_options {
    http_endpoint = "enabled"
    http_tokens   = "required" # IMDSv2 only
  }

  root_block_device {
    volume_type           = "gp3"
    volume_size           = var.volume_size
    encrypted             = true
    delete_on_termination = true
  }

  tags = {
    Name = var.name
  }

  lifecycle {
    # A newer Ubuntu image shouldn't rebuild the lab on the next apply
    ignore_changes = [ami]

    precondition {
      condition     = length(data.aws_subnets.default.ids) > 0
      error_message = "No default subnet in a zone that offers ${var.instance_type}. Pick another instance_type or region."
    }
  }

  connection {
    type        = "ssh"
    user        = "ubuntu"
    host        = self.public_ip
    private_key = file(pathexpand(var.ssh_private_key))
    timeout     = "10m"
  }

  # The file provisioner needs the target directory to exist
  provisioner "remote-exec" {
    inline = ["mkdir -p /home/ubuntu/ai-lab-lite"]
  }

  provisioner "file" {
    source      = "${local.lab_dir}/"
    destination = "/home/ubuntu/ai-lab-lite"
  }

  provisioner "remote-exec" {
    inline = [
      "cloud-init status --wait > /dev/null || true",
      "command -v docker > /dev/null || { echo 'Docker failed to install: see /var/log/cloud-init-output.log'; exit 1; }",
      "cd /home/ubuntu/ai-lab-lite",
      "chmod +x setup.sh tunnel.sh check.py",
      local.expose_cmd,
      "sg docker -c ./setup.sh",
    ]
  }
}
