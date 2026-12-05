#!/usr/bin/env python3
"""a227 v4 CGC(CodeGraphContext 0.6.13) 질의 — cgc 가 쓴 Kùzu DB 를 읽기 전용으로 직접 엶(design W3 · X4 · X8).

실행 조건(X8): 격리 래퍼(`$ISO/cgc/etc/cgc-sandbox.sh`) 안에서 `env -i` · cgc venv python `-I` 로만 돌림. 질의는 순차로만(병렬 금지).
import 는 표준 라이브러리 + `kuzu` 뿐임. cgc 패키지(이름: codegraph + context)는 import 하지 않음 —
  cgc 내부 코드(설정 · 로깅 · 공유 DB 경로)를 타지 않게 하려는 것. 단언: `grep -nE '^\\s*(import|from)\\s+codegraphcontext'` 0 줄,
  그리고 실행 끝에 sys.modules 에 그 이름이 없음을 출력(아래 `cgc_module_loaded`).
cgc `analyze callers` · `cgc query` stdout 은 쓰지 않음(W3.2: 이름 · 경로로만 고르고 빈 결과면 저장소 전체 이름 검색으로 넘어감,
  Rich 접기 · 마크업이 JSON 을 깸).

사용:
  query_cgc.py stats    <db> <out.json>                    — File · Function · CALLS · HEURISTIC_CALLS 수, Function (path, line) 전부(X3 W2.2 · X4.2)
  query_cgc.py controls <db> <prefix> <controls.json> <out.json> — 양성 대조 엣지 3 개 존재 여부(W2.3 · X3)
  query_cgc.py query    <db> <prefix> <sample.json> <out.jsonl>  — 표본 40 함수의 호출자 · 피호출자(판정 칸 = 호출자)

CGC Go 이름 규칙(r1 2절 · W3.5, cgc 0.6.13 `tools/languages/go.py` 기준 — 읽기만 했음):
  - Function 노드 `name` 은 메서드 이름만이고 수신자는 `receiver_type` · `class_context` 에 `*` 를 뗀 타입 문자열(`_extract_receiver` 361행,
    `_find_functions` 235 · 297-312행). 그래서 같은 파일의 동명 메서드가 이름으로는 안 갈리므로 대상은 (path, line_number) 로 고름.
  - `line_number` = `func_node.start_point[0] + 1`(308행) — 1 기준 `func` 키워드 줄. 정답 `start`(answers.go `fset.Position(d.Pos()).Line`)와 같음.
  - 함수 리터럴은 노드가 없고 그 안의 호출은 감싼 FuncDecl 로 귀속(`_get_parent_context` 110행) — 정답 D3 규칙과 같음.
  - 패키지 수준 호출의 호출자는 File 노드(줄 없음 → c.line_number null)이고 CALLS 엣지 `line_number` 가 호출 줄임 → metrics 가 `<pkg>.init` 으로 정규화.
  - tier ≥ 8 은 HEURISTIC_CALLS, 나머지(tier 없음 포함)는 CALLS(`tools/indexing/persistence/writer.py` relationship_label_for_row 943-949행).
  - 경로는 래퍼 안 절대 · resolve 경로(`writer.py` `_normalize_path`). 접두사(<prefix>) 떼기는 metrics.py `cgc_strip` 이 함(실패 시 절대경로 그대로 → norm_fail).
"""
import json
import sys
import time

import kuzu

BUFFER_POOL = 1 << 30  # X8 · r2 N12: 1 GiB 명시(0 이면 시스템 메모리 약 80 % 예약 — 운영 엔진과 같은 호스트)

CALLERS = ("MATCH (c)-[r:CALLS|HEURISTIC_CALLS]->(t:Function) WHERE t.path = $p AND t.line_number = $l "
           "RETURN label(c), c.name, c.path, c.line_number, r.line_number, label(r), r.resolution_tier, r.confidence, r.confidence_label")
