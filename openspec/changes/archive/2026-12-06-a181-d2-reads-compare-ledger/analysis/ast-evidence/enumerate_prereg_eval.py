#!/usr/bin/env python3
"""a181 근거 산출물: 편집 전 prereg_eval.py 의 D2 경로 함수 내부를 Python ast 로 열거함.

design.md 의 주장(build_bars·d2_index 는 넘겨받은 state 전부를 씀, load_ledger·load_states 기존 동작,
--d2 는 legacy 원장만 읽음)을 손으로 읽지 않고 AST 로 대조하려고 만듦.
대상은 git 객체(기본 = main blob f9bf92e57)라 작업 트리 편집과 무관하게 같은 결과가 나옴.

사용: python3 -I -B enumerate_prereg_eval.py [git 객체]  > base-ast-enumeration.txt
"""
import ast
import pathlib
import subprocess
import sys

HERE = pathlib.Path(__file__).resolve().parent
# 저장소 루트는 git 에게 물어 유도함 — 절대경로를 박지 않음
ROOT = pathlib.Path(subprocess.run(["git", "-C", str(HERE), "rev-parse", "--show-toplevel"],
                                   capture_output=True, text=True, check=True).stdout.strip())
FUNCS = ("load_ledger", "load_states", "build_bars", "d2_books", "d2_index", "d2_trades", "evaluate_d2", "main")
FLOW = (ast.If, ast.For, ast.While, ast.Try, ast.ExceptHandler, ast.Return, ast.Continue, ast.Break, ast.Raise,
        ast.comprehension)


def describe(node):
    """분기·반복·탈출 노드 한 줄 요약. 조건·반복 대상은 ast.unparse 원문 그대로 씀."""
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


def main(argv):
    obj = argv[1] if len(argv) > 1 else "f9bf92e57"
    src = subprocess.run(["git", "-C", str(ROOT), "cat-file", "-p", obj], capture_output=True, text=True,
                         check=True).stdout
    tree = ast.parse(src)
    defs = {n.name: n for n in tree.body if isinstance(n, ast.FunctionDef)}
    print(f"# 대상 git 객체 {obj}, 줄 {len(src.splitlines())}, 최상위 함수 {len(defs)}개")
    for name in FUNCS:
        fn = defs[name]
        params = [a.arg for a in fn.args.args]
        defaults = [ast.unparse(d) for d in fn.args.defaults]
        print(f"\n## {name}  (줄 {fn.lineno}-{fn.end_lineno})  인자 {params} 기본값 {defaults}")
        for node in sorted((n for n in ast.walk(fn) if isinstance(n, FLOW)),
                           key=lambda n: (getattr(n, "lineno", getattr(getattr(n, "target", None), "lineno", 0)))):
            line = getattr(node, "lineno", None) or node.target.lineno
            print(f"  L{line}: {describe(node)}")
        calls = sorted({ast.unparse(n.func) for n in ast.walk(fn) if isinstance(n, ast.Call)})
        print(f"  호출: {calls}")
        # D2 함수가 라벨을 읽는지 — labels 이름이 본문에 나오는 줄
        lab = sorted({n.lineno for n in ast.walk(fn) if isinstance(n, ast.Name) and n.id == "labels"})
        print(f"  'labels' 이름이 나오는 줄: {lab or '없음'}")
    # 모듈 전체에서 compare 경로·state_rev 문자열이 있는지(편집 전 = 없어야 design 의 「legacy 만 읽음」과 맞음)
    consts = [n for n in ast.walk(tree) if isinstance(n, ast.Constant) and isinstance(n.value, str)]
    for needle in ("shadow-ledger-compare", "state_rev", "shadow-ledger"):
        hits = sorted({n.lineno for n in consts if needle in n.value})
        print(f"\n문자열 상수에 '{needle}' 포함: 줄 {hits or '없음'}")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
