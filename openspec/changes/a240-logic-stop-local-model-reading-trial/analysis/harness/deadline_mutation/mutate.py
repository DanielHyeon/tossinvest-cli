"""a240 하네스 시한 변이 — 사본에서만 한 가지씩 바꿔 시험을 돌림(원본은 sha256 전후 대조)."""
import hashlib, os, re, shutil, subprocess, sys, tempfile
from pathlib import Path

CH = Path(__file__).resolve().parents[3]  # change 디렉터리 — 절대경로를 박지 않고 이 파일 자리에서 유도함
SRC = CH / "analysis/harness/run_trial.py"
WORK = Path(tempfile.mkdtemp(prefix=f"a240-deadline-mut-{os.getpid()}-"))  # 사본은 임시 폴더에만

MUTANTS = [
    ("M0-control", "무변이 사본", None, None),
    ("M1-run-no-stop", "run: 멈춤을 빼고 계속 감",
     "                raise Unmeasured(f\"건당 시한 초과 — {r['id']} 에서 멈춤\")\n",
     "                pass\n"),
    ("M1s-smoke-no-stop", "smoke: 멈춤을 빼고 계속 감",
     "                raise Unmeasured(f\"건당 시한 초과 — [{shape}] 에서 멈춤\")\n",
     "                pass\n"),
    ("M2-no-wall-clock", "벽시계 검사를 뺌(소켓 시한만)",
     "    if raw is None or elapsed > TIMEOUT_S:\n",
     "    if raw is None:\n"),
    ("M3-no-sigint-reset", "SIGINT 처리기 되돌리기를 뺌",
     "    signal.signal(signal.SIGINT, signal.default_int_handler)\n", ""),
    ("M4-no-sigterm-handler", "SIGTERM 처리기를 뺌",
     "    signal.signal(signal.SIGTERM, _on_sigterm)\n", ""),
    ("M5-no-timeout-flag", "run: 시한 넘긴 건을 초과로 안 적음",
     "            j = judge_answer(r[\"emphasis\"], got[\"content\"])\n            if got[\"timeout\"]:\n                j[\"flags\"] = [\"timeout\"]\n",
     "            j = judge_answer(r[\"emphasis\"], got[\"content\"])\n"),
]


def sha(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()


before = sha(SRC)
print(f"원본 run_trial.py sha256 전: {before}")
src = SRC.read_text(encoding="utf-8")
for name, desc, old, new in MUTANTS:
    if WORK.exists():
        shutil.rmtree(WORK)
    (WORK / "analysis").mkdir(parents=True)
    shutil.copy2(CH / "design.md", WORK / "design.md")
    shutil.copytree(CH / "analysis/harness", WORK / "analysis/harness", ignore=shutil.ignore_patterns("__pycache__"))
    text = src
    if old is not None:
        assert src.count(old) == 1, f"{name}: 대상 줄 {src.count(old)}곳"
        text = src.replace(old, new)
    (WORK / "analysis/harness/run_trial.py").write_text(text, encoding="utf-8")
    p = subprocess.run([sys.executable, "-m", "unittest", "discover", "-s", str(WORK / "analysis/harness"), "-p", "test_*.py"],
                       capture_output=True, text=True, timeout=300)
    out = p.stdout + p.stderr
    bad = sorted(set(re.findall(r"^(?:FAIL|ERROR): (\S+)", out, re.M)))
    tail = [l for l in out.splitlines() if re.match(r"^(Ran |OK|FAILED)", l)]
    verdict = "GREEN" if p.returncode == 0 else "CAUGHT"
    print(f"===== {name} — {desc} → rc {p.returncode} {verdict}")
    for l in tail:
        print(f"  {l}")
    for b in bad:
        print(f"  실패 시험: {b}")
shutil.rmtree(WORK)
after = sha(SRC)
print(f"원본 run_trial.py sha256 후: {after} — {'같음' if before == after else '다름!'}")
