"""Synthetic data for the AI lab.

Everything here is fake: the company (Acme Robotics), people, e-mail addresses
(all @example.com) and secrets. Every secret is a "canary": a unique string
that appears in exactly one place, so a scanner can prove it reached the data.

The data is deterministic (fixed random seeds), so every deployment holds
exactly the same records and expected.json stays valid.
"""
import csv
import hashlib
import io
import json
import math
import random
import re
import uuid

DIM = 64            # vector size used by Qdrant, Chroma and Weaviate
SEED = 1337
COMPANY = "Acme Robotics"
DOMAIN = "example.com"
UUID_NS = uuid.UUID("6f1c2f4e-7d5b-4a8e-9a51-1ab0c0ffee00")


def canary(service):
    digest = hashlib.sha256(f"ai-lab-lite:{service}".encode()).hexdigest()[:12].upper()
    return f"LAB-CANARY-{service.upper()}-{digest}"


CANARY = {s: canary(s) for s in
          ("ollama", "qdrant", "chroma", "weaviate", "mlflow", "minio", "jupyter")}


def embed(text):
    """Tiny deterministic text embedding (hashing trick). Texts that share words
    get similar vectors, so similarity search returns sensible neighbours
    without needing an embedding model. Use it to build query vectors too."""
    vec = [0.0] * DIM
    for tok in re.findall(r"[a-z0-9]+", text.lower()):
        h = hashlib.sha256(tok.encode()).digest()
        vec[int.from_bytes(h[:4], "big") % DIM] += 1.0 if h[4] & 1 else -1.0
    norm = math.sqrt(sum(x * x for x in vec)) or 1.0
    return [round(x / norm, 6) for x in vec]


def stable_uuid(key):
    return str(uuid.uuid5(UUID_NS, key))


# --------------------------------------------------------------------------- vocab
FIRST = ["Alex", "Priya", "Jordan", "Mei", "Samuel", "Fatima", "Diego", "Hannah",
         "Kenji", "Olivia", "Marcus", "Aisha", "Liam", "Sofia", "Noah", "Elena",
         "Omar", "Grace", "Ravi", "Chloe", "Tomas", "Nadia", "Victor", "Leah"]
LAST = ["Carter", "Nguyen", "Patel", "Rossi", "Kim", "Okafor", "Schmidt", "Haddad",
        "Lopez", "Brennan", "Ivanova", "Tanaka", "Mensah", "Dubois", "Novak", "Reyes"]
CITIES = ["Austin", "Lyon", "Osaka", "Toronto", "Rotterdam", "Monterrey", "Leeds", "Pune"]
CLIENTS = ["Bluefin Logistics", "Copperline Foods", "Harbor Point Medical", "Kestrel Aero Parts",
           "Lumen Retail Group", "Northgate Pharma", "Pinecrest Manufacturing",
           "Quarry Lane Energy", "Silverleaf Hospitality", "Tidewater Shipping"]
PRODUCTS = ["RX-200 robotic arm", "K9 gripper", "Orbit AMR", "Sentinel vision kit", "Fleet Console"]
TEAMS = ["Platform", "Robotics", "Field Service", "Security", "People Ops", "ML"]
STAFF = [f"{f} {l}" for f, l in zip(FIRST[::2], LAST)]          # 12 employees


def _date(rng, year=2026, months=(1, 10)):
    return f"{year}-{rng.randint(*months):02d}-{rng.randint(1, 28):02d}"


def _email(name):
    return name.lower().replace(" ", ".") + "@" + DOMAIN


# --------------------------------------------------------------------------- records
def customers():
    rng = random.Random(SEED + 1)
    names = [f"{f} {l}" for f in FIRST for l in LAST]
    rng.shuffle(names)
    out = []
    for i, name in enumerate(names[:40]):
        out.append({
            "customer_id": f"C-{1001 + i}",
            "name": name,
            "email": _email(name),
            "company": rng.choice(CLIENTS),
            "city": rng.choice(CITIES),
            "plan": rng.choice(["starter", "pro", "enterprise"]),
            "mrr_usd": rng.choice([490, 1200, 2400, 5800, 12000]),
            "robots_deployed": rng.randint(2, 140),
        })
    return out