CALLEES = ("MATCH (t:Function)-[r:CALLS|HEURISTIC_CALLS]->(c:Function) WHERE t.path = $p AND t.line_number = $l "
           "RETURN label(c), c.name, c.path, c.line_number, r.line_number, label(r), r.resolution_tier, r.confidence, r.confidence_label")
TARGET = "MATCH (t:Function) WHERE t.path = $p AND t.line_number = $l RETURN count(t)"


def rows(conn, q, params=None):
    res = conn.execute(q, params or {})
    out = []
    while res.has_next():
        out.append(res.get_next())
    return out


def open_ro(db):
    d = kuzu.Database(db, read_only=True, buffer_pool_size=BUFFER_POOL)
    return d, kuzu.Connection(d)


def stats(db, outp):
    d, c = open_ro(db)
    counts = {"File": rows(c, "MATCH (f:File) RETURN count(f)")[0][0],
              "Function": rows(c, "MATCH (f:Function) RETURN count(f)")[0][0],
              "CALLS": rows(c, "MATCH ()-[r:CALLS]->() RETURN count(r)")[0][0],
              "HEURISTIC_CALLS": rows(c, "MATCH ()-[r:HEURISTIC_CALLS]->() RETURN count(r)")[0][0]}
    go_files = rows(c, "MATCH (f:File) WHERE f.path ENDS WITH '.go' RETURN count(f)")[0][0]
    fr = rows(c, "MATCH (f:Function) RETURN f.path, f.line_number")
    json.dump({"db": db, "counts": dict(counts, go_File=go_files), "function_rows": fr, "cgc_module_loaded": "codegraphcontext" in sys.modules},
              open(outp, "w"))
    print(json.dumps({"counts": dict(counts, go_File=go_files), "function_rows": len(fr), "cgc_module_loaded": "codegraphcontext" in sys.modules}))


def controls(db, prefix, cpath, outp):
    d, c = open_ro(db)
    res = {}
    for name, e in json.load(open(cpath)).items():
        got = rows(c, CALLERS, {"p": prefix + e["callee_file"], "l": e["callee_start"]})
        hit = [r for r in got if r[2] == prefix + e["caller_file"] and (r[4] == e["call_line"] or (r[0] == "Function" and r[3] == e["caller_start"]))]
        res[name] = {"edge": e, "target_nodes": rows(c, TARGET, {"p": prefix + e["callee_file"], "l": e["callee_start"]})[0][0],
                     "present": bool(hit), "matching_rows": hit}
    res["cgc_module_loaded"] = "codegraphcontext" in sys.modules
    json.dump(res, open(outp, "w"), indent=1, ensure_ascii=False)
    print(json.dumps({k: (v["present"], v["target_nodes"]) if isinstance(v, dict) else v for k, v in res.items()}))


def query(db, prefix, sample, outp):
    d, c = open_ro(db)
    with open(outp, "w") as o:
        for r in json.load(open(sample))["rows"]:
            p = {"p": prefix + r["file"], "l": r["start"]}
            n = rows(c, TARGET, p)[0][0]
            pick = "ok" if n == 1 else ("none" if n == 0 else "ambiguous:%d" % n)
            for q, cy in (("callers", CALLERS), ("callees", CALLEES)):
                t0 = time.time()
                rr = rows(c, cy, p) if pick == "ok" else []  # 노드 없음 · 모호 → 그 함수의 정답은 FN(W3.3)
                o.write(json.dumps({"fn": r["key"], "q": q, "pick": pick, "target_nodes": n, "rows": rr,
                                    "elapsed_s": round(time.time() - t0, 4)}, ensure_ascii=False) + "\n")
    print(json.dumps({"done": True, "cgc_module_loaded": "codegraphcontext" in sys.modules}))


if __name__ == "__main__":
    mode, args = sys.argv[1], sys.argv[2:]
    {"stats": stats, "controls": controls, "query": query}[mode](*args)
