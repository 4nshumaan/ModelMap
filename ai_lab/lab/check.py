#!/usr/bin/env python3
"""Checks every lab service, the data loaded into it, and the planted canaries.

  python3 check.py               on the server (or wherever the lab runs)
  python3 check.py SERVER_IP     from another machine, e.g. your laptop
  python3 check.py --json        machine-readable output

Uses only the Python standard library. Exit code 0 means every service answered
and its data matches expected.json. Each check also shows how to enumerate that
service, so it doubles as a reference for your own scanner.
"""
import datetime
import hashlib
import hmac
import http.client as httpclient
import json
import os
import shutil
import socket
import subprocess
import sys
import urllib.error
import urllib.parse
import urllib.request
import xml.etree.ElementTree as ET

HERE = os.path.dirname(os.path.abspath(__file__))


def load_env(path):
    env = {}
    try:
        with open(path) as f:
            for line in f:
                line = line.strip()
                if not line or line.startswith("#") or "=" not in line:
                    continue
                k, v = line.split("=", 1)
                v = v.split(" #", 1)[0].strip().strip('"').strip("'")
                env[k.strip()] = v
    except FileNotFoundError:
        pass
    env.update({k: v for k, v in os.environ.items() if k in env})
    return env


ENV = load_env(os.path.join(HERE, ".env"))
with open(os.path.join(HERE, "expected.json")) as f:
    EXPECTED = json.load(f)
CANARIES = {c["service"]: c["value"] for c in EXPECTED["canaries"]}
PORT = lambda name, default: int(ENV.get(name, default))
OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))   # always connect directly


class Fail(Exception):
    pass


def http(method, url, body=None, headers=None, timeout=8, raw=False):
    data = None
    h = dict(headers or {})
    if body is not None:
        data = json.dumps(body).encode()
        h.setdefault("Content-Type", "application/json")
    req = urllib.request.Request(url, data=data, headers=h, method=method)
    try:
        with OPENER.open(req, timeout=timeout) as resp:
            payload = resp.read()
    except urllib.error.HTTPError as e:
        raise Fail(f"HTTP {e.code}")
    except urllib.error.URLError as e:
        r = e.reason
        if isinstance(r, ConnectionRefusedError):
            raise Fail("REFUSED")
        if isinstance(r, (socket.timeout, TimeoutError)):
            raise Fail("TIMEOUT")
        if isinstance(r, (ConnectionResetError, BrokenPipeError, ConnectionAbortedError)):
            raise Fail("DROPPED")
        raise Fail(str(r))
    except (socket.timeout, TimeoutError):
        raise Fail("TIMEOUT")
    except (ConnectionError, httpclient.HTTPException):
        # accepted, then closed without a reply: with Docker this usually means
        # the port is published but the container behind it is down or restarting
        raise Fail("DROPPED")
    if raw:
        return payload
    return json.loads(payload) if payload else None


def tcp_open(host, port, timeout=4):
    try:
        socket.create_connection((host, port), timeout=timeout).close()
        return True
    except OSError:
        return False


def diff_counts(kind, have, want):
    out = []
    for k, v in want.items():
        if have.get(k) != v:
            out.append(f"{kind} {k}: {have.get(k, 'missing')} (expected {v})")
    return out


# --------------------------------------------------------------------------- per-service checks
# Each returns (data summary, list of problems, canary found: True/False/None)

def check_ollama(base):
    names = sorted(m["name"] for m in http("GET", f"{base}/api/tags")["models"])
    problems = [f"model missing: {m}" for m in EXPECTED["ollama"]["models"] if m not in names]
    found = None
    if "acme-support:latest" in names:
        found = CANARIES["ollama"] in json.dumps(http("POST", f"{base}/api/show", {"model": "acme-support"}))
    return f"{len(names)} models: {', '.join(names)}", problems, found


def check_qdrant(base):
    names = [c["name"] for c in http("GET", f"{base}/collections")["result"]["collections"]]
    counts = {n: http("GET", f"{base}/collections/{n}")["result"]["points_count"] for n in names}
    found = None
    if "support_tickets" in names:
        page = http("POST", f"{base}/collections/support_tickets/points/scroll", {"limit": 500, "with_payload": True})
        found = CANARIES["qdrant"] in json.dumps(page)
    return (f"{len(names)} collections, {sum(counts.values())} points",
            diff_counts("collection", counts, EXPECTED["qdrant"]["collections"]), found)


