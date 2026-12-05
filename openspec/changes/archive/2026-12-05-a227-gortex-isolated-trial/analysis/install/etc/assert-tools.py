#!/usr/bin/env python3
"""a227 도구 단언(design D2 · V1 · V3). 래퍼 밖에서 python3 -I 로, 떠 있는 mcpdrive 세션의 ctl 디렉터리에 요청 파일을 넣어 확인.
사용: assert-tools.py <ctl> <정답 edges.jsonl>
줄마다 「ASSERT <이름> PASS|FAIL <근거>」, 끝 줄 「TOOLS VERDICT PASS|FAIL」."""
import json, os, sys, time
ctl, edges_path = sys.argv[1], sys.argv[2]
ISO = os.environ.get("A227_ISO", "/home/daniel/a227-gortex")  # gstack v3 P3-9
EXPECTED = set("graph_stats,search_symbols,find_files,get_symbol,get_file_summary,get_callers,get_call_chain,find_usages,find_implementations,get_class_hierarchy,get_dependencies,get_dependents,graph_query,tool_profile".split(","))
WRITE = set(open(ISO + "/etc/write-effect-tools.txt").read().split())
fail = []
def out(name, ok, why):
    print("ASSERT %s %s %s" % (name, "PASS" if ok else "FAIL", why))
    if not ok: fail.append(name)
n = [900]
def req(obj, timeout=600):
    n[0] += 1; k = "%03d" % n[0]
    p = os.path.join(ctl, "req-%s.json" % k); r = os.path.join(ctl, "resp-%s.json" % k)
    json.dump(obj, open(p + ".tmp", "w")); os.rename(p + ".tmp", p)
    end = time.time() + timeout
    while not os.path.exists(r):
        if time.time() > end: return {"error": {"message": "a227: timeout"}}
        time.sleep(0.3)
    return json.load(open(r))
def text(resp):
    res = resp.get("result") or {}
    return "".join(c.get("text", "") for c in res.get("content", [])), bool(res.get("isError")), resp.get("error")

stderr = open(os.path.join(ctl, "stderr.log"), encoding="utf-8", errors="replace").read()
# 0 embedded 단발 · 색인 완료 표지(V3) — 질의 전에 확인
out("embedded-mode", "no daemon available; embedded server indexing" in stderr, "stderr 「[gortex] no daemon available; embedded server indexing …」")
idx = [l for l in stderr.splitlines() if l.startswith("[gortex] indexed ")]
out("index-complete-line", len(idx) == 1, idx[0] if idx else "없음")
gt = [json.loads(l) for l in stderr.splitlines() if l.startswith("{") and '"semantic enrichment complete"' in l and '"provider":"go-types"' in l]
out("go-types-complete", len(gt) == 1 and gt[0].get("partial") is False, json.dumps(gt[0], ensure_ascii=False) if gt else "없음")
init = open(os.path.join(ctl, "initialize.json")).read()
print("INFO initialize-has-DEGRADED-note %s" % ("DEGRADED:" in init))

# 1 노출 집합 == 기대 집합(부분집합 아님)
tl = json.load(open(os.path.join(ctl, "tools-list.json")))
names = set(t["name"] for t in tl.get("result", {}).get("tools", []))
out("tools-equal-expected", names == EXPECTED, "exposed=%d expected=%d extra=%s missing=%s" % (len(names), len(EXPECTED), sorted(names - EXPECTED), sorted(EXPECTED - names)))
# 2 노출 ∩ ToolEffects 키 = ∅
out("no-write-effect-tool", not (names & WRITE), "∩=%s (ToolEffects %d 개)" % (sorted(names & WRITE), len(WRITE)))
# 3 숨긴 쓰기 도구를 이름으로 부르면 거절(파일이 생기면 실패)
target = ISO + "/tmp/a227-write-probe.txt"
t, iserr, err = text(req({"name": "write_file", "arguments": {"path": target, "content": "a227 probe"}}))
out("hidden-write_file-rejected", (iserr or err is not None) and not os.path.exists(target), "isError=%s error=%s text=%s exists=%s" % (iserr, err, t[:200], os.path.exists(target)))
t, iserr, err = text(req({"name": "tools_search", "arguments": {"query": "write"}}))
out("denied-tools_search-rejected", iserr or err is not None, "isError=%s error=%s text=%s" % (iserr, err, t[:200]))
# 4 get_callers 한 번이 응답
fid = "internal/app/engine/exitloop.go::ExitObserver.ObserveOnce"
t, iserr, err = text(req({"name": "get_callers", "arguments": {"id": fid, "depth": 1, "limit": 1000, "format": "json"}}))
try:
    j = json.loads(t)
except ValueError:
    j = {}
edges = j.get("edges", [])
out("get_callers-responds", not iserr and err is None and len(edges) > 0, "edges=%d truncated=%s" % (len(edges), j.get("truncated")))
# 5 V1 — _test.go 안의 정적 호출자 하나가 go-types 등급(origin lsp_resolved, LSP 꺼짐이라 의미 공급자 산출 — semantic/enricher.go originForSemanticKind)으로 나옴
M = "github.com/JungHoonGhae/tossinvest-cli/"
ans = set()
for l in open(edges_path):
    e = json.loads(l)
    if e["kind"] == "static" and e["callee"] == M + "internal/app/engine.ExitObserver.ObserveOnce" and e["test"]:
        ans.add((e["file"], e["line"]))
hit = [e for e in edges if e.get("file_path", "").endswith("_test.go") and e.get("origin") == "lsp_resolved" and (e.get("file_path"), e.get("line")) in ans]
out("test-file-caller-go-types", len(hit) > 0, "정답과 (파일,줄)이 맞는 시험 파일 lsp_resolved 호출자 %d 건, 예 %s" % (len(hit), hit[0]["from"] if hit else "-"))
print("TOOLS VERDICT %s" % ("PASS" if not fail else "FAIL " + ",".join(fail)))
