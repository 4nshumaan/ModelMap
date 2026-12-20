# Built on the MLflow image the lab already pulls, so it adds almost nothing to download.
ARG MLFLOW_IMAGE=ghcr.io/mlflow/mlflow:latest
FROM ${MLFLOW_IMAGE}
RUN pip install --no-cache-dir boto3 requests
WORKDIR /seed
COPY labdata.py seed.py ./
ENTRYPOINT ["python", "-u", "seed.py"]
