#!/usr/bin/env bash
# Run on your laptop. Forwards every lab port on the server to localhost over
# SSH, so nothing on the server needs to be open to the internet.
#   ./tunnel.sh ubuntu@SERVER_IP ~/.ssh/your-key
# Leave it running; Ctrl+C closes the tunnel.
set -euo pipefail
cd "$(dirname "$0")"
set -a; . ./.env; set +a

[ $# -ge 1 ] || { echo "Usage: $0 ubuntu@SERVER_IP [path/to/ssh-key]"; exit 1; }
target=$1
key=${2:-}

# Two ports a Mac usually has in use: 5000 (AirPlay Receiver) and 11434 (the Ollama app)
MLFLOW_LOCAL=5001
OLLAMA_LOCAL=11435

args=(-N -o ServerAliveInterval=30 -o ExitOnForwardFailure=no)
for v in QDRANT_PORT QDRANT_GRPC_PORT CHROMA_PORT WEAVIATE_PORT WEAVIATE_GRPC_PORT MINIO_PORT \
         MINIO_CONSOLE_PORT JUPYTER_PORT TFSERVING_GRPC_PORT TFSERVING_REST_PORT; do
  p=${!v}
  args+=(-L "$p:127.0.0.1:$p")
done
args+=(-L "$MLFLOW_LOCAL:127.0.0.1:$MLFLOW_PORT" -L "$OLLAMA_LOCAL:127.0.0.1:$OLLAMA_PORT")
if [ -n "$key" ]; then args+=(-i "$key"); fi

echo "Forwarding the lab to localhost. Every service keeps its port, except:"
echo "  MLflow -> localhost:$MLFLOW_LOCAL    Ollama -> localhost:$OLLAMA_LOCAL"
echo "Check it from another terminal:"
echo "  MLFLOW_PORT=$MLFLOW_LOCAL OLLAMA_PORT=$OLLAMA_LOCAL python3 check.py 127.0.0.1"
echo "Ctrl+C closes the tunnel. 'bind: Address already in use' means that one port is busy here."
exec ssh "${args[@]}" "$target"
