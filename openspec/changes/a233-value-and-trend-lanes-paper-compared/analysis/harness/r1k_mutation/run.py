#!/usr/bin/env python3
# a233 r1k 변이 판 감싸개 — 판별 전용 go 캐시(r1i9 관례)와 디스크 기록(사람 회신 2026-12-17 「디스크 — 문턱을 규칙으로」)이 없는 옛 하네스
# (r1f · r1f_mgr · r1g · r1m · r1m2b · r1p2 · r1p3 · r1k)를 고치지 않고 감싸 돌림. 하네스의 판정 · 대조군 · 앵커 · 원본 sha256 검사는 그대로임.
#   - 캐시: <워크트리 루트의 부모>/.a233-mut-gocache/<트리 SHA 12자>-<시작 시각>-<pid>/ (r1i9 와 같은 이름 꼴 — r1i 하네스의 찌꺼기 판정이 같은 규칙으로 읽음.
#     이 감싸개의 명령줄에는 하네스 경로(…/mutate.py)가 들어 있어 r1i 의 「살아 있는 판」 판정에 걸림). 환경변수 GOCACHE 로 물려주고 자식 go 가 그 값을
#     쓰는지 확인한 뒤 시작, 끝 · 예외 · SIGTERM · SIGHUP 에서 지움. r1i_mutation 은 자기 캐시를 따로 만들어 이 값을 덮음(이때 이 캐시는 빈 채로 지워짐).
#   - 디스크: 시작 · 결과 줄 10개마다 · 끝 · 최솟값을 DISK 줄로 찍음. 시작 여유가 20 GB 미만이면 시작하지 않음(변이 수와 무관 — 더 엄격한 쪽).
#     도는 중 2 GB 아래로 내려갔으면 그 판은 무효(rc 3).
# 실행: python3 -I <this> <워크트리 루트> <하네스 mutate.py 경로> [하네스 인자 ...]   — 하네스의 rc 를 그대로 돌려줌(무효면 3).
import os, re, shutil, signal, subprocess, sys, tempfile, time

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.abspath(sys.argv[2])
ARGS = sys.argv[3:]
GC_BASE = os.path.join(os.path.dirname(ROOT), ".a233-mut-gocache")
MIN_GB, FLOOR_GB = 20.0, 2.0
RESULT = re.compile(r"^\S+ (CAUGHT|CAUGHT-OTHER|CAUGHT-PANIC|SURVIVED|NOT_APPLIED|BUILD-FAIL|KILLED) \|")


def disk_free():
    out = {}
    for k, p in (("gocache", GC_BASE if os.path.isdir(GC_BASE) else os.path.dirname(GC_BASE)), ("tmp", tempfile.gettempdir()), ("root", ROOT)):
        st = os.statvfs(p)
        out[k] = round(st.f_bavail * st.f_frsize / 1e9, 1)
    return out


def fmt(f):
    return " ".join(f"{k}={v}" for k, v in f.items())


def main():
    d_start = disk_free()
    print(f"WRAP harness {os.path.relpath(HARN, ROOT)} args {' '.join(ARGS) or '-'}", flush=True)
    print(f"DISK start {fmt(d_start)}", flush=True)
    if min(d_start.values()) < MIN_GB:
        sys.exit(f"disk below {MIN_GB} GB ({fmt(d_start)}) — 시작하지 않음")
    d_min = dict(d_start)

    def mark():
        now = disk_free()
        for k, v in now.items():
            d_min[k] = min(d_min[k], v)
        return now

    def on_signal(signum, _frame):
        raise SystemExit(f"signal {signal.Signals(signum).name} — 판 중단(정리 뒤 끝냄)")

    signal.signal(signal.SIGTERM, on_signal)
    signal.signal(signal.SIGHUP, on_signal)
    sha = subprocess.run(["git", "-C", ROOT, "rev-parse", "--short=12", "HEAD"], capture_output=True, text=True, check=True).stdout.strip()
    gc = os.path.join(GC_BASE, f"{sha}-{time.strftime('%Y%m%dT%H%M%S')}-{os.getpid()}")
    rc = 1
    try:
        os.makedirs(gc)
        os.environ["GOCACHE"] = gc
        child = subprocess.run(["rtk", "proxy", "go", "env", "GOCACHE"], capture_output=True, text=True).stdout.strip()
        print(f"GOCACHE {gc} (자식 go env GOCACHE={child})", flush=True)
        if child != gc:
            sys.exit("자식 go 가 전용 캐시를 안 씀 — stop")
        p = subprocess.Popen([sys.executable, "-I", HARN, ROOT] + ARGS, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
        n = 0
        for line in p.stdout:
            print(line, end="", flush=True)
            if RESULT.match(line):
                n += 1
                now = mark()
                if n % 10 == 0:
                    print(f"DISK after-{n} {fmt(now)}", flush=True)
        rc = p.wait()
        now = mark()
        print(f"DISK end {fmt(now)}", flush=True)
        print(f"DISK min {fmt(d_min)}", flush=True)
        print(f"WRAP results {n} · harness rc {rc}", flush=True)
        if min(d_min.values()) < FLOOR_GB:
            print(f"disk fell below {FLOOR_GB} GB during the run — results invalid", flush=True)
            rc = 3
    finally:
        for s in (signal.SIGTERM, signal.SIGHUP, signal.SIGINT):
            signal.signal(s, signal.SIG_IGN)
        shutil.rmtree(gc, ignore_errors=True)
        print(f"GOCACHE removed {not os.path.exists(gc)}", flush=True)
    sys.exit(rc)


main()
