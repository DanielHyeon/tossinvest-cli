#!/usr/bin/env python3
# a233 r1i 1부 사전 실측 — 새 국면 규칙 · 달력 사슬이 거부할 정상 입력을 셈(브리프 1부 「거부할 정상 입력을 먼저 셈」).
# 패키지를 사본(tools/a233-r1i-rscan-<pid>/)에 떠서 계측 두 개를 넣고 시험 전건을 돌림(시험 픽스처 · 골든 입력 · A/B 단계 입력은
# 모두 시험이 돌 때 RegimeAt 을 지나므로 — A/B 하네스는 스위트가 쓴 단계를 뜸 — RegimeAt 호출 전수가 그 모집단임).
#   ① RegimeAt 감쌈: 원래 판정 + 「새 규칙이면」 — 원래 판정이 ma200_unavailable · regime_bar_stale 이 아닐 때만
#      (새 판정은 그 둘 뒤) 읽는 200봉 안 고가 · 저가 결함(빈 값 / 양수 10진 아님 / 고가 < 저가)과
#      가운데 구멍(가장 오래된 봉 초과 ~ 마지막 봉 미만의 거래일 목록 날짜 중 봉 없는 날)을 셈.
#   ② newOfficialSupplier 감쌈(성공한 것만): D 달력의 직전 영업일 P1 · 그 시장 마지막으로 쓴 날 L 을 적고
#      사슬 규칙의 첫 걸음이 통과하는지(P1 이 날짜이고 D 앞) · 사슬이 더 필요한지(L 이 있고 L ≠ D 이고 L ≠ P1),
#      P1 이 지수 봉 날짜에 없을 때 목록에 P1 을 더하면 D 의 낡음 판정이 바뀌는지(낡음 1 → 2 이상).
# 실행: python3 -I <this> <워크트리 루트> <출력 파일>   (실호출 0, 상한 6G)
import os, re, shutil, subprocess, sys

ROOT = os.path.abspath(sys.argv[1])
OUT = os.path.abspath(sys.argv[2])
PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
CP = os.path.join(ROOT, "tools", f"a233-r1i-rscan-{os.getpid()}")
LOG = CP + ".log"
MEMCAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]