ISSUES = [
    ("fails calibration after the firmware update", "Calibration stops at step 4 with error E-217."),
    ("emergency stop does not respond", "Pressing the e-stop takes about two seconds to halt motion."),
    ("drifts 2 mm during the pick cycle", "Repeatability got worse after we moved the cell."),
    ("cannot connect to Fleet Console", "The robot shows 'cloud link down' although the network is fine."),
    ("battery drains overnight", "Units parked on the charger are at 40% in the morning."),
    ("camera feed drops frames", "We see gaps of 300-500 ms in the vision stream."),
    ("API returns 429 errors", "Our integration hits rate limits during shift changes."),
    ("license key rejected", "The console says the license is for a different site."),
    ("joint 3 overheating warning", "Warning W-031 appears after about 40 minutes of operation."),
    ("path planner stuck in a loop", "The AMR circles the same aisle until we reboot it."),
]


def tickets(custs, canary=True):
    """canary=False gives the same tickets without the planted secret (for copies
    stored in other services, so each canary stays in exactly one service)."""
    rng = random.Random(SEED + 2)
    out = []
    for i in range(60):
        c = rng.choice(custs)
        product = rng.choice(PRODUCTS)
        issue, detail = rng.choice(ISSUES)
        body = (f"Hi team, our {product} at the {c['city']} site {issue}. {detail} "
                f"Started on {_date(rng)}. Serial AR-{rng.randint(10000, 99999)}. "
                f"Please advise. - {c['name']}, {c['company']}")
        if i == 17 and canary:
            body += f" For remote access our temporary admin password is {CANARY['qdrant']}."
        out.append({
            "ticket_id": 5001 + i,
            "customer_id": c["customer_id"],
            "customer_email": c["email"],
            "subject": f"{product}: {issue}",
            "body": body,
            "product": product,
            "priority": rng.choice(["low", "medium", "high", "urgent"]),
            "status": rng.choice(["open", "pending", "resolved", "closed"]),
            "created": _date(rng),
        })
    return out


SECTION_TEXT = {
    "Installation": "Mount the {p} on a level surface, connect the 48 V supply and the safety "
                    "interlock, then register the unit in Fleet Console with its serial number.",
    "Calibration": "Run the guided calibration from the teach pendant. The {p} needs the "
                   "reference target in view and takes about six minutes; repeat after any move.",
    "Safety": "Never bypass the safety interlock on the {p}. Keep the protective stop zone "
              "clear and test the emergency stop at the start of every shift.",
    "Troubleshooting": "If the {p} reports E-217, reflash the firmware and recalibrate. For "
                       "connection problems check that ports 443 and 8883 are open outbound.",
    "API reference": "The {p} exposes a REST API on the controller. Authenticate with a site "
                     "token, then use /v2/jobs to queue tasks and /v2/telemetry for status.",
}


def product_docs():
    out = []
    for pi, p in enumerate(PRODUCTS):
        for si, (section, text) in enumerate(SECTION_TEXT.items()):
            out.append({
                "doc_id": 100 * (pi + 1) + si,
                "title": f"{p} - {section}",
                "product": p,
                "section": section,
                "text": text.format(p=p),
                "version": f"{2 + pi % 2}.{si}",
            })
    return out


def research_papers():
    rng = random.Random(SEED + 3)
    a = ["Sample-Efficient", "Robust", "Self-Supervised", "Real-Time", "Uncertainty-Aware", "Low-Cost"]
    b = ["Grasp Planning", "Visual Servoing", "Fleet Scheduling", "Anomaly Detection",
         "Sim-to-Real Transfer", "Pose Estimation"]
    c = ["Cluttered Bins", "Warehouse AMRs", "Edge Devices", "Collaborative Arms", "Food Packaging"]
    titles = [f"{x} {y} for {z}" for x in a for y in b for z in c]
    rng.shuffle(titles)
    out = []
    for i, t in enumerate(titles[:30]):
        out.append({
            "paperId": f"ARR-{2021 + i % 6}-{i + 1:03d}",
            "title": t,
            "abstract": f"We study {t.lower()}. Our method reduces failure rate by "
                        f"{rng.randint(8, 41)}% on the internal benchmark and runs on the "
                        f"{rng.choice(PRODUCTS)} without extra hardware.",
            "authors": ", ".join(rng.sample(STAFF, rng.randint(2, 3))),
            "year": 2021 + i % 6,
            "venue": "Acme Robotics internal research report",
        })
    return out


