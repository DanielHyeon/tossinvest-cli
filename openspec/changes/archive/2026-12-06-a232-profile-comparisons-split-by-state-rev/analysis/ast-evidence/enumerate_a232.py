#!/usr/bin/env python3
"""a232 1.2 근거 산출물: 편집 전(git 객체) 대상 함수 내부를 AST 로 열거해 proposal 의 열쇠 · 판본 주장과 대조함.

- G5: compare_report.go `renderProfileComparison` — tools/logic-map AST(ast.json)의 fmt.Sprintf 호출 좌표 줄에서 짝 열쇠 인자를 뽑고,
  함수 범위(ast start~end) 안에 `StateRev` 가 나오는 줄을 셈.
- P3: profile_eval.py `evaluate` — 짝 열쇠 `key = tuple(...)` 의 필드 목록, 함수 안 'state_rev' 문자열 상수 자리.
- P2: prereg_eval.py `load_ledger` 분기 · 거름 조건, 모듈 안 모든 `load_ledger(...)` 호출 자리(인자) — legacy 호출 자리가 판본을 보는지.
a181 analysis/ast-evidence/enumerate_prereg_eval.py 의 describe 를 옮김. 대상은 git 객체라 작업 트리 편집과 무관하게 같은 결과.

사용: python3 -I -B enumerate_a232.py [git 객체(기본 d540d652b)] > base-ast-enumeration.txt
"""
import ast
import json
import pathlib
import re
import subprocess
import sys

HERE = pathlib.Path(__file__).resolve().parent
ROOT = pathlib.Path(subprocess.run(["git", "-C", str(HERE), "rev-parse", "--show-toplevel"],
                                   capture_output=True, text=True, check=True).stdout.strip())
GO = "tools/a128-jev-shadow-probe/compare_report.go"
PE = "tools/a128-jev-shadow-probe/profile_eval.py"
PR = "openspec/changes/a128-jev-shadow-judgment-probe/analysis/prereg_eval.py"
AST_JSON = HERE.parent / "pre-design" / "renderProfileComparison.ast.json"
FLOW = (ast.If, ast.For, ast.While, ast.Try, ast.ExceptHandler, ast.Return, ast.Continue, ast.Break, ast.Raise,
        ast.comprehension)


def blob(obj, path):
    return subprocess.run(["git", "-C", str(ROOT), "cat-file", "-p", f"{obj}:{path}"], capture_output=True, text=True,
                          check=True).stdout


def describe(node):
    kind = type(node).__name__
    if isinstance(node, (ast.If, ast.While)):
        return f"{kind} test={ast.unparse(node.test)}"
    if isinstance(node, ast.For):
        return f"{kind} {ast.unparse(node.target)} in {ast.unparse(node.iter)}"
    if isinstance(node, ast.comprehension):
        conds = " ".join(f"if {ast.unparse(c)}" for c in node.ifs)
        return f"comprehension {ast.unparse(node.target)} in {ast.unparse(node.iter)} {conds}".rstrip()
    if isinstance(node, ast.ExceptHandler):
        return f"except {ast.unparse(node.type) if node.type else '(전부)'}"
    if isinstance(node, (ast.Return, ast.Raise)):
        val = node.value if isinstance(node, ast.Return) else node.exc
        return f"{kind} {ast.unparse(val) if val is not None else ''}".rstrip()
    return kind


def flow(fn):
    for node in sorted((n for n in ast.walk(fn) if isinstance(n, FLOW)),
                       key=lambda n: getattr(n, "lineno", None) or n.target.lineno):
        print(f"  L{getattr(node, 'lineno', None) or node.target.lineno}: {describe(node)}")


def str_consts(fn, needle):
    return sorted({n.lineno for n in ast.walk(fn) if isinstance(n, ast.Constant) and isinstance(n.value, str)
                   and needle in n.value})


def main(argv):
    obj = argv[1] if len(argv) > 1 else "d540d652b"
    print(f"# 대상 git 객체 {obj}")

    # G5 — Go: logic-map AST 좌표로 범위 · 호출 줄을 고름(손으로 줄을 고르지 않음)
    src = blob(obj, GO)
    a = json.loads(AST_JSON.read_text(encoding="utf-8"))
    import hashlib
    print(f"\n## G5 {GO} renderProfileComparison  ast source_sha256 일치 = "
          f"{hashlib.sha256(src.encode()).hexdigest() == a['source_sha256']}  범위 L{a['start']['line']}-{a['end']['line']}"
          f"  AST branches {len(a['branches'])}")
    lines = src.splitlines()
    for c in a["calls"]:
        if c["text"] == "fmt.Sprintf":
            ln = c["at"]["line"]
            fields = re.findall(r"\brow\.(\w+)", lines[ln - 1])
            print(f"  fmt.Sprintf L{ln}: row 필드 {len(fields)}개 {fields}")
    rev = [i for i in range(a["start"]["line"], a["end"]["line"] + 1) if "StateRev" in lines[i - 1]]
    print(f"  함수 범위 안 'StateRev' 가 나오는 줄: {rev or '없음'}")

    # P3 — profile_eval.evaluate
    tree = ast.parse(blob(obj, PE))
    fns = {n.name: n for n in tree.body if isinstance(n, ast.FunctionDef)}
    fn = fns["evaluate"]
    print(f"\n## P3 {PE} evaluate (줄 {fn.lineno}-{fn.end_lineno})")
    flow(fn)
    for n in ast.walk(fn):
        if isinstance(n, ast.Assign) and any(isinstance(t, ast.Name) and t.id == "key" for t in n.targets):
            gen = n.value.args[0] if isinstance(n.value, ast.Call) and n.value.args else None
            names = [e.value for e in gen.generators[0].iter.elts] if isinstance(gen, ast.GeneratorExp) else []
            print(f"  짝 열쇠 L{n.lineno}: 필드 {len(names)}개 {names}")
    print(f"  'state_rev' 문자열 상수 줄: {str_consts(fn, 'state_rev') or '없음'}")

    # P2 — prereg_eval.load_ledger · 호출 자리
    tree = ast.parse(blob(obj, PR))
    fns = {n.name: n for n in tree.body if isinstance(n, ast.FunctionDef)}
    fn = fns["load_ledger"]
    print(f"\n## P2 {PR} load_ledger (줄 {fn.lineno}-{fn.end_lineno})  인자 {[x.arg for x in fn.args.args]} "
          f"기본값 {[ast.unparse(d) for d in fn.args.defaults]}")
    flow(fn)
    print("  load_ledger 호출 자리(모듈 전체, 함수 이름 · 인자):")
    for top in tree.body:
        for n in ast.walk(top):
            if isinstance(n, ast.Call) and isinstance(n.func, ast.Name) and n.func.id == "load_ledger":
                print(f"    L{n.lineno} in {getattr(top, 'name', '(모듈)')}: {ast.unparse(n)}")
    known = [ast.unparse(n) for n in tree.body if isinstance(n, ast.Assign)
             and any(isinstance(t, ast.Name) and "KNOWN" in t.id for t in n.targets)]
    print(f"  모듈 최상위 *KNOWN* 상수: {known}")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