GEN = r'''package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"slices"
	"sort"
	"strings"
)

func rscanTest() string {
	pc := make([]uintptr, 64)
	n := runtime.Callers(2, pc)
	fr := runtime.CallersFrames(pc[:n])
	for {
		f, more := fr.Next()
		if i := strings.LastIndex(f.Function, ".Test"); i >= 0 {
			return f.Function[i+1:]
		}
		if !more {
			return "?"
		}
	}
}

func rscanWrite(s string) {
	f, e := os.OpenFile(os.Getenv("A233_RSCAN_LOG"), os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if e != nil {
		return
	}
	defer f.Close()
	fmt.Fprintln(f, s)
}

func RegimeAt(m Market, bars []DailyBar, asOf string, tradingDays []string) (RegimeResult, error) {
	r, err := rscanRegimeAtOrig(m, bars, asOf, tradingDays)
	t := rscanTest()
	if err != nil {
		rscanWrite(fmt.Sprintf("R\t%s\t%s\t%s\terr\t-\t-", t, m, asOf))
		return r, err
	}
	verdict, detail := "same", "-"
	if r.Code != ReasonMA200Unavailable && r.Code != ReasonRegimeBarStale {
		mi := markets[m]
		type b struct {
			date     string
			high, lo string
		}
		var bs []b
		for _, x := range bars {
			d, e := dailyDate(mi, x.Timestamp)
			if e != nil {
				continue
			}
			if d <= asOf {
				bs = append(bs, b{d, x.High, x.Low})
			}
		}
		sort.Slice(bs, func(i, j int) bool { return bs[i].date < bs[j].date })
		win := bs[len(bs)-ma200Days:]
		empty, bad := 0, 0
		for _, x := range win {
			if x.high == "" || x.lo == "" {
				empty++
				continue
			}
			h, e1 := parsePrice("h", x.high)
			l, e2 := parsePrice("l", x.lo)
			if e1 != nil || e2 != nil || h.Cmp(l) < 0 {
				bad++
			}
		}
		have := map[string]bool{}
		for _, x := range win {
			have[x.date] = true
		}
		var holes []string
		for _, d := range tradingDays {
			if d > win[0].date && d < win[len(win)-1].date && !have[d] {
				holes = append(holes, d)
			}
		}
		switch {
		case empty+bad > 0 && len(holes) > 0:
			verdict = "both"
		case empty+bad > 0:
			verdict = "malformed"
		case len(holes) > 0:
			verdict = "missing"
		}
		detail = fmt.Sprintf("hl_empty=%d hl_bad=%d holes=%d%s", empty, bad, len(holes), func() string {
			if len(holes) == 0 {
				return ""
			}
			return " first_hole=" + holes[0]
		}())
	}
	rscanWrite(fmt.Sprintf("R\t%s\t%s\t%s\t%s\t%s\t%s", t, m, asOf, r.Code, verdict, detail))
	return r, err
}

func newOfficialSupplier(ctx context.Context, a *officialAdapter, rec *sourceRecorder, m Market, root, day string) (*officialSupplier, error) {
	s, err := rscanNOSOrig(ctx, a, rec, m, root, day)
	if err != nil {
		return s, err
	}
	t := rscanTest()
	p1 := s.sessions[day].PreviousBusinessDay
	last := ""
	if refs, e := marketStages(root, m); e == nil && len(refs) > 0 {
		last = refs[len(refs)-1].day
	}
	step := "ok"
	switch {
	case !officialValidDate(p1):
		step = "P1_invalid_or_empty"
	case p1 >= day:
		step = "P1_not_before_D"
	}
	chain := "none"
	switch {
	case last == "" || last == day:
		chain = "P1_only"
	case last == p1:
		chain = "reaches_L_at_P1"
	case last > p1:
		chain = "skips_L"
	default:
		chain = "needs_more_steps"
	}
	stale := "-"
	if step == "ok" && !slices.Contains(s.days, p1) {
		days := append(slices.Clone(s.days), p1)
		sort.Strings(days)
		r0, e0 := rscanRegimeAtOrig(m, s.index, day, s.days)
		r1, e1 := rscanRegimeAtOrig(m, s.index, day, days)
		if e0 == nil && e1 == nil {
			stale = fmt.Sprintf("P1_added code %q -> %q", r0.Code, r1.Code)
		}
	}
	rscanWrite(fmt.Sprintf("S\t%s\t%s\t%s\tP1=%q\tL=%q\t%s\t%s\t%s", t, m, day, p1, last, step, chain, stale))
	return s, err
}
'''

SUBS = [
    ("regime.go", "func RegimeAt(m Market, bars []DailyBar", "func rscanRegimeAtOrig(m Market, bars []DailyBar"),
    ("supply_official.go", "func newOfficialSupplier(ctx context.Context", "func rscanNOSOrig(ctx context.Context"),
]


