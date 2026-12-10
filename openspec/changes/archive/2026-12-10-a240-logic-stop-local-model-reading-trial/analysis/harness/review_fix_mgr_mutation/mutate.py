"""a240 외부 리뷰 수리(fbf7ce186) Manager 독립 변이 — 구현자 목록(F1 · F2a~e · F3a~h)과 다른 축 다섯.

사본(임시 폴더)에서만 한 가지씩 바꿔 시험 전건을 돌림 · 무변이 대조군이 GREEN 이 아니면 멈춤 · 앵커는 정확히 1회 · 원본 sha256 전후 대조.
실행: python3 -I mutate.py   (가짜 서버만 씀 — 모델 서버 호출 0)
"""
import hashlib, os, shutil, subprocess, sys, tempfile
from pathlib import Path

HARN = Path(__file__).resolve().parents[1]
FILES = ["run_trial.py", "make_results.py", "test_run_trial.py", "test_make_results.py"]
M = [
    ("g0", None, None, None, "무변이 대조군"),
    ("g1", "make_results.py", "    if inside_git_worktree(out):\n", "    if inside_git_worktree(p):\n", "raw: 출력 경로가 아니라 입력 경로를 검사"),
    ("g2", "run_trial.py", "        signal.setitimer(signal.ITIMER_REAL, timeout)\n", "        signal.setitimer(signal.ITIMER_REAL, timeout * 3)\n", "요청 전체 시한을 세 배로"),
    ("g3", "run_trial.py",
     "        held = _hold_stop_signals()  # 여기부터 두 결과 파일을 다 쓸 때까지 SIGINT · SIGTERM 무시\n        if asked:\n            unload(base, a.model)\n",
     "        if asked:\n            unload(base, a.model)\n        held = _hold_stop_signals()\n", "run: 신호 무시를 모델 내림 뒤에야 시작(저장 구간만 보호)"),
    ("g4", "run_trial.py", "    for s, h in old.items():\n        signal.signal(s, h)\n", "    for s in old:\n        signal.signal(s, signal.SIG_DFL)\n", "구간 끝에 앞 처리기가 아니라 기본 동작으로 되돌림"),
    ("g5", "run_trial.py", "STOP_SIGNALS = (signal.SIGINT, signal.SIGTERM)\n", "STOP_SIGNALS = (signal.SIGINT,)\n", "정리 구간에서 SIGTERM 은 안 막음"),
]
sha = lambda: {f: hashlib.sha256((HARN / f).read_bytes()).hexdigest() for f in FILES}
before, survived = sha(), []
for mid, f, old, new, why in M:
    top = Path(tempfile.mkdtemp(prefix=f"a240-mgr-mut-{os.getpid()}-"))
    work = top / "analysis" / "harness"  # 시험이 자기 자리에서 두 칸 위의 design.md 를 읽으므로 같은 모양으로 둠
    work.mkdir(parents=True)
    shutil.copy(HARN.parents[1] / "design.md", top / "design.md")
    for x in FILES:
        shutil.copy(HARN / x, work / x)
    if f:
        s = (work / f).read_text(encoding="utf-8")
        if s.count(old) != 1:
            print(mid, "NOT_APPLIED", s.count(old)); sys.exit(2)
        (work / f).write_text(s.replace(old, new), encoding="utf-8")
    r = subprocess.run([sys.executable, "-m", "unittest", "discover", "-s", str(work), "-p", "test_*.py"],
                       capture_output=True, text=True, timeout=600, cwd=work)
    tail = r.stderr.strip().splitlines()[-1] if r.stderr.strip() else ""
    failed = sorted({l.split()[1] for l in r.stderr.splitlines() if l.startswith(("FAIL:", "ERROR:"))})
    verdict = "GREEN" if r.returncode == 0 else "CAUGHT"
    if mid == "g0":
        print(mid, verdict, "|", why, "|", tail)
        if r.returncode != 0:
            print("무변이 대조군이 GREEN 이 아님 — 멈춤"); sys.exit(2)
    else:
        if r.returncode == 0:
            verdict = "SURVIVED"; survived.append(mid)
        print(mid, verdict, "|", why, "| rc", r.returncode, "|", tail, "| 잡은 시험:", ", ".join(failed)[:300])
    shutil.rmtree(top)
print("원본 sha256 불변:", sha() == before, "· 생존", survived)
sys.exit(1 if survived else 0)
