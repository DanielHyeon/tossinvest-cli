#!/usr/bin/env python3
"""a237 4.2 Manager 독립 변이 — 사본(git 밖)에서만 생산 파일을 바꿔 새 시험이 잡는지 잼.

원본 워크트리는 읽기만 함(git archive). 무변이 대조군이 앞뒤로 GREEN 이 아니면 멈춤.
"""
import hashlib, os, pathlib, shutil, subprocess, sys

# 원본 저장소는 이 파일 자리에서 유도함(아카이브로 옮겨도 깨지지 않게). 사본 뿌리는 git 밖 고정 경로.
SRC = pathlib.Path(subprocess.run(["git", "-C", str(pathlib.Path(__file__).resolve().parent), "rev-parse",
                                   "--show-toplevel"], capture_output=True, text=True, check=True).stdout.strip())
ROOT = pathlib.Path("/tmp/claude-1000/a237-mgr")
COPY = ROOT / f"copy-{os.getpid()}"
NEW = "TestListenObservesExactlyTheFramesOfALiveSSEStream"
OLD = "TestListenConsumesALiveSSEStream"
HINTS = "internal/filldetect/hints.go"
LISTEN = "internal/push/listen.go"

ENQ = "\tselect {\n\tcase h.queues[topic] <- struct{}{}:\n\tdefault:\n"
MUTANTS = [
    # (이름, 파일, 옛 문자열, 새 문자열, 반복 수)
    ("m1-events-counted-twice", HINTS, "h.stats.Events++", "h.stats.Events += 2", 20),
    ("m2-ignored-not-counted", HINTS, "h.stats.Ignored++", "h.stats.Ignored += 0", 20),
    ("m3-refresh-counted-twice", HINTS, "h.stats.Refreshes++", "h.stats.Refreshes += 2", 20),
    ("m4-observe-enqueues-twice", HINTS, ENQ,
     "\tselect {\n\tcase h.queues[topic] <- struct{}{}:\n\tdefault:\n\t}\n" + ENQ, 200),
    ("m5-handler-called-twice", LISTEN, "\t\thandler(ev)\n", "\t\thandler(ev)\n\t\thandler(ev)\n", 20),
    ("m6-ignored-frame-not-an-event", HINTS, "\th.stats.Events++\n\tif !ok {",
     "\tif ok {\n\t\th.stats.Events++\n\t}\n\tif !ok {", 20),
]


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def run_test(name, count):
    env = dict(os.environ, GOCACHE=str(ROOT / "gocache"), GOFLAGS="-trimpath -mod=readonly -buildvcs=false",
               GOPROXY="off")
    p = subprocess.run(["go", "test", f"-count={count}", "-run", f"^{name}$", "-v", "./internal/filldetect/"],
                       cwd=COPY, env=env, capture_output=True, text=True, timeout=900)
    out = p.stdout + p.stderr
    passed = out.count(f"--- PASS: {name}")
    failed = out.count(f"--- FAIL: {name}")
    msgs = sorted({l.strip().split(": ", 1)[-1] for l in out.splitlines()
                   if "_test.go:" in l and ("want" in l or "timed out" in l)})
    return p.returncode, passed, failed, msgs, out


def main():
    head = subprocess.run(["git", "-C", str(SRC), "rev-parse", "HEAD"], capture_output=True, text=True,
                          check=True).stdout.strip()
    # 사본은 HEAD 의 git archive 라 미커밋 변경은 재지 않음 — 재는 대상(internal/)이 HEAD 와 다르면 멈춤.
    if subprocess.run(["git", "-C", str(SRC), "diff", "--quiet", "HEAD", "--", "internal"]).returncode != 0:
        sys.exit("ABORT: internal/ differs from HEAD")
    src_before = {f: sha(SRC / f) for f in (HINTS, LISTEN)}
    COPY.mkdir(parents=True)
    # 사본은 git 밖이어야 함 — 조상 어디에도 .git 이 없음을 직접 확인(git 명령으로 쓰지 않음).
    for d in [COPY, *COPY.parents]:
        if (d / ".git").exists():
            sys.exit(f"ABORT: {d} has .git")
    tar = subprocess.Popen(["git", "-C", str(SRC), "archive", head, "go.mod", "go.sum", "internal"],
                           stdout=subprocess.PIPE)
    subprocess.run(["tar", "-x", "-C", str(COPY)], stdin=tar.stdout, check=True)
    if tar.wait() != 0:
        sys.exit("ABORT: git archive failed")
    print(f"SOURCE {head}  copy {COPY}")

    def control(tag):
        for name in (NEW, OLD):
            rc, ok, bad, msgs, out = run_test(name, 20)
            print(f"[control-{tag}] {name}: rc={rc} PASS {ok} FAIL {bad}")
            if rc != 0 or ok != 20 or bad:
                print(out[-3000:])
                sys.exit("ABORT: control is not GREEN")

    control("before")
    for name, rel, old, new, count in MUTANTS:
        path = COPY / rel
        text = path.read_text()
        if text.count(old) != 1:
            print(f"[{name}] NOT_APPLIED (anchor matches {text.count(old)})")
            continue
        path.write_text(text.replace(old, new))
        try:
            rc_new, ok_new, bad_new, msgs, out = run_test(NEW, count)
            rc_old, ok_old, bad_old, _, _ = run_test(OLD, 20)
        finally:
            path.write_text(text)
        built = (ok_new + bad_new) > 0
        verdict = "BUILD_FAIL" if not built else ("CAUGHT" if ok_new == 0 else ("SURVIVED" if bad_new == 0 else "FLAKY"))
        print(f"[{name}] {verdict}: new PASS {ok_new} FAIL {bad_new} /{count} rc={rc_new} | old PASS {ok_old} FAIL {bad_old} /20")
        for m in msgs:
            print(f"      {m}")
        if not built:
            print(out[-1500:])
    control("after")
    src_after = {f: sha(SRC / f) for f in (HINTS, LISTEN)}
    print("source sha unchanged:", src_before == src_after)
    shutil.rmtree(COPY)
    print("copy removed:", not COPY.exists())


if __name__ == "__main__":
    main()