def main():
    if any(d.startswith("a233-r1i-rscan-") for d in os.listdir(os.path.join(ROOT, "tools"))):
        sys.exit("stale scan copy under tools/ — remove it first")
    try:
        shutil.copytree(PKG, CP)
        for f, old, new in SUBS:
            p = os.path.join(CP, f)
            s = open(p, encoding="utf-8").read()
            assert s.count(old) == 1, (f, old[:50], s.count(old))
            open(p, "w", encoding="utf-8").write(s.replace(old, new))
        open(os.path.join(CP, "zz_rscan_gen.go"), "w", encoding="utf-8").write(GEN)
        env = dict(os.environ, A233_RSCAN_LOG=LOG)
        r = subprocess.run(MEMCAP + ["rtk", "proxy", "go", "test", "-count=1", "-v", "."], cwd=CP, env=env,
                           capture_output=True, text=True, timeout=1200)
        out = r.stdout + r.stderr
        failed = sorted(set(re.findall(r"^\s*--- FAIL: (\S+)", out, re.M)))
        lines = open(LOG, encoding="utf-8").read().splitlines() if os.path.exists(LOG) else []
        R = [l.split("\t") for l in lines if l.startswith("R\t")]
        S = [l.split("\t") for l in lines if l.startswith("S\t")]
        with open(OUT, "w", encoding="utf-8") as o:
            o.write("# a233 r1i 1부 사전 실측 — 새 국면 규칙 · 달력 사슬이 거부할 정상 입력(go test 사본 계측, 상한 6G)\n")
            o.write(f"# 사본 go test rc {r.returncode} · 사본에서 실패한 시험(계측 때문이면 정상): {' '.join(failed) or '-'}\n")
            o.write(f"# RegimeAt 호출 {len(R)} · 오류 {sum(x[4]=='err' for x in R)}\n")
            for v in ("same", "missing", "malformed", "both"):
                o.write(f"#   새 규칙 {v}: {sum(1 for x in R if x[5]==v)}\n")
            o.write("#   원래 코드별: " + " · ".join(f"{c or '(판정)'} {sum(1 for x in R if x[4]==c)}" for c in sorted({x[4] for x in R})) + "\n")
            mal = [x for x in R if x[5] in ("malformed", "both")]
            o.write(f"#   malformed 중 고저 빈 값만(hl_bad=0): {sum(1 for x in mal if ' hl_bad=0 ' in x[6]+' ')} · 고저 값 결함 있음: {sum(1 for x in mal if ' hl_bad=0 ' not in x[6]+' ')}\n")
            o.write(f"# newOfficialSupplier 성공 {len(S)}\n")
            for k, idx in (("첫 걸음", 6), ("사슬", 7)):
                cnt = {}
                for x in S:
                    cnt[x[idx]] = cnt.get(x[idx], 0) + 1
                o.write(f"#   {k}: " + " · ".join(f"{a} {b}" for a, b in sorted(cnt.items())) + "\n")
            st = [x for x in S if x[8] != "-"]
            o.write(f"#   P1 이 지수 봉 날짜에 없어 목록에 더해지는 실행 {len(st)} · 그중 D 국면 코드가 바뀌는 것 {sum(1 for x in st if x[8].split(' -> ')[0].split()[-1] != x[8].split(' -> ')[1])}\n\n")
            o.write("## 새 규칙이 판정을 바꾸는 RegimeAt 호출(시험 · 시장 · 날 · 원래 코드 · 새 판정 · 근거)\n")
            seen = {}
            for x in R:
                if x[5] in ("missing", "malformed", "both"):
                    seen.setdefault((x[1], x[5], x[6].split(" first_hole")[0]), []).append(x)
            for (t, v, d), xs in sorted(seen.items()):
                o.write(f"{t}\t{v}\t{d}\t호출 {len(xs)}\t예: {xs[0][2]} {xs[0][3]} 원래 {xs[0][4] or '(판정)'}\n")
            o.write("\n## newOfficialSupplier 성공 호출(시험별 묶음)\n")
            grp = {}
            for x in S:
                grp.setdefault((x[1], x[6], x[7]), []).append(x)
            for (t, a, b), xs in sorted(grp.items()):
                o.write(f"{t}\t{a}\t{b}\t호출 {len(xs)}\t예: {xs[0][2]} D={xs[0][3]} {xs[0][4]} {xs[0][5]} {xs[0][8]}\n")
        print(open(OUT, encoding="utf-8").read().split("\n## ")[0])
    finally:
        shutil.rmtree(CP, ignore_errors=True)
        if os.path.exists(LOG):
            os.remove(LOG)


main()
