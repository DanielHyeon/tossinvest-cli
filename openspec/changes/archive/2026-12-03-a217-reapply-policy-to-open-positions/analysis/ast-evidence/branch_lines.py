"""ast.json 의 branches[] 를 그 줄의 소스 원문과 나란히 적어 branch-lines.txt 를 만듦.

실행: python3 <이 파일> (저장소 루트에서). 손으로 고른 분기 없음 — AST 가 열거한 것 전부를 기계적으로 적음.
"""

import hashlib
import json
import pathlib
import subprocess

HERE = pathlib.Path(__file__).resolve().parent
ROOT = pathlib.Path(subprocess.check_output(["git", "rev-parse", "--show-toplevel"], cwd=HERE, text=True).strip())


def main() -> None:
    head = subprocess.check_output(["git", "rev-parse", "--short=9", "HEAD"], cwd=ROOT, text=True).strip()
    out = [f"# 기계 생성: 각 ast.json 의 branches[] 를 그 줄의 소스 원문과 나란히 적음 (HEAD {head})", ""]
    for path in sorted(HERE.glob("*.ast.json")):
        data = json.loads(path.read_text(encoding="utf-8"))
        source = (ROOT / data["file"]).read_bytes()
        lines = source.decode("utf-8").splitlines()
        sha = hashlib.sha256(source).hexdigest()
        assert sha == data["source_sha256"], f"{path.name}: 소스가 AST 산출 뒤 바뀜"
        branches = data.get("branches") or []
        returns = data.get("returns") or data.get("early_returns") or []
        out.append(f"## {path.name}  file={data['file']} {data['start']['line']}-{data['end']['line']} "
                   f"sha256={sha[:12]} branches={len(branches)} returns={len(returns)}")
        for branch in branches:
            line = branch["at"]["line"]
            out.append(f"  {branch['id']:<5} {branch['kind']:<12} L{line}: {lines[line - 1].strip()}")
        out.append("")
    (HERE / "branch-lines.txt").write_text("\n".join(out), encoding="utf-8")


if __name__ == "__main__":
    main()