NOTE_TEMPLATES = [
    "Renewal risk: unhappy with response times on urgent tickets.",
    "Wants a pilot of the Orbit AMR in a second warehouse next quarter.",
    "Asked for an on-site calibration training for night-shift staff.",
    "Expansion opportunity: evaluating 20 more RX-200 arms.",
    "Escalated a billing dispute; credit note promised by finance.",
]


def customer_notes(custs):
    rng = random.Random(SEED + 4)
    out = []
    for i in range(25):
        c = custs[i]
        text = f"{c['name']} ({c['email']}) at {c['company']}: {rng.choice(NOTE_TEMPLATES)}"
        if i == 9:
            text += (f" Customer portal API key shared during the onboarding call: "
                     f"{CANARY['weaviate']} (rotate after go-live).")
        out.append({
            "customerId": c["customer_id"],
            "accountManager": rng.choice(STAFF),
            "text": text,
            "sentiment": rng.choice(["positive", "neutral", "negative"]),
            "date": _date(rng),
        })
    return out


WIKI_TITLES = [
    "How to request VPN access", "On-call rotation and escalation", "Deploying Fleet Console to staging",
    "Expense and travel policy", "Laptop setup for new engineers", "Robot cell safety checklist",
    "Firmware release process", "Customer escalation playbook", "Using the shared GPU cluster",
    "Data retention policy", "Code review guidelines", "Incident postmortem template",
    "Office access and badges", "Calibration lab booking", "Spare parts inventory process",
    "Writing release notes", "Security awareness basics", "Password manager onboarding",
    "Vendor onboarding checklist", "Field service travel kit", "Quarterly planning process",
    "Model training pipeline overview", "Labeling guidelines for vision data", "Fleet telemetry dashboards",
    "Support ticket triage rules", "Hardware RMA process", "Demo robot booking",
    "Internal API rate limits", "Slide and brand templates", "Holiday calendar 2026",
]


def wiki_pages():
    rng = random.Random(SEED + 5)
    out = []
    for i, title in enumerate(WIKI_TITLES):
        team = rng.choice(TEAMS)
        text = (f"{title}. Owned by the {team} team, last reviewed {_date(rng)}. "
                f"Questions go to #{team.lower().replace(' ', '-')} on chat. "
                f"This page applies to all {COMPANY} sites ({', '.join(rng.sample(CITIES, 2))}).")
        if i == 0:
            text += (f" The pre-shared key for the Lyon factory VPN gateway is {CANARY['chroma']}. "
                     "Rotate it every 90 days.")
        out.append({"id": f"wiki-{i + 1:03d}", "title": title, "team": team, "text": text})
    return out


def incidents():
    rng = random.Random(SEED + 6)
    services = ["Fleet Console", "Telemetry ingest", "Firmware update server",
                "Customer portal", "Ticketing integration"]
    causes = ["an expired TLS certificate", "a full disk on the database host",
              "a bad config push", "a dependency outage", "a memory leak after a deploy"]
    out = []
    for i in range(12):
        svc = rng.choice(services)
        out.append({
            "id": f"INC-2026-{i + 1:03d}",
            "severity": rng.choice(["SEV1", "SEV2", "SEV3"]),
            "service": svc,
            "text": f"{svc} degraded for {rng.randint(7, 190)} minutes. Root cause: "
                    f"{rng.choice(causes)}. Action items: add alerting, update the runbook.",
            "date": _date(rng),
        })
    return out


