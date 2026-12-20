#!/usr/bin/env bash
# Starts the lab and loads its synthetic data, then checks everything.
# Safe to re-run: the data is reloaded to the same known state each time.
set -euo pipefail
cd "$(dirname "$0")"

say()  { printf '\033[1;34m==>\033[0m %s\n' "$*"; }
warn() { printf '\033[1;33m!! \033[0m %s\n' "$*"; }
die()  { printf '\033[1;31mxx \033[0m %s\n' "$*" >&2; exit 1; }

command -v docker >/dev/null || die "Docker not found. On Ubuntu: curl -fsSL https://get.docker.com | sudo sh"
docker info >/dev/null 2>&1   || die "Docker isn't running (or you need to be in the docker group)."
docker compose version >/dev/null 2>&1 || die "The 'docker compose' plugin is missing."
set -a; . ./.env; set +a

# TF Serving's sample model comes from the TensorFlow Serving repo's test data (~60 KB)
if [ ! -f models/half_plus_two/00000123/saved_model.pb ]; then
  say "Downloading the TF Serving sample model"
  tmp=$(mktemp -d)
  if git clone -q --depth 1 --filter=blob:none --sparse https://github.com/tensorflow/serving.git "$tmp/s" \
     && git -C "$tmp/s" sparse-checkout set tensorflow_serving/servables/tensorflow/testdata/saved_model_half_plus_two_cpu; then
    mkdir -p models/half_plus_two
    cp -R "$tmp/s/tensorflow_serving/servables/tensorflow/testdata/saved_model_half_plus_two_cpu/." models/half_plus_two/
  else
    warn "Couldn't download the TF Serving model; tfserving will keep restarting until it's there."
  fi
  rm -rf "$tmp"
fi

say "Pulling images (first run downloads several GB)"
# Pull before 'up' and retry: a fresh EC2 IP can hit a transient Docker Hub
# rate limit (HTTP 429), which otherwise surfaces later as a confusing
# "No such image" when 'up' tries to start a container that never got pulled.
pulled=false
for attempt in 1 2 3; do
  if docker compose pull; then pulled=true; break; fi
  warn "Image pull attempt $attempt failed (often a Docker Hub rate limit). Retrying in 30s..."
  sleep 30
done
$pulled || warn "Images still not all pulled. If this is a Docker Hub rate limit, run 'docker login' and re-run ./setup.sh, or wait and retry."

say "Starting services"
docker compose up -d

say "Building the data loader"
docker compose --profile seed build -q seed

say "Loading synthetic data (first run also downloads ~320 MB of Ollama models)"
if ! docker compose --profile seed run --rm seed; then
  warn "Some data didn't load (see above). The services are running; re-run ./setup.sh to retry."
fi

if command -v python3 >/dev/null; then
  say "Checking services and data"
  python3 check.py || true
fi
