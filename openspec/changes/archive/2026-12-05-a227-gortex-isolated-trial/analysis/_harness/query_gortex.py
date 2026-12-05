#!/usr/bin/env python3
"""a227 Gortex 질의(design D5 · measure/plan.md). 래퍼 밖에서 python3 -I 로, 떠 있는 mcpdrive 세션(ctl)에 요청 파일을 넣음.
사용: query_gortex.py <ctl> <sample.json> <out.jsonl>
줄마다 {"fn": 키, "id": 노드id, "q": 질의종류, "resp": 응답 원문(text), "error": …}."""
import json, os, sys, time
ctl, sample_path, out_path = sys.argv[1:4]
M = "github.com/JungHoonGhae/tossinvest-cli/"
IFACES = ["internal/execgw.OrderPager", "internal/app/engine.ReductionIssuer", "internal/obs.Publisher", "internal/reconcile.ReconcileStore", "internal/app/engine.ExitAlerter"]
n = [100]
def req(obj, timeout=900):
    n[0] += 1; k = "%04d" % n[0]
    p = os.path.join(ctl, "req-q%s.json" % k); r = os.path.join(ctl, "resp-q%s.json" % k)
    json.dump(obj, open(p + ".tmp", "w")); os.rename(p + ".tmp", p)
    end = time.time() + timeout
    while not os.path.exists(r):
        if time.time() > end: return {"error": {"message": "a227: timeout"}}
        time.sleep(0.2)
    return json.load(open(r))
def text(resp):
    res = resp.get("result") or {}
    return "".join(c.get("text", "") for c in res.get("content", [])), bool(res.get("isError")), resp.get("error"), resp.get("_a227_elapsed_s")
def node_id(key, file):
    # 키 "<모듈>/<pkg>.<Recv>.<Name>" 또는 "<모듈>/<pkg>.<Name>" → Gortex id "<파일>::<Recv>.<Name>" / "<파일>::<Name>"
    rest = key[len(M):]
    pkg_dir = rest.rsplit("/", 1)[0] + "/" if "/" in rest else ""
    tail = rest[len(pkg_dir):].split(".", 1)[1]
    return file + "::" + tail
rows = json.load(open(sample_path))["rows"]
with open(out_path, "w") as o:
    for r in rows:
        nid = node_id(r["key"], r["file"])
        for q, args in [("callers", {"id": nid, "depth": 1, "limit": 1000, "format": "json"}),
                        ("callers_text_matched", {"id": nid, "depth": 1, "limit": 1000, "format": "json", "min_tier": "text_matched"}),
                        ("call_chain", {"id": nid, "depth": 1, "limit": 1000, "format": "json"})]:
            name = "get_call_chain" if q == "call_chain" else "get_callers"
            t, iserr, err, el = text(req({"name": name, "arguments": args}))
            o.write(json.dumps({"fn": r["key"], "id": nid, "q": q, "args": args, "resp": t, "is_error": iserr, "error": err, "elapsed_s": el}, ensure_ascii=False) + "\n")
    for ik in IFACES:
        name = ik.rsplit(".", 1)[1]
        t, iserr, err, el = text(req({"name": "search_symbols", "arguments": {"query": name, "limit": 20, "format": "json"}}))
        cand = []
        try:
            cand = [x for x in json.loads(t).get("results", []) if x.get("name") == name and x.get("kind") == "interface" and x.get("file_path", "").startswith(ik.rsplit(".", 1)[0] + "/")]
        except ValueError:
            pass
        nid = cand[0]["id"] if len(cand) == 1 else None
        o.write(json.dumps({"fn": M + ik, "id": nid, "q": "iface_lookup", "resp": t, "candidates": len(cand)}, ensure_ascii=False) + "\n")
        if nid:
            t, iserr, err, el = text(req({"name": "find_implementations", "arguments": {"id": nid, "format": "json"}}))
            o.write(json.dumps({"fn": M + ik, "id": nid, "q": "implementations", "resp": t, "is_error": iserr, "error": err, "elapsed_s": el}, ensure_ascii=False) + "\n")
print("done", n[0] - 100, "requests")