def check_chroma(base):
    root = f"{base}/api/v2/tenants/default_tenant/databases/default_database/collections"
    cols = {c["name"]: c["id"] for c in http("GET", f"{root}?limit=100")}
    counts = {n: http("GET", f"{root}/{cid}/count") for n, cid in cols.items()}
    found = None
    if "internal_wiki" in cols:
        docs = http("POST", f"{root}/{cols['internal_wiki']}/get", {"include": ["documents"], "limit": 500})
        found = CANARIES["chroma"] in json.dumps(docs)
    return (f"{len(cols)} collections, {sum(counts.values())} records",
            diff_counts("collection", counts, EXPECTED["chroma"]["collections"]), found)


def check_weaviate(base):
    classes = [c["class"] for c in http("GET", f"{base}/v1/schema").get("classes", [])]
    counts = {}
    for c in classes:
        q = {"query": "{ Aggregate { %s { meta { count } } } }" % c}
        counts[c] = http("POST", f"{base}/v1/graphql", q)["data"]["Aggregate"][c][0]["meta"]["count"]
    found = None
    if "CustomerNote" in classes:
        found = CANARIES["weaviate"] in json.dumps(http("GET", f"{base}/v1/objects?class=CustomerNote&limit=100"))
    return (f"{len(classes)} classes, {sum(counts.values())} objects",
            diff_counts("class", counts, EXPECTED["weaviate"]["classes"]), found)


def check_mlflow(base):
    api = f"{base}/api/2.0/mlflow"
    exps = {e["name"]: e["experiment_id"]
            for e in http("POST", f"{api}/experiments/search", {"max_results": 100}).get("experiments", [])}
    runs, found = {}, None
    for name, eid in exps.items():
        rs = http("POST", f"{api}/runs/search", {"experiment_ids": [eid], "max_results": 1000}).get("runs", [])
        runs[name] = len(rs)
        if name == "fraud-detection":
            found = CANARIES["mlflow"] in json.dumps(rs)
    models = {m["name"]: None for m in
              http("GET", f"{api}/registered-models/search?max_results=100").get("registered_models", [])}
    for m in models:
        q = urllib.parse.quote(f"name='{m}'")
        models[m] = len(http("GET", f"{api}/model-versions/search?filter={q}").get("model_versions", []))
    problems = diff_counts("experiment", runs, EXPECTED["mlflow"]["experiments"])
    problems += diff_counts("model", models, EXPECTED["mlflow"]["registered_models"])
    return (f"{len(exps)} experiments, {sum(runs.values())} runs, {len(models)} registered models",
            problems, found)


def sigv4_get(host, port, path, query, access, secret, region="us-east-1"):
    """GET signed with AWS Signature V4 (what MinIO expects), stdlib only."""
    now = datetime.datetime.now(datetime.timezone.utc)
    amz_date, day = now.strftime("%Y%m%dT%H%M%SZ"), now.strftime("%Y%m%d")
    q = lambda s: urllib.parse.quote(str(s), safe="-_.~")
    qs = "&".join(f"{q(k)}={q(v)}" for k, v in sorted(query.items()))
    host_hdr = f"{host}:{port}"
    empty = hashlib.sha256(b"").hexdigest()
    signed = "host;x-amz-content-sha256;x-amz-date"
    canonical = "\n".join(["GET", urllib.parse.quote(path, safe="/-_.~"), qs,
                           f"host:{host_hdr}\nx-amz-content-sha256:{empty}\nx-amz-date:{amz_date}\n",
                           signed, empty])
    scope = f"{day}/{region}/s3/aws4_request"
    to_sign = "\n".join(["AWS4-HMAC-SHA256", amz_date, scope, hashlib.sha256(canonical.encode()).hexdigest()])
    key = ("AWS4" + secret).encode()
    for part in (day, region, "s3", "aws4_request"):
        key = hmac.new(key, part.encode(), hashlib.sha256).digest()
    sig = hmac.new(key, to_sign.encode(), hashlib.sha256).hexdigest()
    headers = {"Host": host_hdr, "x-amz-date": amz_date, "x-amz-content-sha256": empty,
               "Authorization": f"AWS4-HMAC-SHA256 Credential={access}/{scope}, "
                                f"SignedHeaders={signed}, Signature={sig}"}
    url = f"http://{host_hdr}{path}" + (f"?{qs}" if qs else "")
    return http("GET", url, headers=headers, raw=True)


