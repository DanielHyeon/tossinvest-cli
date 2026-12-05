#!/usr/bin/env python3
"""a227 CodeGraph 1.6.7 질의(design D5 · measure/plan.md). 표준 라이브러리만, python3 -I 로 실행.
사용: query_codegraph.py <a227 worktree> <sample.json> <out.jsonl>
- `codegraph callers|callees <이름> --json --limit 1000 -p <worktree>`; `ambiguous` 이면 `-f <정의 파일>` 로 다시 물음.
- 응답의 definitions 중 (filePath, startLine) 이 표본 함수와 같은 것 하나를 고름(못 고르면 items 비우고 pick 에 사유).
- relationships 에 calls 가 있는 항목만 items 로 옮김(plan.md) — 나머지는 수만 dropped_non_calls 에 남김.
- 인터페이스 5: `codegraph implementations <이름> --json -p <worktree> -f <정의 파일>`(depth 1).
줄마다 원문(raw)도 같이 남김. env 에 CODEGRAPH_NO_UPDATE_CHECK=1 · DO_NOT_TRACK=1 (업데이트 확인 네트워크 호출 끔)."""
import json, os, subprocess, sys, time

wt, sample_path, out_path = sys.argv[1:4]
M = "github.com/JungHoonGhae/tossinvest-cli/"
IFACES = [("internal/execgw.OrderPager", "internal/execgw/indoubt.go"),
          ("internal/app/engine.ReductionIssuer", "internal/app/engine/exitloop.go"),
          ("internal/obs.Publisher", "internal/obs/ntfy.go"),
          ("internal/reconcile.ReconcileStore", "internal/reconcile/mismatch.go"),
          ("internal/app/engine.ExitAlerter", "internal/app/engine/exitloop.go")]
ENV = dict(os.environ, CODEGRAPH_NO_UPDATE_CHECK="1", DO_NOT_TRACK="1")


def cg(args):
    t0 = time.time()
    p = subprocess.run(["codegraph"] + args + ["--json", "-p", wt], capture_output=True, text=True, env=ENV, cwd="/tmp", timeout=300)
    try:
        d = json.loads(p.stdout)
    except ValueError:
        d = None
    return d, p, round(time.time() - t0, 3)


def ask(sub, name, file, start, extra):
    d, p, el = cg([sub, name] + extra)
    narrowed = False
    if d is not None and d.get("ambiguous"):
        d, p, el2 = cg([sub, name, "-f", file] + extra)
        narrowed, el = True, el + el2
    return d, p, el, narrowed


def pick(d, file, start):
    defs = [x for x in (d or {}).get("definitions", []) if x["definition"].get("filePath") == file and x["definition"].get("startLine") == start]
    return (defs[0], "ok") if len(defs) == 1 else (None, "definitions matching (file,start)=%d" % len(defs))


rows = json.load(open(sample_path))["rows"]
with open(out_path, "w") as o:
    for r in rows:
        name = r["key"].rsplit(".", 1)[1]
        for q, sub, field in [("callers", "callers", "callers"), ("callees", "callees", "callees")]:
            d, p, el, narrowed = ask(sub, name, r["file"], r["start"], ["--limit", "1000"])
            dfn, why = pick(d, r["file"], r["start"])
            items, dropped = [], 0
            if dfn:
                origin = {}
                for e in dfn.get("edges", []):
                    origin[e["source"] if q == "callers" else e["target"]] = (e.get("metadata") or {}).get("resolvedBy")
                for c in dfn.get(field, []):
                    if "calls" not in c.get("relationships", []):
                        dropped += 1
                        continue
                    if q == "callers":  # 호출자는 호출 줄로 정규화, 줄이 없으면 호출자 시작 줄
                        for ln in (c.get("lines") or [c.get("startLine")]):
                            items.append({"file": c.get("filePath"), "line": ln, "name": c.get("name"), "kind": "calls", "origin": origin.get(c["id"]), "raw": c["id"]})
                    else:  # 피호출자는 정의 위치로 정규화
                        items.append({"file": c.get("filePath"), "line": c.get("startLine"), "name": c.get("name"), "kind": "calls", "origin": origin.get(c["id"]), "raw": c["id"]})
            o.write(json.dumps({"fn": r["key"], "q": q, "narrowed": narrowed, "pick": why, "items": items, "dropped_non_calls": dropped,
                                "truncated": (dfn or {}).get("truncated") if dfn else (d or {}).get("truncated"), "ambiguous_after": (d or {}).get("ambiguous"),
                                "rc": p.returncode, "stderr": p.stderr[-2000:], "elapsed_s": el, "raw": d}, ensure_ascii=False) + "\n")
    for ik, file in IFACES:
        name = ik.rsplit(".", 1)[1]
        d, p, el = cg(["implementations", name, "-f", file])
        defs = [x for x in (d or {}).get("definitions", []) if x["definition"].get("filePath") == file and x["definition"].get("name") == name]
        impl = [{"file_path": x.get("filePath"), "name": x.get("name")} for x in (defs[0].get("implementations", []) if len(defs) == 1 else [])]
        o.write(json.dumps({"fn": M + ik, "q": "implementations", "pick": len(defs), "resp": json.dumps({"implementations": impl}),
                            "rc": p.returncode, "stderr": p.stderr[-2000:], "elapsed_s": el, "raw": d}, ensure_ascii=False) + "\n")
print("done")
