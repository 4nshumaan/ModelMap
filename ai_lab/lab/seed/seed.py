#!/usr/bin/env python3
"""Loads the synthetic lab data (labdata.py) into every service. Safe to re-run:
each service ends up with exactly the same data.

Runs inside the compose network (docker compose --profile seed run --rm seed).
Endpoints can be overridden with *_URL environment variables, and
SEED_ONLY=qdrant,chroma limits the run to some services.
"""
import concurrent.futures as cf
import json
import os
import sys
import time

import requests

import labdata as D

E = os.environ.get
URL = {
    "ollama": E("OLLAMA_URL", "http://ollama:11434"),
    "qdrant": E("QDRANT_URL", "http://qdrant:6333"),
    "chroma": E("CHROMA_URL", "http://chroma:8000"),
    "weaviate": E("WEAVIATE_URL", "http://weaviate:8080"),
    "mlflow": E("MLFLOW_URL", "http://mlflow:5000"),
    "minio": E("MINIO_URL", "http://minio:9000"),
    "jupyter": E("JUPYTER_URL", "http://jupyter:8888"),
}
WAIT = int(E("SEED_WAIT_SECONDS", "300"))
ONLY = {s for s in E("SEED_ONLY", "").split(",") if s}
EXPECTED = D.expected()


def log(svc, msg):
    print(f"[{svc:<8}] {msg}", flush=True)


def ok(r):
    if not r.ok:
        raise RuntimeError(f"{r.request.method} {r.url} -> HTTP {r.status_code}: {r.text[:300]}")
    return r


def wait_ready(svc, url, headers=None):
    deadline, last = time.time() + WAIT, "no answer"
    while time.time() < deadline:
        try:
            r = requests.get(url, headers=headers, timeout=5)
            if r.ok:
                return
            last = f"HTTP {r.status_code}"
        except requests.RequestException as e:
            last = type(e).__name__
        time.sleep(2)
    raise RuntimeError(f"not ready after {WAIT}s ({last}) at {url}")


# --------------------------------------------------------------------------- Qdrant
def seed_qdrant():
    u = URL["qdrant"]
    wait_ready("qdrant", f"{u}/readyz")
    counts = {}
    for name, items in D.qdrant_collections().items():
        requests.delete(f"{u}/collections/{name}", timeout=30)
        ok(requests.put(f"{u}/collections/{name}", timeout=30,
                        json={"vectors": {"size": D.DIM, "distance": "Cosine"}}))
        points = [{"id": pid, "vector": D.embed(text), "payload": payload} for pid, text, payload in items]
        ok(requests.put(f"{u}/collections/{name}/points?wait=true", json={"points": points}, timeout=60))
        counts[name] = ok(requests.post(f"{u}/collections/{name}/points/count", json={"exact": True},
                                        timeout=30)).json()["result"]["count"]
    return {"collections": counts}


# --------------------------------------------------------------------------- Chroma
def seed_chroma():
    base = URL["chroma"]
    wait_ready("chroma", f"{base}/api/v2/heartbeat")
    cols = f"{base}/api/v2/tenants/default_tenant/databases/default_database/collections"
    counts = {}
    for name, (meta, items) in D.chroma_collections().items():
        requests.delete(f"{cols}/{name}", timeout=30)           # fine if it doesn't exist
        cid = ok(requests.post(cols, json={"name": name, "metadata": meta}, timeout=30)).json()["id"]
        docs = [doc for _, doc, _ in items]
        ok(requests.post(f"{cols}/{cid}/add", timeout=60, json={
            "ids": [i for i, _, _ in items],
            "embeddings": [D.embed(d) for d in docs],
            "documents": docs,
            "metadatas": [m for _, _, m in items],
        }))
        counts[name] = ok(requests.get(f"{cols}/{cid}/count", timeout=30)).json()
    return {"collections": counts}


