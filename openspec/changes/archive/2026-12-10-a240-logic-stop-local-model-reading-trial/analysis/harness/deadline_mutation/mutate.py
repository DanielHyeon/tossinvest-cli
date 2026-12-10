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
    # ---- 외부 리뷰 F1 · F2 · F3 수리(2026-12-10) — 다섯째 칸은 바꿀 파일(없으면 run_trial.py)
    ("F1-raw-no-guard", "make_results raw: 저장소 안 경로 거절을 뺌",
     "    if inside_git_worktree(out):\n", "    if False:\n", "make_results.py"),
    ("F2a-no-timer-set", "요청 전체 타이머를 안 걺",
     "        signal.setitimer(signal.ITIMER_REAL, timeout)\n", ""),
    ("F2b-no-disarm", "_request 의 finally 에서 타이머를 안 끔",
     "        signal.setitimer(signal.ITIMER_REAL, 0)  # 끝난 요청의 타이머가 뒤 코드에서 터지지 않게 끔\n",
     "        pass\n"),  # 빈 finally 는 SyntaxError 라 pass 로 바꿈(첫 판은 빈 줄로 바꿔 문법 오류로 「잡힘」 — 무효)
    ("F2c-handler-no-raise", "SIGALRM 처리기가 예외를 안 올림",
     "    raise TimeoutError\n", "    return\n"),
    ("F2d-no-handler-install", "SIGALRM 처리기를 안 걺(기본 동작 = 프로세스 끝남)",
     "        signal.signal(signal.SIGALRM, _on_alarm)\n", ""),
    ("F2e-handler-in-main-only", "SIGALRM 처리기를 open 에서 빼고 main 에서 한 번만 걺",
     (("        signal.signal(signal.SIGALRM, _on_alarm)\n", ""),
      ("    signal.signal(signal.SIGTERM, _on_sigterm)\n",
       "    signal.signal(signal.SIGTERM, _on_sigterm)\n    signal.signal(signal.SIGALRM, _on_alarm)\n")), None),
    ("F3a-run-no-hold", "run: 정리 · 저장 구간에서 신호를 안 막음",
     "        held = _hold_stop_signals()  # 여기부터 두 결과 파일을 다 쓸 때까지 SIGINT · SIGTERM 무시\n",
     "        held = {}\n"),
    ("F3b-smoke-no-hold", "smoke: 모델 내림 중 신호를 안 막음",
     "        held = _hold_stop_signals()  # 모델 내림 중 신호가 return 값을 덮어 예외로 새지 않게 함\n",
     "        held = {}\n"),
    ("F3c-release-before-write", "run: 결과 쓰기 앞에서 막음을 풂",
     "    write_new(a.out_raw, raw_doc, 0o600)\n    write_new(a.out_anon, anon_doc, 0o644)\n    _release_stop_signals(held)\n",
     "    _release_stop_signals(held)\n    write_new(a.out_raw, raw_doc, 0o600)\n    write_new(a.out_anon, anon_doc, 0o644)\n"),
    ("F3d-hold-sigterm-only", "막는 신호에서 SIGINT 를 뺌",
     "STOP_SIGNALS = (signal.SIGINT, signal.SIGTERM)\n", "STOP_SIGNALS = (signal.SIGTERM,)\n"),
    ("F3e-hold-also-ignores-sigalrm", "정리 구간에서 SIGALRM 까지 무시(SIG_IGN)",
     "STOP_SIGNALS = (signal.SIGINT, signal.SIGTERM)\n", "STOP_SIGNALS = (signal.SIGINT, signal.SIGTERM, signal.SIGALRM)\n"),
    ("F3f-hold-also-masks-sigalrm", "정리 구간에서 SIGALRM 까지 막음(pthread_sigmask)",
     "    return {s: signal.signal(s, signal.SIG_IGN) for s in STOP_SIGNALS}\n",
     "    signal.pthread_sigmask(signal.SIG_BLOCK, {signal.SIGALRM})\n    return {s: signal.signal(s, signal.SIG_IGN) for s in STOP_SIGNALS}\n"),
    ("F3g-run-no-release", "run: 끝에 처리기를 안 되돌림",
     "    write_new(a.out_anon, anon_doc, 0o644)\n    _release_stop_signals(held)\n",
     "    write_new(a.out_anon, anon_doc, 0o644)\n"),
    ("F3h-smoke-no-release", "smoke: 끝에 처리기를 안 되돌림",
     "        _release_stop_signals(held)\n    return 0\n", "    return 0\n"),
]


def sha(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()


FILES = ("run_trial.py", "make_results.py")
before = {f: sha(SRC.parent / f) for f in FILES}
for f in FILES:
    print(f"원본 {f} sha256 전: {before[f]}")
ONLY = set(sys.argv[1:])  # 이름을 주면 그 변이만(무변이 대조군 M0 은 늘 돎)
for name, desc, old, new, *target in MUTANTS:
    if ONLY and name not in ONLY and old is not None:
        continue
    fname = target[0] if target else "run_trial.py"
    src = (SRC.parent / fname).read_text(encoding="utf-8")
    if WORK.exists():
        shutil.rmtree(WORK)
    (WORK / "analysis").mkdir(parents=True)
    shutil.copy2(CH / "design.md", WORK / "design.md")
    shutil.copytree(CH / "analysis/harness", WORK / "analysis/harness", ignore=shutil.ignore_patterns("__pycache__"))
    text = src
    # old 가 (old, new) 쌍의 튜플이면 여러 자리를 차례로 바꿈(new 칸은 None)
    for o, n in (old if isinstance(old, tuple) else ((old, new),) if old is not None else ()):
        assert text.count(o) == 1, f"{name}: 대상 줄 {text.count(o)}곳"
        text = text.replace(o, n)
    (WORK / "analysis/harness" / fname).write_text(text, encoding="utf-8")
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
for f in FILES:
    after = sha(SRC.parent / f)
    print(f"원본 {f} sha256 후: {after} — {'같음' if before[f] == after else '다름!'}")
