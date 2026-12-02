"""a214 증거: 지정한 Python 함수의 분기(If/Try)·return 을 AST 로 열거함(손 읽기 대신).

사용: python3 py_branches.py <file.py> <함수이름> [<함수이름> ...]
각 노드의 줄 번호와, 그 노드를 감싸는 최상위 if 의 조건 원문을 찍음 — gbrain 갈래 안/밖 판정용.
"""
import ast
import sys
from pathlib import Path

path = Path(sys.argv[1])
tree = ast.parse(path.read_text(encoding="utf-8"))
wanted = set(sys.argv[2:])
for node in ast.walk(tree):
    if isinstance(node, ast.FunctionDef) and node.name in wanted:
        print(f"## {path}:{node.lineno}-{node.end_lineno} def {node.name}({ast.unparse(node.args)})")
        for top in node.body:
            label = ast.unparse(top.test) if isinstance(top, ast.If) else type(top).__name__
            print(f"top {top.lineno}-{top.end_lineno}: {label[:90]}")
            for inner in ast.walk(top):
                if isinstance(inner, (ast.If, ast.Return, ast.Try)) and inner is not top:
                    text = ast.unparse(inner.test) if isinstance(inner, ast.If) else ast.unparse(inner)[:60] if isinstance(inner, ast.Return) else "try"
                    print(f"    {type(inner).__name__:6} {inner.lineno}: {text[:90]}")