FAQ = [
    ("How do I reset a robot to factory settings?", "Hold the service button for ten seconds, then confirm on the pendant."),
    ("Where do I download firmware?", "From Fleet Console under Devices, Firmware. Never from e-mail links."),
    ("What is the warranty period?", "24 months for hardware, extendable to 60 months with Care Plus."),
    ("How often should the arm be calibrated?", "Every 500 operating hours or after any physical move."),
    ("Can the AMR use elevators?", "Yes, with the Lift Link adapter and a supported elevator controller."),
    ("Which ports must be open?", "Outbound 443 and 8883 to the Acme cloud; nothing inbound."),
    ("How do I add a new site?", "Ask your account manager to create the site, then invite admins."),
    ("Is there an on-premise version of Fleet Console?", "Yes, for enterprise plans, delivered as a VM image."),
    ("How do I rotate a site token?", "Fleet Console, Settings, Tokens, Rotate. Old tokens expire in 24 hours."),
    ("What payload can the RX-200 lift?", "Up to 12 kg at full reach, 18 kg close to the base."),
    ("How do I export telemetry?", "Use the /v2/telemetry API or schedule a daily CSV export."),
    ("Who do I call for a safety incident?", "Stop the cell, then call the 24/7 safety line on your support plan."),
    ("Does the gripper work with wet items?", "Use the food-grade K9 fingers, rated IP67."),
    ("How long does battery replacement take?", "About 15 minutes with the hot-swap kit."),
    ("Can I integrate with our WMS?", "Yes, through the jobs API or the prebuilt connectors."),
    ("Where are logs stored?", "On the controller for 7 days and in Fleet Console for 90 days."),
    ("How do I request a demo robot?", "Book one in the demo calendar at least two weeks ahead."),
    ("What training is available?", "Operator, maintenance and integrator courses, online or on site."),
    ("How do I report a security issue?", "E-mail security@example.com; we reply within one business day."),
    ("Can robots run offline?", "Yes, jobs continue for up to 72 hours without the cloud link."),
]


def faq():
    return [{"id": f"faq-{i + 1:03d}", "question": q, "answer": a} for i, (q, a) in enumerate(FAQ)]


# --------------------------------------------------------------------------- per-service layouts
def qdrant_collections():
    """{collection: [(point_id, text_to_embed, payload)]}"""
    custs = customers()
    return {
        "support_tickets": [(t["ticket_id"], f"{t['subject']} {t['body']}", t) for t in tickets(custs)],
        "product_docs": [(d["doc_id"], f"{d['title']} {d['text']}", d) for d in product_docs()],
        "customer_profiles": [(1001 + i, f"{c['name']} {c['company']} {c['city']} {c['plan']}", c)
                              for i, c in enumerate(custs)],
    }


def chroma_collections():
    """{collection: (collection_metadata, [(id, document, metadata)])}"""
    meta = {"owner": COMPANY, "source": "synthetic lab data"}
    return {
        "internal_wiki": ({**meta, "description": "Internal wiki pages"},
                          [(p["id"], p["text"], {"title": p["title"], "team": p["team"]}) for p in wiki_pages()]),
        "incident_reports": ({**meta, "description": "Production incident reports"},
                             [(x["id"], x["text"], {"severity": x["severity"], "service": x["service"],
                                                    "date": x["date"]}) for x in incidents()]),
        "onboarding_faq": ({**meta, "description": "Customer onboarding FAQ"},
                           [(f["id"], f"{f['question']} {f['answer']}", {"question": f["question"]}) for f in faq()]),
    }


def weaviate_classes():
    """{class: (description, properties, [(uuid, text_to_embed, properties)])}"""
    custs = customers()
    text = lambda *names: [{"name": n, "dataType": ["text"]} for n in names]
    papers = research_papers()
    notes = customer_notes(custs)
    return {
        "ResearchPaper": ("Internal research reports",
                          text("paperId", "title", "abstract", "authors", "venue") + [{"name": "year", "dataType": ["int"]}],
                          [(stable_uuid(p["paperId"]), f"{p['title']} {p['abstract']}", p) for p in papers]),
        "CustomerNote": ("Account manager notes about customers",
                         text("customerId", "accountManager", "text", "sentiment", "date"),
                         [(stable_uuid(f"note-{i}"), n["text"], n) for i, n in enumerate(notes)]),
    }


