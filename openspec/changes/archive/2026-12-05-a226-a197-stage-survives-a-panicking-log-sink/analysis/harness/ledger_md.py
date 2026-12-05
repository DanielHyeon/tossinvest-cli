#!/usr/bin/env python3
"""a226 4.1 — 변이 원장 두 판(ledger-notag.json · ledger-tag.json)을 ledger.md 표 하나로 모음(손으로 옮긴 판정 0).
사용: python3 -I ledger_md.py <mutation-dir>
"""
import json
import sys
from pathlib import Path

D = Path(sys.argv[1])
EXPECT = {  # design 「변이」 가 이름 댄 잡는 시험(대조용 — 판정은 실행 결과)
    "M1": "시험 1 · 2", "M2": "시험 1 빈 목록 갈래 (나)", "M9": "시험 1 (나)", "M3": "시험 3 · 4", "M4": "시험 5",
    "M5": "시험 5", "M5p": "시험 5", "M6a": "시험 6", "M6b": "시험 6", "M7": "시험 8",
    "P1": "TestA225EvidenceOpsQueries(0 개 일치 실패)", "P2": "(Manager: 개수 검사 또는 archive 패턴 중 하나 — P1 이 잡음)",
}
runs = {name: json.loads((D / f"ledger-{name}.json").read_text()) for name in ("notag", "tag")}
extra = {name: json.loads((D / f"ledger-a225-{name}.json").read_text()) for name in ("notag", "tag") if (D / f"ledger-a225-{name}.json").exists()}
rows = {}
for name, run in list(runs.items()) + list(extra.items()):
    for m in run["mutants"]:
        rows.setdefault(m["id"], {"desc": m["mutation"], "files": m["files"]})[name] = m
out = ["# a226 변이 원장(tasks 4.1)", "",
       f"- 사본: `git archive {runs['notag']['rev'][:9]}`(pid 붙은 디렉터리), 무변이 대조군 GREEN 뒤 변이마다 원본 바이트로 되돌리고(sha) 치환(정확히 1 회 일치) — "
       "실제 worktree 의 HEAD · 대상 파일 sha 시작 · 끝 동일 단언(`ledger-*.log`). 하네스 `analysis/harness/mutation_ledger.py`, 표는 `ledger_md.py` 가 JSON 에서 만듦.",
       f"- 선택 시험: `go test -count=1 -run '{runs['notag']['run']}' ./internal/app/engine/` — 무태그 · `-tags tossos_testseams` 두 판.",
       "- FLM 이 찾은 새 분기 0(편집이 분기를 더하지 않음 — post AST branches 2 · 2 = pre) → 추가 N 변이 없음.", "",
       "| 변이 | 내용 | 무태그 | 태그 | 잡은 최상위 시험(무태그) | design 기대 |", "|---|---|---|---|---|---|"]
for mid, r in rows.items():
    failed = sorted({t.split("/")[0] for t in r["notag"]["failed_tests"]})  # 최상위 이름만(subtest 는 JSON 에 전부)
    shown = ", ".join(f"`{t}`" for t in failed)
    out.append(f"| {mid} | {r['desc']} | {r['notag']['verdict']} | {r['tag']['verdict']} | {shown or '—'} | {EXPECT.get(mid, '—')} |")
survived = [mid for mid, r in rows.items() if "SURVIVED" in (r["notag"]["verdict"], r["tag"]["verdict"])]
if extra:
    out += ["", f"- P1 · P2(Manager 추가 — a225OpsQueries 수리): 같은 하네스, 사본에 a225 archive 의 ops-queries.sql 을 더하고 `-run '{extra['notag']['run']}'`"
            f"(`ledger-a225-*.json` · `.log`, rev {extra['notag']['rev'][:9]}).",
            "- **P2 SURVIVED 사유**: 지금 트리에는 일치가 정확히 하나라 개수 검사가 판정에 들어가지 않음. 0 개면 검사 없이도 `found[0]` 색인 패닉으로 시험이 실패(조용히 통과하지 않음), "
            "2 개 이상(활성 · archive 동시 존재)은 고정물 없이 도달 불가 — 그때 검사가 없으면 첫 파일을 조용히 읽음. 새 고정물 시험은 더하지 않음(Manager 지시 범위 = 변이 하나, P1 이 CAUGHT)."]
out += ["", f"결론: {len(rows)} 변이 × 두 판 — 살아남은 변이 {len(survived)}" + (f"({', '.join(survived)})" if survived else "") + ".", ""]
(D / "ledger.md").write_text("\n".join(out), encoding="utf-8")
print("\n".join(out))
