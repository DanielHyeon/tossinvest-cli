#!/usr/bin/env python3
"""a238 4.2 Manager 독립 변이 — 사본(git 밖)에서만 생산 파일을 바꿔 새 시험이 잡는지 잼.

구현자 세 변형(copy_harness.py: 계수 앞 · 뒤 이중 호출, 늘 TopicHoldings)과 겹치지 않는 손짓만 둠.
원본 워크트리는 읽기만 함(git archive HEAD). 무변이 대조군이 앞뒤로 GREEN 이 아니면 멈춤.
go test 는 메모리 상한 cgroup 안에서만 돎(docs/WORKFLOW.md). 새 시험을 통과한 변이는 패키지 전체로 한 번 더 잼
(다른 시험이 대신 잡는지 — 「새 시험의 눈먼 자리」 와 「아무도 안 잡는 자리」 를 가름).
"""
import hashlib, os, pathlib, shutil, subprocess, sys

# 원본 저장소는 이 파일 자리에서 유도함(아카이브로 옮겨도 깨지지 않게). 사본 뿌리는 git 밖 고정 경로.
SRC = pathlib.Path(subprocess.run(["git", "-C", str(pathlib.Path(__file__).resolve().parent), "rev-parse",
                                   "--show-toplevel"], capture_output=True, text=True, check=True).stdout.strip())
ROOT = pathlib.Path("/tmp/claude-1000/a238-mgr")
COPY = ROOT / f"copy-{os.getpid()}"
NEW = "TestLiveSSEStreamCallsRefreshExactlyOncePerActionableTopic"
OLD = "TestListenObservesExactlyTheFramesOfALiveSSEStream"
HINTS = "internal/filldetect/hints.go"
CAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0",
       "-p", "OOMPolicy=continue"]

CALL = "\t\terr := h.Refresh(ctx, topic)\n"
UNLOCK = "\t\th.mu.Unlock()\n\n\t\tif err != nil && h.Logf != nil {\n"
ENQ = "\tselect {\n\tcase h.queues[topic] <- struct{}{}:\n\tdefault:\n"
MUTANTS = [
    # (이름, 옛 문자열, 새 문자열, 반복 수)
    # 호출 없이 계수만 올림 — Refreshes 는 3 이라 a237 시험은 못 봄
    ("g1-counted-but-never-called", CALL, "\t\tvar err error\n", 50),
    # 한 토픽을 두 번, 다른 토픽은 0 번 — 합은 3
    ("g2-one-topic-twice-another-skipped", CALL,
     "\t\tsent := topic\n\t\tif sent == TopicPurchasePrice {\n\t\t\tsent = TopicHoldings\n\t\t}\n"
     "\t\terr := h.Refresh(ctx, sent)\n", 50),
    # 한 토픽만 여분 호출 — 합 4
    ("g3-extra-call-for-one-topic-only", CALL,
     "\t\tif topic == TopicHoldings {\n\t\t\t_ = h.Refresh(ctx, topic)\n\t\t}\n" + CALL, 50),
    # 두 토픽을 서로 바꿔 넘김 — 합 3 · 토픽마다 1 (이 시험의 프레임으로는 구별 불가)
    ("g4-two-topics-swapped", CALL,
     "\t\tsent := topic\n\t\tswitch topic {\n\t\tcase TopicPendingOrders:\n\t\t\tsent = TopicHoldings\n"
     "\t\tcase TopicHoldings:\n\t\t\tsent = TopicPendingOrders\n\t\t}\n\t\terr := h.Refresh(ctx, sent)\n", 50),
    # 잔여 A2: ctx 가 살아 있을 때만 부르는 여분 호출(계수 뒤) — 시험의 cancel 과 경합
    ("g5-extra-call-only-while-ctx-alive", UNLOCK,
     "\t\th.mu.Unlock()\n\t\tif ctx.Err() == nil {\n\t\t\t_ = h.Refresh(ctx, topic)\n\t\t}\n\n"
     "\t\tif err != nil && h.Logf != nil {\n", 200),
    # 잔여 A2: WaitGroup 밖 고루틴의 여분 호출(계수 뒤) — Run 반환이 그것을 기다리지 않음
    ("g6-extra-call-in-untracked-goroutine", UNLOCK,
     "\t\th.mu.Unlock()\n\t\tgo func() { _ = h.Refresh(ctx, topic) }()\n\n"
     "\t\tif err != nil && h.Logf != nil {\n", 200),
    # Observe 가 큐에 두 번 넣음 — 둘째는 작업자가 첫째를 이미 꺼냈을 때만 들어감
    ("g7-observe-enqueues-twice", ENQ,
     "\tselect {\n\tcase h.queues[topic] <- struct{}{}:\n\tdefault:\n\t}\n" + ENQ, 200),
    # 여분 호출을 계수 앞 · 실패 계수에만 반영(Refreshes 는 그대로) — 오류를 내는 여분 호출
    ("g8-extra-call-result-discarded-before-call", CALL,
     "\t\tif e := h.Refresh(ctx, topic); e != nil {\n\t\t\treturn\n\t\t}\n" + CALL, 50),
    # 외부 리뷰 X2: 작업자가 호출 뒤 · 계수 앞에 자기 큐에 다시 넣음 — 시험의 cancel 이 남은 큐를 버릴 수 있음
    ("g9-worker-requeues-own-topic", CALL,
     CALL + "\t\tselect {\n\t\tcase h.queues[topic] <- struct{}{}:\n\t\tdefault:\n\t\t}\n", 200),
]


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def go_test(args):
    env = dict(os.environ, GOCACHE=str(ROOT / "gocache"), GOFLAGS="-trimpath -mod=readonly -buildvcs=false",
               GOPROXY="off")
    p = subprocess.run(CAP + ["go", "test"] + args + ["./internal/filldetect/"],
                       cwd=COPY, env=env, capture_output=True, text=True, timeout=1500)
    return p.returncode, p.stdout + p.stderr


