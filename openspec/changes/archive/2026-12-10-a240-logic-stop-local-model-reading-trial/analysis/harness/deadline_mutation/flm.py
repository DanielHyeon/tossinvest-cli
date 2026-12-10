"""고친 함수의 갈래(if · for · try/except/finally · return · raise)를 AST 로 열거함. 인자: 파일 경로 · 라벨 [· 함수 이름…]."""
import ast, sys

FUNCS = ("ask", "cmd_run", "cmd_smoke", "main", "_on_sigterm")
path, label = sys.argv[1], sys.argv[2]
FUNCS = tuple(sys.argv[3:]) or FUNCS  # 함수 이름을 주면 그것만(클래스 안 메서드 포함)
src = open(path, encoding="utf-8").read()
tree = ast.parse(src)
print(f"--- {label}")
for fn in ast.walk(tree):
    if not isinstance(fn, ast.FunctionDef) or fn.name not in FUNCS:
        continue
    print(f"[{fn.name}] {fn.lineno}~{fn.end_lineno}")
    rel = lambda n: n.lineno - fn.lineno  # 선언으로부터의 거리
    for n in ast.walk(fn):
        if isinstance(n, ast.If):
            print(f"  +{rel(n):>3} if {ast.unparse(n.test)}")
        elif isinstance(n, ast.For):
            print(f"  +{rel(n):>3} for {ast.unparse(n.target)} in {ast.unparse(n.iter)}")
        elif isinstance(n, ast.Try):
            hs = [ast.unparse(h.type) if h.type else "(bare)" for h in n.handlers]
            print(f"  +{rel(n):>3} try · except {hs} · finally {'있음' if n.finalbody else '없음'}")
        elif isinstance(n, ast.Return):
            print(f"  +{rel(n):>3} return {ast.unparse(n.value) if n.value else ''}"[:140])
        elif isinstance(n, ast.Raise):
            print(f"  +{rel(n):>3} raise {ast.unparse(n.exc) if n.exc else ''}"[:140])
        elif isinstance(n, ast.Global):
            print(f"  +{rel(n):>3} global {', '.join(n.names)}")
        elif isinstance(n, ast.Expr) and isinstance(n.value, ast.Call) and ast.unparse(n.value.func).startswith("signal."):
            print(f"  +{rel(n):>3} {ast.unparse(n.value)}")