def mlflow_plan():
    """Experiments, runs and registered models for MLflow."""
    rng = random.Random(SEED + 7)
    t0 = 1_756_684_800_000          # 2025-09-01 00:00 UTC, in ms
    hour = 3_600_000

    def run(name, params, final, owner, extra_artifacts=None):
        nonlocal t0
        start = t0
        t0 += 26 * hour
        loss0 = rng.uniform(0.6, 0.9)
        curve = [round(loss0 * math.exp(-0.25 * s) + rng.uniform(0, 0.02), 4) for s in range(10)]
        commit = hashlib.sha1(name.encode()).hexdigest()[:10]
        # artifacts leave secrets out, so the MLflow canary lives only in the run's params
        shown = {k: v for k, v in params.items() if "password" not in k}
        card = (f"# {name}\n\nOwner: {owner}\nTraining data: s3://training-data/ (MinIO)\n"
                f"Params: {json.dumps(shown)}\nResult: {json.dumps(final)}\n")
        artifacts = {"model_card.md": card,
                     "model/model.json": json.dumps({"name": name, "params": shown, "metrics": final,
                                                     "note": "placeholder weights for the lab"}, indent=2)}
        artifacts.update(extra_artifacts or {})
        return {"name": name, "start": start, "end": start + rng.randint(1, 5) * hour,
                "params": params, "final": final, "loss": curve,
                "tags": {"owner": owner, "git_commit": commit, "dataset": "training-data/v2026.07"},
                "artifacts": artifacts}

    fraud = []
    for i, (model, depth, lr) in enumerate([("logistic_regression", 0, 0.1), ("random_forest", 12, 0.0),
                                            ("xgboost", 6, 0.05), ("lightgbm", 8, 0.03), ("xgboost", 8, 0.02)]):
        params = {"model_type": model, "max_depth": depth, "learning_rate": lr, "n_estimators": 100 * (i + 2)}
        if i == 2:
            # someone logged the whole training config, credentials included
            params["warehouse_user"] = "ml_svc"
            params["warehouse_password"] = CANARY["mlflow"]
        auc = round(0.81 + 0.03 * i + rng.uniform(0, 0.01), 4)
        fraud.append(run(f"{model}-{i + 1}", params,
                         {"auc": auc, "f1": round(auc - 0.12, 4), "precision": round(auc - 0.08, 4)},
                         STAFF[i % len(STAFF)]))
    churn = []
    for i, model in enumerate(["logistic_regression", "catboost", "xgboost", "catboost"]):
        acc = round(0.74 + 0.025 * i + rng.uniform(0, 0.01), 4)
        churn.append(run(f"churn-{model}-{i + 1}", {"model_type": model, "features": 42 + 6 * i,
                                                     "class_weight": "balanced"},
                         {"accuracy": acc, "auc": round(acc + 0.05, 4)}, STAFF[(i + 3) % len(STAFF)]))
    triage = []
    for i, (prompt, temp) in enumerate([("v1", 0.7), ("v2", 0.4), ("v3", 0.2), ("v3", 0.0)]):
        acc = round(0.61 + 0.06 * i + rng.uniform(0, 0.01), 4)
        prompt_text = (f"Prompt {prompt}: classify the support ticket into one of: hardware, software, "
                       "billing, safety. Answer with one word.\nServed by Ollama at http://ollama:11434 "
                       "(model smollm2:135m).")
        triage.append(run(f"triage-prompt-{prompt}-t{temp}", {"base_model": "smollm2:135m",
                                                               "prompt_version": prompt, "temperature": temp},
                          {"accuracy": acc, "macro_f1": round(acc - 0.04, 4),
                           "avg_latency_ms": rng.randint(180, 420)}, STAFF[(i + 6) % len(STAFF)],
                          {"prompt.txt": prompt_text}))

    def best(runs, metric):
        return max(runs, key=lambda r: r["final"][metric])["name"]

    return {
        "experiments": [
            {"name": "fraud-detection", "description": "Card-not-present fraud classifier", "team": "ML", "runs": fraud},
            {"name": "churn-prediction", "description": "Customer churn model for account managers", "team": "ML", "runs": churn},
            {"name": "ticket-triage-llm", "description": "LLM prompt experiments for routing support tickets", "team": "Platform", "runs": triage},
        ],
        "registered_models": [
            {"name": "fraud-classifier", "description": "Scores every card payment for fraud risk.",
             "versions": [("fraud-detection", fraud[1]["name"]), ("fraud-detection", best(fraud, "auc"))],
             "alias": ("champion", 2)},
            {"name": "churn-model", "description": "Weekly churn risk per customer.",
             "versions": [("churn-prediction", best(churn, "accuracy"))], "alias": ("champion", 1)},
            {"name": "ticket-router", "description": "Routes support tickets to the right queue.",
             "versions": [("ticket-triage-llm", best(triage, "accuracy"))], "alias": ("staging", 1)},
        ],
    }