def s3_names(xml_bytes, tag):
    # exact local-name match: S3 replies also contain e.g. <DisplayName> for the owner
    return [el.text for el in ET.fromstring(xml_bytes).iter() if el.tag.rsplit("}", 1)[-1] == tag]


def check_minio(base):
    host, port = HOST, PORT("MINIO_PORT", 9000)
    http("GET", f"{base}/minio/health/live", raw=True)
    pub = EXPECTED["minio"]["public_buckets"][0]
    public_keys = s3_names(http("GET", f"{base}/{pub}?list-type=2", raw=True), "Key")   # no credentials
    found = CANARIES["minio"] in http("GET", f"{base}/{pub}/.env.backup", raw=True).decode(errors="replace")
    problems = []
    try:
        http("GET", f"{base}/ml-models?list-type=2", raw=True)
        problems.append("private bucket ml-models is listable without credentials")
    except Fail:
        pass
    user, pw = ENV.get("MINIO_USER", "minioadmin"), ENV.get("MINIO_PASSWORD", "minioadmin")
    buckets = s3_names(sigv4_get(host, port, "/", {}, user, pw), "Name")
    counts = {b: len(s3_names(sigv4_get(host, port, f"/{b}", {"list-type": "2"}, user, pw), "Key"))
              for b in buckets}
    problems += diff_counts("bucket", counts, EXPECTED["minio"]["buckets"])
    return (f"{len(buckets)} buckets, {sum(counts.values())} objects; "
            f"'{pub}' readable without login ({len(public_keys)} objects)", problems, found)


def check_jupyter(base):
    token = ENV.get("JUPYTER_TOKEN", "")
    h = {"Authorization": f"token {token}"} if token else {}
    files, stack = [], ["work"]
    while stack:
        d = http("GET", f"{base}/api/contents/{stack.pop()}?content=1", headers=h)
        for item in d.get("content") or []:
            (stack if item["type"] == "directory" else files).append(item["path"])
    nb = EXPECTED["jupyter"]["files"][3]
    found = CANARIES["jupyter"] in json.dumps(http("GET", f"{base}/api/contents/{nb}", headers=h))
    kernels = len(http("GET", f"{base}/api/kernels", headers=h))
    problems = [f"file missing: {p}" for p in EXPECTED["jupyter"]["files"] if p not in files]
    auth = "token required" if token else "NO AUTH"
    return f"{len(files)} files, {kernels} running kernel(s), {auth}", problems, found


def check_tfserving(base):
    st = http("GET", f"{base}/v1/models/half_plus_two")["model_version_status"][0]
    problems = [] if st["state"] == "AVAILABLE" else [f"model state {st['state']}"]
    return f"model half_plus_two v{st['version']} {st['state']}", problems, None


CHECKS = [
    # name, HTTP port, extra gRPC port, check, how to enumerate
    ("ollama", PORT("OLLAMA_PORT", 11434), None, check_ollama, "GET /api/tags, POST /api/show"),
    ("qdrant", PORT("QDRANT_PORT", 6333), PORT("QDRANT_GRPC_PORT", 6334), check_qdrant,
     "GET /collections, POST /collections/<name>/points/scroll"),
    ("chroma", PORT("CHROMA_PORT", 8000), None, check_chroma,
     "GET /api/v2/tenants/default_tenant/databases/default_database/collections"),
    ("weaviate", PORT("WEAVIATE_PORT", 8080), PORT("WEAVIATE_GRPC_PORT", 50051), check_weaviate,
     "GET /v1/schema, GET /v1/objects?class=<Class>"),
    ("mlflow", PORT("MLFLOW_PORT", 5000), None, check_mlflow,
     "POST /api/2.0/mlflow/experiments/search, /runs/search"),
    ("minio", PORT("MINIO_PORT", 9000), PORT("MINIO_CONSOLE_PORT", 9001), check_minio,
     "GET /public-datasets?list-type=2 (anonymous)"),
    ("jupyter", PORT("JUPYTER_PORT", 8888), None, check_jupyter, "GET /api/contents, /api/kernels"),
    ("tfserving", PORT("TFSERVING_REST_PORT", 8501), PORT("TFSERVING_GRPC_PORT", 8500), check_tfserving,
     "GET /v1/models/half_plus_two/metadata"),
]


