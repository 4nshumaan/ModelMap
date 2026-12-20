variable "aws_region" {
  description = "AWS region to deploy into."
  type        = string
  default     = "us-east-1"
}

variable "name" {
  description = "Name for the instance and security group."
  type        = string
  default     = "ai-lab-lite"
}

variable "instance_type" {
  description = "x86 instance type. The default lab set uses about 4 GB of RAM; t3.large (8 GB) is enough. Add the Triton 'heavy' profile and you want t3.xlarge (16 GB)."
  type        = string
  default     = "t3.large"

  validation {
    # Graviton types (t4g, m7g, ...) are ARM, and TF Serving has no ARM image
    condition     = !can(regex("^([a-z]+[0-9]+[a-z-]*g[a-z-]*|a1)\\.", var.instance_type))
    error_message = "Use an x86 instance type such as t3.medium or m7i-flex.large: TF Serving has no ARM build."
  }
}

variable "volume_size" {
  description = "Root disk size in GB. The default service images need about 15 GB; add the Triton 'heavy' profile (~15 GB image) and you want 70+."
  type        = number
  default     = 50

  validation {
    condition     = var.volume_size >= 20
    error_message = "Use at least 20 GB."
  }
}

variable "ssh_key_name" {
  description = "Name of an existing EC2 key pair in this region."
  type        = string
  default     = "soc-keypair"
}

variable "ssh_private_key" {
  description = "Path to the private key for that key pair (Terraform uses it to install the lab)."
  type        = string
  default     = "~/.ssh/soc-keypair"
}

variable "allowed_cidrs" {
  description = "IPv4 ranges allowed to reach SSH and the lab. Empty = your current public IP, detected automatically."
  type        = list(string)
  default     = []

  validation {
    condition = length(var.allowed_cidrs) <= 3 && alltrue([
      for c in var.allowed_cidrs :
      can(cidrhost(c, 0)) && can(regex("^[0-9.]+/(2[4-9]|3[0-2])$", c))
    ])
    error_message = "Give at most 3 IPv4 ranges, each /24 or narrower (e.g. 203.0.113.7/32). Never 0.0.0.0/0: the lab has open, unauthenticated services."
  }
}

variable "expose_services" {
  description = "true = lab ports reachable from allowed_cidrs. false = SSH only; reach the lab with lab/tunnel.sh."
  type        = bool
  default     = true
}