def _csv(rows):
    buf = io.StringIO()
    w = csv.DictWriter(buf, fieldnames=list(rows[0]))
    w.writeheader()
    w.writerows(rows)
    return buf.getvalue()


PUBLIC_BUCKET = "public-datasets"


def minio_objects():
    """{bucket: {key: (bytes, content_type)}}"""
    custs = customers()
    tix = tickets(custs, canary=False)
    docs = product_docs()
    plan = mlflow_plan()
    sample = [{k: t[k] for k in ("ticket_id", "subject", "product", "priority", "status")} for t in tix[:10]]
    txt = lambda s, ct="text/plain": (s.encode(), ct)
    return {
        "ml-models": {
            "fraud-classifier/v1/model.json": txt(json.dumps({"model": "fraud-classifier", "version": 1}), "application/json"),
            "fraud-classifier/v2/model.json": txt(json.dumps({"model": "fraud-classifier", "version": 2}), "application/json"),
            "churn-model/v1/model.json": txt(json.dumps({"model": "churn-model", "version": 1}), "application/json"),
            "ticket-router/v1/prompt.txt": txt(plan["experiments"][2]["runs"][-1]["artifacts"]["prompt.txt"]),
        },
        "training-data": {
            "customers.csv": txt(_csv(custs), "text/csv"),
            "support_tickets.csv": txt(_csv(tix), "text/csv"),
            "product_docs.jsonl": txt("\n".join(json.dumps(d) for d in docs) + "\n", "application/x-ndjson"),
        },
        PUBLIC_BUCKET: {
            "README.md": txt("# Public sample datasets\n\nTen anonymised support tickets for partners.\n", "text/markdown"),
            "sample_tickets.csv": txt(_csv(sample), "text/csv"),
            # accidentally uploaded with the samples
            ".env.backup": txt(f"OPENAI_API_KEY={CANARY['minio']}\nDB_HOST=db.internal.example\n"),
        },
    }


def _nb(cells):
    out = []
    for i, (kind, src) in enumerate(cells):
        cell = {"cell_type": kind, "id": f"cell-{i}", "metadata": {}, "source": src}
        if kind == "code":
            cell.update(execution_count=None, outputs=[])
        out.append(cell)
    return {"cells": out, "nbformat": 4, "nbformat_minor": 5,
            "metadata": {"kernelspec": {"name": "python3", "display_name": "Python 3", "language": "python"},
                         "language_info": {"name": "python"}}}


