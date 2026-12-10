#!/usr/bin/env python3
# a233 W3c-A8 보강(D10 102) — 기수 간격 가드에 걸리는 시험 픽스처를 셈.
# 방식: 패키지 사본 tools/a233-w3ca8-gap-<pid>/ 의 가드 return 앞에 기록 호출을 끼우고 패키지 시험 전체를 돌림(메모리 상한 6G).
#   기록 = 가드를 부른 시험 함수(파일 · 이름)와 크기순 이웃 차 목록뿐 — 기수 값 · 라벨 · 접수번호는 안 남김.
# 새 시험(TestW3ca8GapGuard*)이 기록되면 계측기가 닿는다는 양성 대조, 그 밖의 시험 이름이 0 이면 「기존 픽스처 중 가드에 걸리는 것 0」.
# 원본 패키지 sha256 전후 대조 · 끝나면 사본 지움 · 실호출 0. 실행: python3 -I <this>
import collections, hashlib, json, os, re, shutil, subprocess, sys

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = subprocess.run(["git", "-C", HERE, "rev-parse", "--show-toplevel"], capture_output=True, text=True, check=True).stdout.strip()
PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
CP = os.path.join(ROOT, "tools", f"a233-w3ca8-gap-{os.getpid()}")
LOG = CP + ".log"
MEMCAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]
GUARD = "\t\tif ns[i]-ns[i-1] > 1 {\n\t\t\treturn nil, 0, false\n"


def digest():
    h = hashlib.sha256()
    for f in sorted(os.listdir(PKG)):
        p = os.path.join(PKG, f)
        if os.path.isfile(p):
            h.update(f.encode() + open(p, "rb").read())
    return h.hexdigest()


start = digest()
assert not os.path.exists(CP)
shutil.copytree(PKG, CP)
try:
    p = os.path.join(CP, "opendart_audit.go")
    s = open(p, encoding="utf-8").read()
    assert s.count(GUARD) == 1, "guard anchor"
    open(p, "w", encoding="utf-8").write(s.replace(GUARD, "\t\tif ns[i]-ns[i-1] > 1 {\n\t\t\tw3gapLog(ns)\n\t\t\treturn nil, 0, false\n"))
    open(os.path.join(CP, "zz_gaphook.go"), "w").write("package main\n\nvar w3gapHook func([]int)\n\nfunc w3gapLog(ns []int) {\n\tif w3gapHook != nil {\n\t\tw3gapHook(ns)\n\t}\n}\n")
    open(os.path.join(CP, "zz_gaplog_test.go"), "w").write('''package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"
)

func init() {
	w3gapHook = func(ns []int) {
		pc := make([]uintptr, 64)
		fr := runtime.CallersFrames(pc[:runtime.Callers(2, pc)])
		name := "?"
		for {
			f, more := fr.Next()
			if i := strings.LastIndex(f.Function, ".Test"); i >= 0 {
				name = f.File[strings.LastIndex(f.File, "/")+1:] + " " + f.Function[i+1:]
				break
			}
			if !more {
				break
			}
		}
		var gaps []int
		for i := 1; i < len(ns); i++ {
			gaps = append(gaps, ns[i]-ns[i-1])
		}
		fh, _ := os.OpenFile("LOGPATH", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		fmt.Fprintf(fh, "%s gaps=%v\\n", name, gaps)
		fh.Close()
	}
}
'''.replace('"LOGPATH"', json.dumps(LOG)))
    r = subprocess.run(MEMCAP + ["go", "test", "-count=1", "."], cwd=CP, capture_output=True, text=True, timeout=1200)
    print(f"# 패키지 시험(사본, 가드 + 기록 호출) rc={r.returncode} · {r.stdout.strip().splitlines()[-1] if r.stdout.strip() else r.stderr[-300:]}")
    lines = open(LOG).read().splitlines() if os.path.exists(LOG) else []
    c = collections.Counter(re.sub(r"\s+gaps=.*", "", l) for l in lines)
    gaps = collections.Counter(l for l in lines)
    print(f"# 가드 발동 {len(lines)} 번 · 시험 함수 {len(c)}")
    for k, v in sorted(gaps.items()):
        print(f"  {k} ×{v}")
    other = [k for k in c if not k.startswith("w3ca8_test.go TestW3ca8GapGuard")]
    print(f"# 양성 대조(TestW3ca8GapGuard* 기록됨): {'예' if len(other) < len(c) else '아니오'} · 그 밖의 시험(기존 픽스처) {len(other)}: {other}")
finally:
    shutil.rmtree(CP, ignore_errors=True)
    if os.path.exists(LOG):
        os.remove(LOG)
assert digest() == start, "source package changed"
print("# 원본 패키지 sha256 불변 · 사본 지움")