def run_test(name, count):
    rc, out = go_test([f"-count={count}", "-run", f"^{name}$", "-v"])
    passed = out.count(f"--- PASS: {name} ")
    failed = out.count(f"--- FAIL: {name} ")
    msgs = {}
    for l in out.splitlines():
        if "_test.go:" in l:
            m = l.strip().split(": ", 1)[-1]
            msgs[m] = msgs.get(m, 0) + 1
    return rc, passed, failed, msgs, out


def main():
    head = subprocess.run(["git", "-C", str(SRC), "rev-parse", "HEAD"], capture_output=True, text=True,
                          check=True).stdout.strip()
    # 사본은 HEAD 의 git archive 라 미커밋 변경은 재지 않음 — 재는 대상(internal/)이 HEAD 와 다르면 멈춤.
    if subprocess.run(["git", "-C", str(SRC), "diff", "--quiet", "HEAD", "--", "internal"]).returncode != 0:
        sys.exit("ABORT: internal/ differs from HEAD")
    src_before = sha(SRC / HINTS)
    COPY.mkdir(parents=True)
    # 사본은 git 밖이어야 함 — 조상 어디에도 .git 이 없음을 직접 확인(git 명령으로 쓰지 않음).
    for d in [COPY, *COPY.parents]:
        if (d / ".git").exists():
            sys.exit(f"ABORT: {d} has .git")
    try:
        tar = subprocess.Popen(["git", "-C", str(SRC), "archive", head, "go.mod", "go.sum", "internal"],
                               stdout=subprocess.PIPE)
        subprocess.run(["tar", "-x", "-C", str(COPY)], stdin=tar.stdout, check=True)
        if tar.wait() != 0:
            sys.exit("ABORT: git archive failed")
        print(f"SOURCE {head}  copy {COPY}  hints.go sha256={src_before}")
        measure()
    finally:
        # 자기가 만든 사본 하나만 지움 — 정확한 경로, glob 없음
        shutil.rmtree(COPY, ignore_errors=True)
        print("copy removed:", not COPY.exists())
    print("source sha unchanged:", src_before == sha(SRC / HINTS))


def control(tag):
    for name in (NEW, OLD):
        rc, ok, bad, _, out = run_test(name, 50)
        print(f"[control-{tag}] {name}: rc={rc} PASS {ok} FAIL {bad} /50")
        if rc != 0 or ok != 50 or bad:
            print(out[-3000:])
            sys.exit("ABORT: control is not GREEN")


def measure():
    control("before")
    for name, old, new, count in MUTANTS:
        path = COPY / HINTS
        text = path.read_text()
        if text.count(old) != 1:
            print(f"[{name}] NOT_APPLIED (anchor matches {text.count(old)})")
            continue
        path.write_text(text.replace(old, new))
        try:
            rc_new, ok_new, bad_new, msgs, out = run_test(NEW, count)
            rc_old, ok_old, bad_old, _, _ = run_test(OLD, 50)
            pkg = None
            if ok_new:
                # 새 시험을 (일부라도) 통과한 변이: 패키지 전체가 대신 잡는지 한 판
                rc_pkg, out_pkg = go_test(["-count=1"])
                fails = sorted({l.split()[2] for l in out_pkg.splitlines() if l.startswith("--- FAIL: ")})
                pkg = (rc_pkg, fails)
        finally:
            path.write_text(text)
        complete = ok_new + bad_new == count
        if ok_new + bad_new == 0:
            verdict = "KILLED_OR_BUILD_FAIL"
        elif not complete:
            verdict = "INCOMPLETE"
        else:
            verdict = "CAUGHT" if ok_new == 0 else ("SURVIVED" if bad_new == 0 else "FLAKY")
        print(f"[{name}] {verdict}: new PASS {ok_new} FAIL {bad_new} /{count} rc={rc_new} | "
              f"a237 PASS {ok_old} FAIL {bad_old} /50 rc={rc_old}")
        for m, n in sorted(msgs.items()):
            print(f"      {n:4d}x {m}")
        if pkg:
            print(f"      package -count=1: rc={pkg[0]} failing tests={pkg[1]}")
        if verdict in ("KILLED_OR_BUILD_FAIL", "INCOMPLETE"):
            print(out[-1500:])
    control("after")


if __name__ == "__main__":
    main()