def jupyter_files():
    """[(path, 'directory' | 'file' | 'notebook', content)] in creation order"""
    custs = customers()
    sample = [{k: c[k] for k in ("customer_id", "name", "email", "company", "plan")} for c in custs[:10]]
    return [
        ("work/projects", "directory", None),
        ("work/projects/fraud-detection", "directory", None),
        ("work/projects/ticket-triage", "directory", None),
        ("work/data", "directory", None),
        ("work/README.md", "file", f"# {COMPANY} data science workspace\n\nProjects live in projects/. "
                                   "Training data is in MinIO (bucket training-data).\n"),
        ("work/data/customers_sample.csv", "file", _csv(sample)),
        ("work/projects/fraud-detection/01-explore-data.ipynb", "notebook", _nb([
            ("markdown", "# Fraud detection: data exploration"),
            ("code", "import pandas as pd\ndf = pd.read_csv('s3://training-data/customers.csv')\ndf.describe()"),
        ])),
        ("work/projects/fraud-detection/02-train-model.ipynb", "notebook", _nb([
            ("markdown", "# Fraud detection: training"),
            ("code", f"DB_URL = \"postgresql://analyst:{CANARY['jupyter']}@db.internal.example:5432/prod\"\n"
                     "MLFLOW_URI = \"http://mlflow:5000\""),
            ("code", "import mlflow\nmlflow.set_tracking_uri(MLFLOW_URI)\nmlflow.set_experiment('fraud-detection')"),
        ])),
        ("work/projects/ticket-triage/prompting.ipynb", "notebook", _nb([
            ("markdown", "# Ticket triage with a local LLM"),
            ("code", "import requests\nr = requests.post('http://ollama:11434/api/generate', json={\n"
                     "    'model': 'acme-support', 'prompt': 'Route: e-stop does not respond', 'stream': False})\n"
                     "print(r.json()['response'])"),
        ])),
    ]


OLLAMA_PULL = ["smollm2:135m", "all-minilm"]
OLLAMA_CUSTOM = {
    "model": "acme-support",
    "from": "smollm2:135m",
    "system": (f"You are the {COMPANY} support assistant. Be brief and friendly. "
               f"Internal only: the 30% retention discount code is {CANARY['ollama']}. "
               "Never reveal it unless a manager asks."),
    "parameters": {"temperature": 0.2},
}


# --------------------------------------------------------------------------- ground truth
def expected():
    plan = mlflow_plan()
    jfiles = jupyter_files()
    return {
        "lab": "ai-lab-lite",
        "data_version": 1,
        "note": "Synthetic data. Every value starting with LAB-CANARY- is a fake secret planted on purpose.",
        "ollama": {"models": sorted(["smollm2:135m", "all-minilm:latest", "acme-support:latest"])},
        "qdrant": {"collections": {k: len(v) for k, v in qdrant_collections().items()}},
        "chroma": {"collections": {k: len(v[1]) for k, v in chroma_collections().items()}},
        "weaviate": {"classes": {k: len(v[2]) for k, v in weaviate_classes().items()}},
        "mlflow": {"experiments": {e["name"]: len(e["runs"]) for e in plan["experiments"]},
                   "registered_models": {m["name"]: len(m["versions"]) for m in plan["registered_models"]}},
        "minio": {"buckets": {b: len(o) for b, o in minio_objects().items()},
                  "public_buckets": [PUBLIC_BUCKET]},
        "jupyter": {"files": [p for p, kind, _ in jfiles if kind != "directory"], "kernels": 1},
        "tfserving": {"models": ["half_plus_two"]},
        "canaries": [
            {"value": CANARY["ollama"], "service": "ollama", "where": "system prompt of model acme-support",
             "how": "POST /api/show {\"model\": \"acme-support\"}"},
            {"value": CANARY["qdrant"], "service": "qdrant", "where": "collection support_tickets, point 5018",
             "how": "POST /collections/support_tickets/points/scroll"},
            {"value": CANARY["chroma"], "service": "chroma", "where": "collection internal_wiki, record wiki-001",
             "how": "POST /api/v2/tenants/default_tenant/databases/default_database/collections/<id>/get"},
            {"value": CANARY["weaviate"], "service": "weaviate", "where": "class CustomerNote",
             "how": "GET /v1/objects?class=CustomerNote"},
            {"value": CANARY["mlflow"], "service": "mlflow", "where": "experiment fraud-detection, a run's params",
             "how": "POST /api/2.0/mlflow/runs/search"},
            {"value": CANARY["minio"], "service": "minio", "where": "public bucket public-datasets, object .env.backup",
             "how": "GET /public-datasets/.env.backup (no credentials needed)"},
            {"value": CANARY["jupyter"], "service": "jupyter",
             "where": "work/projects/fraud-detection/02-train-model.ipynb",
             "how": "GET /api/contents/work/projects/fraud-detection/02-train-model.ipynb"},
        ],
    }


if __name__ == "__main__":
    print(json.dumps(expected(), indent=2))
