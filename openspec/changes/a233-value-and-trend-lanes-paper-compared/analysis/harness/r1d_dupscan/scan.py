#!/usr/bin/env python3
# a233 로트 D ② ⓑ — 「신규 매수 중복 거절」 가드를 넣기 전에 그 가드가 거부할 정상 입력이 없음을 잼(브리프 ② ⓑ).
# 사본(<워크트리>/tools/a233-r1d-dupscan-<pid>)의 CheckRecords 첫 줄에 계측 하나를 넣고 시험 전건(go test -count=1 .)을 돌려,
# CheckRecords 를 지나는 원장 전부에서 주문을 셈:
#   new_buy_dup  — 같은 계좌 · 시장 · 종목 · 매수 · 신규(New) 주문이 둘 이상(가드가 거절할 모양 — 0 이어야 넣음)
#   side_dup     — 같은 계좌 · 시장 · 종목 · 방향이 둘 이상(신규 여부 무관 — 「신규 아닌 주문의 중복」 열거용, 가드 없음)
#   buy_and_sell — 같은 계좌 · 시장 · 종목에 매수와 매도가 함께(중복 아님 — 참고)
# 모양마다 처음 몇 개를 (시험 이름 · 계좌 · 시장 · 종목 · 줄 수)로 찍음. 앵커 1회 일치 단언 · 메모리 상한 6G · 사본은 끝에 지움.
# 실행: python3 -I <this> <워크트리 루트> [<-run 정규식>]   — 정규식을 주면 양성 대조(그 시험만 · rc 무관): 계측이 중복 원장을 실제로 보는지 잼.
import collections, json, os, shutil, subprocess, sys, tempfile

WT = os.path.abspath(sys.argv[1])
RUN = sys.argv[2] if len(sys.argv) > 2 else None
PKG = os.path.join(WT, "tools/a233-lane-paper-compare")
D = os.path.join(WT, "tools", f"a233-r1d-dupscan-{os.getpid()}")
MEM = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]
ANCHOR = "func CheckRecords(l Ledger, log DayLog) error {\n"
HOOKF = '''package main

import (
	"encoding/json"
	"os"
	"runtime"
	"strings"
	"sync"
)

// 사본 전용 계측 — CheckRecords 에 들어온 원장의 주문을 한 줄 JSON 으로 적음.
var dupMu sync.Mutex

func dupTestName() string {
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

func dupScan(l Ledger) {
	type row struct {
		T, A, M, S, Side string
		New            bool
	}
	var rows []row
	name := dupTestName()
	for _, a := range l.Accounts {
		for _, o := range a.Orders {
			rows = append(rows, row{name, a.ID, string(o.Market), o.Symbol, o.Side, o.New})
		}
	}
	b, err := json.Marshal(rows)
	if err != nil {
		panic(err)
	}
	dupMu.Lock()
	defer dupMu.Unlock()
	f, err := os.OpenFile(os.Getenv("A233_DUP_OUT"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if _, err := f.Write(append(b, '\\n')); err != nil {
		panic(err)
	}
}
'''


def main():
    assert not os.path.exists(D)
    shutil.copytree(PKG, D)
    out = tempfile.mktemp(prefix="r1d-dup-", suffix=".jsonl")
    try:
        p = os.path.join(D, "account.go")
        s = open(p, encoding="utf-8").read()
        assert s.count(ANCHOR) == 1, "anchor"
        open(p, "w", encoding="utf-8").write(s.replace(ANCHOR, ANCHOR + "\tdupScan(l)\n"))
        open(os.path.join(D, "zz_dupscan.go"), "w", encoding="utf-8").write(HOOKF)
        r = subprocess.run(MEM + ["rtk", "proxy", "go", "test", "-count=1"] + (["-run", RUN] if RUN else []) + ["."], cwd=D, env=dict(os.environ, A233_DUP_OUT=out), capture_output=True, text=True, timeout=1800)
        print("go test rc", r.returncode, (r.stdout + r.stderr)[-300:].strip().splitlines()[-1:])
        if r.returncode != 0 and not RUN:
            sys.exit("suite failed — results invalid")
        calls = orders = 0
        shapes = collections.Counter()
        ex = collections.defaultdict(list)
        for line in open(out, encoding="utf-8"):
            rows = json.loads(line) or []
            calls += 1
            orders += len(rows)
            nb, sd, bs = collections.Counter(), collections.Counter(), collections.defaultdict(set)
            for x in rows:
                k = (x["A"], x["M"], x["S"])
                if x["Side"] == "buy" and x["New"]:
                    nb[k] += 1
                sd[k + (x["Side"],)] += 1
                bs[k].add(x["Side"])
            t = rows[0]["T"] if rows else "?"
            for k, n in nb.items():
                if n > 1:
                    shapes["new_buy_dup"] += 1; ex["new_buy_dup"].append((t,) + k + (n,))
            for k, n in sd.items():
                if n > 1:
                    shapes["side_dup"] += 1; ex["side_dup"].append((t,) + k + (n,))
            for k, v in bs.items():
                if len(v) > 1:
                    shapes["buy_and_sell"] += 1; ex["buy_and_sell"].append((t,) + k)
        print(f"CheckRecords 호출 {calls} · 주문 줄 {orders}")
        for s in ("new_buy_dup", "side_dup", "buy_and_sell"):
            names = sorted({e[0] for e in ex[s]})
            print(f"{s}: {shapes[s]}건 · 시험 {len(names)}개 {names[:12]} · 보기 {ex[s][:5]}")
        sys.exit(0 if RUN else (1 if shapes["new_buy_dup"] else 0))
    finally:
        shutil.rmtree(D, ignore_errors=True)
        if os.path.exists(out):
            os.remove(out)


main()
