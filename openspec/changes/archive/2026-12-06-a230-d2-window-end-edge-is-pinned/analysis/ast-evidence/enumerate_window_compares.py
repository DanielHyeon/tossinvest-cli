#!/usr/bin/env python3
"""a230 근거 산출물: prereg_eval.py 의 D2 창 비교 자리를 Python ast 로 열거함.

proposal 의 주장(창 판정은 d2_trades 와 d2_add_compare 안 in_d2 두 자리, 세션 날짜 = UTC 날짜)을 손으로 읽지 않고
AST 로 대조하려고 만듦. 모듈 전체에서 D2_START·D2_END 를 비교하는 Compare 노드를 모두 세므로, 대상 세 함수 밖에
창 비교가 숨어 있으면 「함수 밖」 줄로 드러남. 대상은 git 객체(기본 = base 6bd2f0e5e 의 blob)라 작업 트리 편집과 무관함.

사용: python3 -I -B enumerate_window_compares.py [git 객체]  > base-window-compares.txt
"""
import ast
import pathlib
import subprocess
import sys

HERE = pathlib.Path(__file__).resolve().parent
# 저장소 루트는 git 에게 물어 유도함 — 절대경로를 박지 않음(archive 로 경로가 옮겨 가도 동작)
ROOT = pathlib.Path(subprocess.run(["git", "-C", str(HERE), "rev-parse", "--show-toplevel"],
                                   capture_output=True, text=True, check=True).stdout.strip())
TARGET = "openspec/changes/a128-jev-shadow-judgment-probe/analysis/prereg_eval.py"
FUNCS = ("session_date", "d2_trades", "d2_add_compare")
WINDOW = {"D2_START", "D2_END"}


def names(node):
    return {n.id for n in ast.walk(node) if isinstance(n, ast.Name)}


def enclosing(tree):
    """노드 → 그 노드를 품은 가장 안쪽 함수 이름(중첩 함수는 바깥.안쪽)."""
    owner = {}

    def visit(node, path):
        for child in ast.iter_child_nodes(node):
            p = path + (child.name,) if isinstance(child, (ast.FunctionDef, ast.AsyncFunctionDef)) else path
            owner[child] = ".".join(p) or "(모듈)"
            visit(child, p)
    visit(tree, ())
    return owner


def main(argv):
    obj = argv[1] if len(argv) > 1 else f"6bd2f0e5e:{TARGET}"
    src = subprocess.run(["git", "-C", str(ROOT), "cat-file", "-p", obj], capture_output=True, text=True,
                         check=True).stdout
    tree = ast.parse(src)
    owner = enclosing(tree)
    defs = {n.name: n for n in tree.body if isinstance(n, ast.FunctionDef)}
    print(f"# 대상 git 객체 {obj}, 줄 {len(src.splitlines())}, 최상위 함수 {len(defs)}개")
    # 창 상수 정의
    for n in tree.body:
        if isinstance(n, ast.Assign) and names(n) & (WINDOW | {"D2_FINAL_AFTER"}):
            print(f"상수 L{n.lineno}: {ast.unparse(n)}")
    for name in FUNCS:
        fn = defs[name]
        print(f"\n## {name}  (줄 {fn.lineno}-{fn.end_lineno})")
        for r in (n for n in ast.walk(fn) if isinstance(n, ast.Return)):
            print(f"  L{r.lineno}: Return {ast.unparse(r.value)}")
        for c in sorted((n for n in ast.walk(fn) if isinstance(n, ast.Compare)), key=lambda n: (n.lineno, n.col_offset)):
            ops = [type(o).__name__ for o in c.ops]
            tag = "창 비교" if names(c) & WINDOW else "기타 비교"
            print(f"  L{c.lineno}: [{tag}] {owner[c]}: {ast.unparse(c)}  ops={ops}")
        calls = sorted({ast.unparse(n.func) for n in ast.walk(fn) if isinstance(n, ast.Call)
                        if ast.unparse(n.func) in ("session_date", "in_d2", "d2_trades")})
        print(f"  창 관련 호출: {calls}")
    # 모듈 전체 — 창 상수를 비교하는 자리 수(연산자 단위)와 그 자리를 품은 함수
    sites = []
    for c in sorted((n for n in ast.walk(tree) if isinstance(n, ast.Compare) and names(n) & WINDOW),
                    key=lambda n: (n.lineno, n.col_offset)):
        operands = [c.left] + c.comparators
        for i, op in enumerate(c.ops):
            pair = (ast.unparse(operands[i]), type(op).__name__, ast.unparse(operands[i + 1]))
            if names(operands[i]) & WINDOW or names(operands[i + 1]) & WINDOW:
                sites.append((c.lineno, owner[c], *pair))
    print(f"\n## 모듈 전체 창 상수 비교 연산자 자리: {len(sites)}개")
    for line, fn, l, op, r in sites:
        print(f"  L{line}: {fn}: {l} {op} {r}")
    others = sorted({fn for _, fn, *_ in sites} - {"d2_trades", "d2_add_compare.in_d2"})
    print(f"대상 두 함수(d2_trades · d2_add_compare.in_d2) 밖 자리: {others or '없음'}")
    # 창 상수 이름이 나오는 모든 줄(비교 아닌 쓰임 — 문구·출력)
    uses = sorted({(n.lineno, owner[n]) for n in ast.walk(tree) if isinstance(n, ast.Name) and n.id in WINDOW})
    print(f"창 상수 이름이 나오는 줄(전부): {[f'L{l} {f}' for l, f in uses]}")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