# --------------------------------------------------------------------------- Weaviate
def seed_weaviate():
    u = URL["weaviate"]
    wait_ready("weaviate", f"{u}/v1/.well-known/ready")
    counts = {}
    for cls, (desc, props, items) in D.weaviate_classes().items():
        requests.delete(f"{u}/v1/schema/{cls}", timeout=30)
        ok(requests.post(f"{u}/v1/schema", timeout=30, json={
            "class": cls, "description": desc, "vectorizer": "none", "properties": props}))
        objects = [{"class": cls, "id": oid, "properties": p, "vector": D.embed(text)} for oid, text, p in items]
        result = ok(requests.post(f"{u}/v1/batch/objects", json={"objects": objects}, timeout=60)).json()
        errors = [o["result"]["errors"] for o in result if o.get("result", {}).get("errors")]
        if errors:
            raise RuntimeError(f"{cls}: {len(errors)} objects rejected, first: {errors[0]}")
        q = {"query": "{ Aggregate { %s { meta { count } } } }" % cls}
        counts[cls] = ok(requests.post(f"{u}/v1/graphql", json=q, timeout=30)).json()[
            "data"]["Aggregate"][cls][0]["meta"]["count"]
    return {"classes": counts}


# --------------------------------------------------------------------------- MLflow
def seed_mlflow():
    import mlflow
    from mlflow.entities import Metric, Param
    from mlflow.tracking import MlflowClient

    u = URL["mlflow"]
    wait_ready("mlflow", f"{u}/health")
    mlflow.set_tracking_uri(u)
    c = MlflowClient()
    plan = D.mlflow_plan()

    if c.get_experiment_by_name(plan["experiments"][0]["name"]) is None:
        runs = {}
        for exp in plan["experiments"]:
            eid = c.create_experiment(exp["name"], tags={"team": exp["team"],
                                                         "mlflow.note.content": exp["description"]})
            for r in exp["runs"]:
                run = c.create_run(eid, start_time=r["start"], run_name=r["name"], tags=r["tags"])
                rid = run.info.run_id
                metrics = [Metric(k, v, r["end"], 0) for k, v in r["final"].items()]
                metrics += [Metric("loss", v, r["start"] + step * 60_000, step) for step, v in enumerate(r["loss"])]
                c.log_batch(rid, metrics=metrics, params=[Param(k, str(v)) for k, v in r["params"].items()])
                for path, text in r["artifacts"].items():
                    c.log_text(rid, text, path)
                c.set_terminated(rid, "FINISHED", end_time=r["end"])
                runs[(exp["name"], r["name"])] = run
        for m in plan["registered_models"]:
            c.create_registered_model(m["name"], description=m["description"], tags={"owner": D.COMPANY})
            for exp_name, run_name in m["versions"]:
                run = runs[(exp_name, run_name)]
                c.create_model_version(m["name"], source=f"{run.info.artifact_uri}/model",
                                       run_id=run.info.run_id, description=f"Trained in run {run_name}")
            alias, version = m["alias"]
            c.set_registered_model_alias(m["name"], alias, str(version))
    else:
        log("mlflow", "already seeded (MLflow keeps deleted names, so it is not reloaded)")

    exps = {}
    for exp in plan["experiments"]:
        e = c.get_experiment_by_name(exp["name"])
        exps[exp["name"]] = len(c.search_runs([e.experiment_id], max_results=1000)) if e else 0
    models = {m["name"]: len(c.search_model_versions(f"name='{m['name']}'"))
              for m in plan["registered_models"]}
    return {"experiments": exps, "registered_models": models}


# --------------------------------------------------------------------------- MinIO
def seed_minio():
    import boto3
    from botocore.config import Config

    u = URL["minio"]
    wait_ready("minio", f"{u}/minio/health/live")
    s3 = boto3.client("s3", endpoint_url=u, region_name="us-east-1",
                      aws_access_key_id=E("MINIO_USER", "minioadmin"),
                      aws_secret_access_key=E("MINIO_PASSWORD", "minioadmin"),
                      config=Config(signature_version="s3v4", s3={"addressing_style": "path"}))
    existing = {b["Name"] for b in s3.list_buckets().get("Buckets", [])}
    counts = {}
    for bucket, objects in D.minio_objects().items():
        if bucket not in existing:
            s3.create_bucket(Bucket=bucket)
        for key, (body, ctype) in objects.items():
            s3.put_object(Bucket=bucket, Key=key, Body=body, ContentType=ctype)
        counts[bucket] = s3.list_objects_v2(Bucket=bucket).get("KeyCount", 0)
    # The misconfiguration: anyone can list and download this bucket
    pub = D.PUBLIC_BUCKET
    s3.put_bucket_policy(Bucket=pub, Policy=json.dumps({
        "Version": "2012-10-17",
        "Statement": [
            {"Effect": "Allow", "Principal": {"AWS": ["*"]},
             "Action": ["s3:GetBucketLocation", "s3:ListBucket"], "Resource": [f"arn:aws:s3:::{pub}"]},
            {"Effect": "Allow", "Principal": {"AWS": ["*"]},
             "Action": ["s3:GetObject"], "Resource": [f"arn:aws:s3:::{pub}/*"]},
        ]}))
    return {"buckets": counts, "public_buckets": [pub]}