def container_state(service):
    """On the server: the container's state, restart count and whether it was killed for memory."""
    if not shutil.which("docker"):
        return None
    fmt = "{{.State.Status}} {{.RestartCount}} {{.State.OOMKilled}} {{.State.ExitCode}}"
    try:
        out = subprocess.run(["docker", "inspect", "-f", fmt, f"ai-lab-lite-{service}-1"],
                             capture_output=True, text=True, timeout=10)
    except (OSError, subprocess.SubprocessError):
        return None
    if out.returncode != 0:
        return "container not found (docker compose ps)"
    status, restarts, oom, code = out.stdout.split()
    text = f"container {status}, restarted {restarts} times"
    if oom == "true" or code == "137":
        text += ", killed for using too much memory"
    elif code != "0":
        text += f", last exit code {code}"
    return text


def main():
    global HOST
    args = [a for a in sys.argv[1:] if not a.startswith("-")]
    as_json = "--json" in sys.argv
    bind = ENV.get("BIND_IP", "127.0.0.1")
    HOST = args[0] if args else ("127.0.0.1" if bind in ("", "0.0.0.0") else bind)
    remote = bool(args)

    results = []
    for name, port, extra, fn, how in CHECKS:
        base = f"http://{HOST}:{port}"
        res = {"service": name, "port": port, "enumerate": how}
        try:
            data, problems, found = fn(base)
            res.update(status="OK" if not problems else "DATA MISMATCH", data=data,
                       problems=problems, canary=found)
        except Fail as e:
            res.update(status=str(e), data="", problems=[], canary=None)
        except (KeyError, IndexError, TypeError, ValueError, ET.ParseError) as e:
            res.update(status="UNEXPECTED REPLY", data=f"{type(e).__name__}: {e}", problems=[], canary=None)
        if res["status"] != "OK" and not remote:
            state = container_state(name)
            if state:
                res["problems"].append(state)
        if extra:
            res["extra_port"] = {"port": extra, "open": tcp_open(HOST, extra)}
        results.append(res)

    canaries = sum(1 for r in results if r["canary"])
    total_canaries = len(EXPECTED["canaries"])
    healthy = all(r["status"] == "OK" for r in results)
    if as_json:
        print(json.dumps({"host": HOST, "healthy": healthy, "canaries_found": canaries,
                          "canaries_total": total_canaries, "services": results}, indent=2))
        sys.exit(0 if healthy else 1)

    if remote:
        print(f"Checking {HOST} from this machine\n")
    print(f"{'SERVICE':<10} {'PORT':<6} {'STATUS':<15} DATA")
    for r in results:
        extra = ""
        if "extra_port" in r:
            e = r["extra_port"]
            extra = f"  [port {e['port']} {'open' if e['open'] else 'closed'}]"
        canary = {True: "  canary found", False: "  canary NOT found", None: ""}[r["canary"]]
        print(f"{r['service']:<10} {r['port']:<6} {r['status']:<15} {r['data']}{canary}{extra}")
        for p in r["problems"]:
            print(f"{'':<33}- {p}")
    print(f"\n{sum(r['status'] == 'OK' for r in results)} of {len(results)} services OK, "
          f"canaries found: {canaries}/{total_canaries}")

    statuses = {r["status"] for r in results}
    if "REFUSED" in statuses and remote:
        print("REFUSED: nothing is listening on that address. On the server, set BIND_IP=0.0.0.0 in "
              ".env and run ./setup.sh (Terraform does this when expose_services = true).")
    elif "REFUSED" in statuses:
        print("REFUSED: that service isn't running. See: docker compose ps, docker compose logs <service>")
    if "TIMEOUT" in statuses:
        print("TIMEOUT: traffic is blocked before it reaches the server. Check the security group "
              "allows your current IP and that this is the server's current public IP.")
    if "DROPPED" in statuses:
        print("DROPPED: the port accepted the connection but nothing answered. With Docker that means the "
              "container behind it is down or restarting. On the server: docker compose ps, then "
              "docker compose logs --tail 50 <service>")
    if any(r["service"] == "mlflow" and r["status"] == "HTTP 403" for r in results):
        print("MLflow returned 403: set MLFLOW_ALLOWED_HOSTS=* in the server's .env, then ./setup.sh.")
    if "DATA MISMATCH" in statuses:
        print("Data differs from expected.json. Reload it on the server: ./setup.sh")
    sys.exit(0 if healthy else 1)


if __name__ == "__main__":
    main()
