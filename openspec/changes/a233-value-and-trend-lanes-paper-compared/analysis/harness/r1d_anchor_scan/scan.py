#!/usr/bin/env python3
# a233 로트 D — 옛 변이 하네스의 앵커가 로트 D 가 고친 줄에 걸려 어긋나게 되었는지 셈(브리프 「옛 하네스 … 앵커가 걸린 줄」).
# analysis/harness/*/mutate.py 를 실행하지 않고 파이썬 AST 로 읽어 글자 상수를 전부 모음 → 로트 D 가 고친 생산 파일 다섯 각각에서
# 옛 쪽(인자 커밋) 바이트에 정확히 한 번 나오던 상수가 새 쪽(작업 트리)에서 한 번이 아니게 된 것을 찍음(파일 · 하네스 · 그 상수가 든 변이 id).
# 변이 id 는 상수가 든 가장 가까운 튜플의 첫 글자 원소(「("G1", …)」 꼴)로 셈 — 변수에 담긴 앵커(PRIOR 등)는 그 변수를 쓰는 튜플을 따로 찾지 않고 변수 이름을 찍음.
# 실행: python3 -I <this> <워크트리 루트> <옛 커밋>
import ast, glob, os, subprocess, sys

WT, BASE = os.path.abspath(sys.argv[1]), sys.argv[2]
FILES = ["minute.go", "fill.go", "account.go", "lanea.go", "report.go", "rules_dump.go"]
PKG = "tools/a233-lane-paper-compare"
old = {f: subprocess.run(["git", "-C", WT, "show", f"{BASE}:{PKG}/{f}"], capture_output=True, text=True, check=True).stdout for f in FILES}
new = {f: open(os.path.join(WT, PKG, f), encoding="utf-8").read() for f in FILES}
hits = []
for h in sorted(glob.glob(os.path.join(WT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/*/mutate.py"))):
    tree = ast.parse(open(h, encoding="utf-8").read())
    parent = {}
    for n in ast.walk(tree):
        for c in ast.iter_child_nodes(n):
            parent[c] = n
    for n in ast.walk(tree):
        if not (isinstance(n, ast.Constant) and isinstance(n.value, str) and len(n.value) >= 8):
            continue
        for f in FILES:
            if old[f].count(n.value) == 1 and new[f].count(n.value) != 1:
                mid, p = None, parent.get(n)
                while p is not None and mid is None:
                    if isinstance(p, ast.Tuple) and p.elts and isinstance(p.elts[0], ast.Constant) and isinstance(p.elts[0].value, str) and len(p.elts[0].value) <= 8:
                        mid = p.elts[0].value
                    elif isinstance(p, ast.Assign):
                        mid = "var " + ",".join(getattr(t, "id", "?") for t in p.targets)
                    p = parent.get(p)
                hits.append((os.path.basename(os.path.dirname(h)), mid, f, new[f].count(n.value), n.value[:90].replace("\n", "⏎")))
for x in hits:
    print(*x, sep=" | ")
print("어긋난 앵커:", len(hits), "· 하네스", len({x[0] for x in hits}))