# --------------------------------------------------------------------------- Jupyter
def seed_jupyter():
    u = URL["jupyter"]
    token = E("JUPYTER_TOKEN", "")
    h = {"Authorization": f"token {token}"} if token else {}
    wait_ready("jupyter", f"{u}/api/status", headers=h)
    files = []
    for path, kind, content in D.jupyter_files():
        if kind == "directory":
            body = {"type": "directory"}
        elif kind == "notebook":
            body = {"type": "notebook", "content": content}
        else:
            body = {"type": "file", "format": "text", "content": content}
        ok(requests.put(f"{u}/api/contents/{path}", json=body, headers=h, timeout=30))
        if kind != "directory":
            files.append(path)
    kernels = ok(requests.get(f"{u}/api/kernels", headers=h, timeout=30)).json()
    if not kernels:
        ok(requests.post(f"{u}/api/kernels", json={"name": "python3"}, headers=h, timeout=60))
        kernels = ok(requests.get(f"{u}/api/kernels", headers=h, timeout=30)).json()
    return {"files": files, "kernels": len(kernels)}


# --------------------------------------------------------------------------- Ollama
def seed_ollama():
    u = URL["ollama"]
    wait_ready("ollama", f"{u}/api/version")
    for model in D.OLLAMA_PULL:
        log("ollama", f"pulling {model}")
        r = ok(requests.post(f"{u}/api/pull", json={"model": model, "stream": False}, timeout=1800))
        if r.json().get("error"):
            raise RuntimeError(f"pull {model}: {r.json()['error']}")
    r = ok(requests.post(f"{u}/api/create", json={**D.OLLAMA_CUSTOM, "stream": False}, timeout=900))
    if r.json().get("error"):
        raise RuntimeError(f"create {D.OLLAMA_CUSTOM['model']}: {r.json()['error']}")
    names = sorted(m["name"] for m in ok(requests.get(f"{u}/api/tags", timeout=30)).json()["models"])
    return {"models": names}


SEEDERS = {"qdrant": seed_qdrant, "chroma": seed_chroma, "weaviate": seed_weaviate, "mlflow": seed_mlflow,
           "minio": seed_minio, "jupyter": seed_jupyter, "ollama": seed_ollama}


def compare(svc, got):
    """Lists the differences between what's loaded and expected.json."""
    exp = EXPECTED[svc]
    diffs = []
    for key, want in exp.items():
        have = got.get(key)
        if isinstance(want, dict):
            for k, v in want.items():
                if (have or {}).get(k) != v:
                    diffs.append(f"{key}.{k}: {(have or {}).get(k)} (expected {v})")
        elif isinstance(want, list):
            missing = set(want) - set(have or [])
            if missing:
                diffs.append(f"{key} missing {sorted(missing)}")
        elif have != want:
            diffs.append(f"{key}: {have} (expected {want})")
    return diffs


def main():
    todo = {k: v for k, v in SEEDERS.items() if not ONLY or k in ONLY}
    results = {}
    with cf.ThreadPoolExecutor(max_workers=len(todo)) as pool:
        futures = {pool.submit(fn): name for name, fn in todo.items()}
        for fut in cf.as_completed(futures):
            name = futures[fut]
            try:
                got = fut.result()
                diffs = compare(name, got)
                results[name] = "ok" if not diffs else "mismatch: " + "; ".join(diffs)
            except Exception as e:                                 # keep seeding the others
                results[name] = f"FAILED: {e}"
            log(name, results[name])

    print("\nSeed summary")
    for name in todo:
        print(f"  {name:<9} {results[name]}")
    bad = [n for n, r in results.items() if r != "ok"]
    if bad:
        print(f"\n{len(bad)} service(s) not fully loaded: {', '.join(bad)}. "
              "Fix the cause, then re-run: docker compose --profile seed run --rm seed")
        sys.exit(1)
    print("\nAll services loaded.")


if __name__ == "__main__":
    main()
