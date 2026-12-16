#!/usr/bin/env python3
# a233 r1d2 Branch Test Map 정렬 — 편집 전/후 AST(tools/logic-map 산출물)의 분기를 「종류 + 그 줄의 소스 글자」 로 difflib 정렬해
# 옛 id → 새 id 를 맞대고, 새로 생긴 분기 · 사라진 분기를 따로 적음(분기 번호는 위치라 손 재번호를 하지 않음 — 기억 「분기 번호는 위치다」).
# 편집 전 소스는 git show <BASE>:<file>, 편집 후는 <HEAD>:<file> 에서 읽음(작업 트리 아님 — 측정 순간 고정).
# 실행: python3 -I btm.py <워크트리 루트> <BASE 커밋> <HEAD 커밋> [<접두> <함수>...]  — 접두 · 함수를 주지 않으면 r1d2 다섯(r1d3 후속에서 인자 추가)
import difflib, json, os, subprocess, sys

ROOT, BASE, HEAD = os.path.abspath(sys.argv[1]), sys.argv[2], sys.argv[3]
AST = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/ast-evidence")
PREFIX = sys.argv[4] if len(sys.argv) > 4 else "r1d2"
FUNCS = sys.argv[5:] or ["openRecordedOfficial", "sourceRecorder.RoundTrip", "reporter.head", "regular", "Account.fillDay"]


def src(rev, f):
    return subprocess.run(["git", "-C", ROOT, "show", f"{rev}:{f}"], check=True, capture_output=True, text=True).stdout.split("\n")


def seq(d, lines):
    return [(b["id"], b["kind"], b["at"]["line"], lines[b["at"]["line"] - 1].strip()) for b in d["branches"] or []]


for fn in FUNCS:
    old = json.load(open(os.path.join(AST, f"{PREFIX}--{fn}.before.ast.json")))
    new = json.load(open(os.path.join(AST, f"{PREFIX}--{fn}.after.ast.json")))
    assert old["file"] == new["file"]
    so, sn = seq(old, src(BASE, old["file"])), seq(new, src(HEAD, new["file"]))
    print(f"## {fn} ({new['file']}) 분기 {len(so)} → {len(sn)} · 반환 {len(old['returns'] or [])} → {len(new['returns'] or [])}")
    sm = difflib.SequenceMatcher(a=[(k, t) for _, k, _, t in so], b=[(k, t) for _, k, _, t in sn], autojunk=False)
    for tag, i1, i2, j1, j2 in sm.get_opcodes():
        if tag == "equal":
            moved = [(so[i][0], sn[j][0]) for i, j in zip(range(i1, i2), range(j1, j2)) if so[i][0] != sn[j][0]]
            print(f"  같음 {i2 - i1}개" + (f" (번호만 바뀜: {', '.join(f'{a}→{b}' for a, b in moved)})" if moved else ""))
            continue
        for i in range(i1, i2):
            print(f"  - 사라짐 {so[i][0]} {so[i][1]} @{so[i][2]}: {so[i][3]}")
        for j in range(j1, j2):
            print(f"  + 새로 {sn[j][0]} {sn[j][1]} @{sn[j][2]}: {sn[j][3]}")
    print()
