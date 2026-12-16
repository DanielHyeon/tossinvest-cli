#!/usr/bin/env python3
# a233 r1h ② — 일봉 가드(고가 < 저가)를 넣기 전에 「그 가드가 거부할 정상 입력」 을 셈(브리프 r1h 커밋 ① 할 일 2). 틀은 r1d2_scan/scan.py(bar 모드)와 같음.
#   동적: 사본(<워크트리>/tools/a233-r1h-scan-<pid>)의 parseSeries 에 계측만 넣고(앵커 1회 일치 단언) 시험 전건(go test -count=1 .)을 돌림 —
#         네 가격 · 거래량을 다 읽은 일봉(값 결함 아님)마다 고가 < 저가 · 고가 = 저가 · (참고) 넓은 관계 위반을 적음. parseSeries 는 종목 일봉의
#         유일한 해석 자리(호출자 fillMarks · newDayCtx · report seriesAt)라 스위트와 A/B 하네스가 만드는 단계 입력(스위트 실행이 곧 A/B 의 단계 원천)의
#         일봉이 가드에 닿는 꼴을 전부 셈. 같은 봉이 여러 번 해석되므로 (시험, 시각, 네 값) 으로 중복 제거한 수도 적음.
#   정적: 패키지 testdata/ 아래 JSON 전부에서 high · low 키를 가진 객체를 걸어 고가 < 저가 · 고가 = 저가 수를 셈(해석 안 되는 값은 따로).
# 양성 대조(pos): 사본에 지어낸 시험 하나(고가 < 저가 봉 1 · 고가 = 저가 봉 1)를 더해 그 시험만 돌림 — 계측이 실제로 잡는지.
# 실행: python3 -I <this> <워크트리 루트> [pos]   (실호출 0 — 시험은 지어낸 입력 · 저장소 파일만)
import collections, json, os, shutil, subprocess, sys, tempfile
from fractions import Fraction

WT = os.path.abspath(sys.argv[1])
POS = len(sys.argv) > 2 and sys.argv[2] == "pos"
PKG = os.path.join(WT, "tools/a233-lane-paper-compare")
D = os.path.join(WT, "tools", f"a233-r1h-scan-{os.getpid()}")
MEM = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]

ANCHOR = "\t\tif d.vol, err = parseDecimal(\"daily volume\", b.Volume); err != nil {\n\t\t\treturn nil, err\n\t\t}\n\t\tout = append(out, d)\n"
HOOKED = "\t\tif d.vol, err = parseDecimal(\"daily volume\", b.Volume); err != nil {\n\t\t\treturn nil, err\n\t\t}\n\t\tscanDaily(m, d)\n\t\tout = append(out, d)\n"

HOOKF = '''package main

import (
	"encoding/json"
	"os"
	"runtime"
	"strings"
	"sync"
)

// 사본 전용 계측 — 값 결함 아닌 일봉마다 고가 < 저가 · 고가 = 저가 · 넓은 관계 위반을 적음.
func scanDaily(m Market, d dayBar) {
	inv := d.high.Cmp(d.low) < 0
	eq := d.high.Cmp(d.low) == 0
	wide := d.open.Cmp(d.low) < 0 || d.open.Cmp(d.high) > 0 || d.close.Cmp(d.low) < 0 || d.close.Cmp(d.high) > 0
	scanWrite(map[string]any{"T": scanTestName(), "M": string(m), "D": d.date, "Inv": inv, "Eq": eq, "Wide": wide,
		"V": []string{d.open.RatString(), d.high.RatString(), d.low.RatString(), d.close.RatString()}})
}

func scanTestName() string {
	name := "?"
	pcs := make([]uintptr, 64)
	fr := runtime.CallersFrames(pcs[:runtime.Callers(1, pcs)])
	for {
		f, more := fr.Next()
		fn := f.Function[strings.LastIndex(f.Function, "/")+1:]
		if parts := strings.SplitN(fn, ".", 3); len(parts) >= 2 && strings.HasPrefix(parts[1], "Test") {
			name = parts[1]
		}
		if !more {
			break
		}
	}
	return name
}

var scanMu sync.Mutex

func scanWrite(v any) {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	scanMu.Lock()
	defer scanMu.Unlock()
	f, err := os.OpenFile(os.Getenv("A233_SCAN_OUT"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if _, err := f.Write(append(b, '\\n')); err != nil {
		panic(err)
	}
}
'''

POSF = '''package main

import "testing"

func TestZZScanDailyPositive(t *testing.T) {
	_, _ = parseSeries(MarketKR, []DailyBar{
		{Timestamp: "2027-01-04T00:00:00+09:00", Open: "100", High: "99", Low: "101", Close: "100", Volume: "1"},
		{Timestamp: "2027-01-05T00:00:00+09:00", Open: "100", High: "100", Low: "100", Close: "100", Volume: "1"},
	})
}
'''


def static_scan():
    # testdata/ JSON 정적 셈 — high · low 키를 가진 객체(일봉 · 분봉 꼴 모두).
    inv, eq, bad, objs, files = 0, 0, 0, 0, 0
    where = []

    def walk(x, path):
        nonlocal inv, eq, bad, objs
        if isinstance(x, dict):
            if "high" in x and "low" in x:
                objs += 1
                try:
                    h, lo = Fraction(str(x["high"])), Fraction(str(x["low"]))
                    if h < lo:
                        inv += 1; where.append(path)
                    elif h == lo:
                        eq += 1
                except (ValueError, ZeroDivisionError):
                    bad += 1
            for v in x.values():
                walk(v, path)
        elif isinstance(x, list):
            for v in x:
                walk(v, path)

    for dp, dns, fns in os.walk(os.path.join(PKG, "testdata")):
        for n in sorted(fns):
            if n.endswith(".json"):
                files += 1
                p = os.path.join(dp, n)
                try:
                    walk(json.load(open(p, encoding="utf-8")), os.path.relpath(p, PKG))
                except json.JSONDecodeError:
                    bad += 1
    print(f"정적(testdata JSON {files} 파일): high·low 객체 {objs} · 고가 < 저가 {inv} {sorted(set(where))[:10]} · 고가 = 저가 {eq} · 해석 불가 {bad}")


def main():
    assert not os.path.exists(D)
    shutil.copytree(PKG, D)
    fd, out = tempfile.mkstemp(prefix="r1h-scan-", suffix=".jsonl")
    os.close(fd)
    try:
        p = os.path.join(D, "rules.go")
        s = open(p, encoding="utf-8").read()
        assert s.count(ANCHOR) == 1, "anchor rules.go parseSeries"
        open(p, "w", encoding="utf-8").write(s.replace(ANCHOR, HOOKED))
        open(os.path.join(D, "zz_scan.go"), "w", encoding="utf-8").write(HOOKF)
        run = []
        if POS:
            open(os.path.join(D, "zz_scan_pos_test.go"), "w", encoding="utf-8").write(POSF)
            run = ["-run", "^TestZZScan"]
        r = subprocess.run(MEM + ["rtk", "proxy", "go", "test", "-count=1"] + run + ["."], cwd=D, env=dict(os.environ, A233_SCAN_OUT=out),
                           capture_output=True, text=True, timeout=1800)
        tail = (r.stdout + r.stderr).strip().splitlines()
        print("go test rc", r.returncode, tail[-1:] if tail else [])
        if r.returncode != 0:
            print("\n".join(tail[-30:]))
            sys.exit("suite failed — results invalid")
        rows = [json.loads(l) for l in open(out, encoding="utf-8")]
        key = lambda x: (x["T"], x["M"], x["D"], tuple(x["V"]))
        uniq = {key(x): x for x in rows}
        inv = [x for x in uniq.values() if x["Inv"]]
        eq = [x for x in uniq.values() if x["Eq"]]
        wide = [x for x in uniq.values() if x["Wide"]]
        print(f"동적: parseSeries 가 읽은 일봉(값 결함 아님) 해석 {len(rows)}회 · 서로 다른 봉(시험·시장·날짜·네 값) {len(uniq)} · 시험 {len({x['T'] for x in rows})}개")
        print(f"고가 < 저가: 해석 {sum(1 for x in rows if x['Inv'])}회 · 서로 다른 봉 {len(inv)} · 시험 {sorted({x['T'] for x in inv})[:12]}")
        print(f"고가 = 저가: 해석 {sum(1 for x in rows if x['Eq'])}회 · 서로 다른 봉 {len(eq)} · 시험 {len({x['T'] for x in eq})}개 {sorted({x['T'] for x in eq})[:12]}")
        print(f"(참고 · 넣지 않는 검사) 넓은 관계 위반: 서로 다른 봉 {len(wide)} · 시험 {len({x['T'] for x in wide})}개 {sorted({x['T'] for x in wide})[:12]}")
        if not POS:
            static_scan()
        sys.exit(0 if POS or not inv else 1)
    finally:
        shutil.rmtree(D, ignore_errors=True)
        os.remove(out)


main()
