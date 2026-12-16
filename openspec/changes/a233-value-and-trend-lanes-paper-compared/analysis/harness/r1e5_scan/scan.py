#!/usr/bin/env python3
# a233 r1e5 — 확인 단위 규칙(가 + 접수일 조건) · 보류 종목 수리의 픽스처 전수(브리프 r1e5 순서 5). r1e3_scan 관례.
# 사본(<워크트리>/tools/a233-r1e5-scan-<pid>)에만 계측을 넣고 시험 전건을 돌림 — 원본 불변(sha256 앞뒤 대조 · HEAD 시작 = 끝).
# 계측 자리: 편집 뒤 laneBLoad 의 「listed && (noData || 0건)」 검사 바로 앞(앵커 1회 일치 단언). 같은 입력으로 두 판정을 셈:
#   옛 = 시작 커밋 1692ab3bf 의 규칙(보류 행 무시 · cvbd_unmatched 먼저 · 단계 날짜 이하 원 공시의 서로 다른 접수번호 수 > 상세의 서로 다른 접수번호 수 → 미확인)
#   새 = 지금 코드(보류 행 검사 · cvbd_unmatched · cvbdUnits) — 생산 함수 cvbdUnits 를 그대로 부름.
# 같이 셈: 같은 날 「정정본 접수번호 < 원 공시 접수번호」 쌍 수 · 보류 행(단계 날짜 이하) 수 · 덮임 수 분포.
# 양성 대조 = r1e5_cb_test.go 의 RED 장면(옛 확인 완료 → 새 판정 불가가 잡혀야 함), 음성 대조 = 같은 파일의 정상 장면(둘 다 확인 완료).
# 실측 표본(dart-08 목록 1쪽 · dart-16 상세)은 건수만 셈 — 회사 · 종목 · 접수번호는 찍지 않음.
# 실행: python3 -I <this> <워크트리 루트> — 메모리 상한 6G · 사본은 끝에 지움 · 실호출 0.
import collections, hashlib, json, os, shutil, subprocess, sys, tempfile

WT = os.path.abspath(sys.argv[1])
PKG = os.path.join(WT, "tools/a233-lane-paper-compare")
D = os.path.join(WT, "tools", f"a233-r1e5-scan-{os.getpid()}")
MEM = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]
ANC = "\tif listed && (noData || len(sl.cb) == 0) {\n"
HOOKS = [("assemble_laneb.go", ANC, "\tscanCB5(cb, sym, day, got, noData, listed, len(sl.cb))\n" + ANC)]

HOOKF = '''package main

import (
	"encoding/json"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

var scanMu sync.Mutex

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

// scanShape 는 단계 날짜 이하 발행결정 행(접수번호 중복 걷음)의 같은 날 「머리 행 번호 < 원 공시 번호」 쌍 수 · 머리 행 수 · 행 수임.
func scanShape(cb DartCBList, sym, day string) (rev, heads, rows int) {
	orig := map[string]bool{}
	for _, id := range cb.Originals[sym] {
		orig[id] = true
	}
	seen := map[string]bool{}
	var hs, os_ []FinFiling
	for _, f := range cb.Filings[sym] {
		if !krFiledOnOrBefore(f.FilingID, day) || seen[f.FilingID] {
			continue
		}
		seen[f.FilingID] = true
		rows++
		if orig[f.FilingID] {
			os_ = append(os_, f)
		} else {
			hs = append(hs, f)
		}
	}
	for _, h := range hs {
		hn, _ := strconv.ParseUint(h.FilingID, 10, 64)
		for _, o := range os_ {
			on, _ := strconv.ParseUint(o.FilingID, 10, 64)
			if h.Date == o.Date && hn < on {
				rev++
			}
		}
	}
	return rev, len(hs), rows
}

func scanCB5(cb DartCBList, sym, day string, got map[string]bool, noData, listed bool, kept int) {
	held := 0
	heldOK := true
	for _, id := range cb.Held[sym] {
		if krFiledOnOrBefore(id, day) {
			held++
			if !got[id] {
				heldOK = false
			}
		}
	}
	origIDs := map[string]bool{}
	for _, id := range cb.Originals[sym] {
		if krFiledOnOrBefore(id, day) {
			origIDs[id] = true
		}
	}
	old, next, covered := "ok", "ok", 0
	var miss []string
	if !heldOK {
		miss = append(miss, "cvbd_held_unconfirmed")
	}
	switch {
	case listed && (noData || kept == 0):
		old = "cvbd_unmatched"
		miss = append(miss, "cvbd_unmatched")
	default:
		if len(got) < len(origIDs) {
			old = "cvbd_detail_incomplete"
		}
		c, ok := cvbdUnits(cb.Filings[sym], cb.Originals[sym], got, day)
		if !ok {
			miss = append(miss, "cvbd_detail_incomplete")
		} else {
			covered = c
		}
	}
	if len(miss) > 0 {
		next = strings.Join(miss, "+")
	}
	rev, heads, rows := scanShape(cb, sym, day)
	m := map[string]any{"t": scanTestName(), "rows": rows, "heads": heads, "orig": len(origIDs), "det": len(got), "held": held, "rev": rev,
		"listed": listed, "nodata": noData, "old": old, "new": next, "covered": covered}
	b, _ := json.Marshal(m)
	scanMu.Lock()
	defer scanMu.Unlock()
	f, err := os.OpenFile(os.Getenv("A233_SCAN_OUT"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	f.Write(append(b, '\\n'))
}
'''

# 실측 표본(건수만): dart-08 목록 1쪽을 생산 분류(addConvertibleBonds)로 나누고, 같은 날 역순 쌍 · 머리 행 · 보류 행을 셈.
# dart-16 상세의 법인이 dart-08 에 발행결정 행으로 있으면 그 종목에 확인 단위 규칙을 돌림(단계 날짜 = 상세 창 끝 2026-12-07).
SAMPLEF = '''package main

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestZZR1e5ScanSample(t *testing.T) {
	p, err := parseDartListPage(discFixture(t, "dart-08-list-b-page1.json"), 1)
	if err != nil {
		t.Fatal(err)
	}
	m := newDartCBList()
	addConvertibleBonds(m, p.Rows)
	var det []DartCBDecision
	var corp string
	{
		var raw struct{ List []struct{ CorpCode string `json:"corp_code"` } `json:"list"` }
		b := discFixture(t, "dart-16-cvbd-lnf-20251207-20261207.json")
		if err := json.Unmarshal(b, &raw); err != nil || len(raw.List) == 0 {
			t.Fatal("dart-16 shape")
		}
		corp = raw.List[0].CorpCode
		if det, err = parseDartCBDecisions(b, corp); err != nil {
			t.Fatal(err)
		}
	}
	stockOf := map[string]string{}
	for _, r := range p.Rows {
		stockOf[r.CorpCode] = r.StockCode
	}
	const day = "2026-12-07"
	out := map[string]any{"rows": len(p.Rows), "decision_stocks": len(m.Filings), "held_stocks": len(m.Held)}
	revStocks, revPairs, headStocks, held := 0, 0, 0, 0
	for sym := range m.Filings {
		rev, heads, _ := scanShape(m, sym, day)
		if rev > 0 {
			revStocks++
			revPairs += rev
		}
		if heads > 0 {
			headStocks++
		}
	}
	for _, ids := range m.Held {
		held += len(ids)
	}
	out["same_day_reverse_stocks"], out["same_day_reverse_pairs"], out["head_stocks"], out["held_rows"] = revStocks, revPairs, headStocks, held
	got := map[string]bool{}
	for _, x := range det {
		got[x.FilingID] = true
	}
	out["detail_rows"], out["detail_ids"] = len(det), len(got)
	if sym, ok := stockOf[corp]; ok && len(m.Filings[sym]) > 0 {
		c, ok := cvbdUnits(m.Filings[sym], m.Originals[sym], got, day)
		out["dart16_in_dart08"] = fmt.Sprintf("rows %d · covered %d · ok %v", len(m.Filings[sym]), c, ok)
	} else {
		out["dart16_in_dart08"] = "not listed in dart-08 page 1"
	}
	b, _ := json.Marshal(out)
	if err := os.WriteFile(os.Getenv("A233_SCAN_OUT")+".sample", b, 0o600); err != nil {
		t.Fatal(err)
	}
}
'''


def digest():
    h = hashlib.sha256()
    for dp, dns, fns in sorted(os.walk(PKG)):
        dns.sort()
        for n in sorted(fns):
            fp = os.path.join(dp, n)
            h.update(os.path.relpath(fp, PKG).encode()); h.update(open(fp, "rb").read())
    return h.hexdigest()


def main():
    head0 = subprocess.run(["git", "-C", WT, "rev-parse", "HEAD"], capture_output=True, text=True, check=True).stdout.strip()
    start = digest()
    out = tempfile.mkstemp(prefix="r1e5scan-", suffix=".jsonl", dir=os.environ.get("TMPDIR"))[1]
    try:
        shutil.copytree(PKG, D)
        for f, anc, rep in HOOKS:
            p = os.path.join(D, f)
            s = open(p, encoding="utf-8").read()
            assert s.count(anc) == 1, (f, "anchor", anc[:60])
            open(p, "w", encoding="utf-8").write(s.replace(anc, rep))
        open(os.path.join(D, "zz_r1e5scan_hook.go"), "w", encoding="utf-8").write(HOOKF)
        open(os.path.join(D, "zz_r1e5scan_sample_test.go"), "w", encoding="utf-8").write(SAMPLEF)
        r = subprocess.run(MEM + ["rtk", "proxy", "go", "test", "-count=1", "."], cwd=D, env=dict(os.environ, A233_SCAN_OUT=out),
                           capture_output=True, text=True, timeout=1800)
        print("HEAD", head0, "· 사본 go test rc", r.returncode)
        if r.returncode != 0:
            print((r.stdout + r.stderr)[-800:])
            sys.exit("suite not GREEN in the instrumented copy — results invalid")
        rows = [json.loads(l) for l in open(out, encoding="utf-8")]
        sample = json.load(open(out + ".sample", encoding="utf-8"))
    finally:
        shutil.rmtree(D, ignore_errors=True)
        for p in (out, out + ".sample"):
            if os.path.exists(p):
                os.remove(p)
    ctl = lambda x: x["t"].startswith("TestR1e5")
    for part in ("대조(r1e5 시험 — 양성 · 음성)", "시험 전건(대조 밖)"):
        sel = [x for x in rows if ctl(x) == part.startswith("대조")]
        print(f"\n=== {part} === 상세를 받은 자리 {len(sel)}")
        shape = lambda x: (f"행 {x['rows']}(머리 {x['heads']} · 원 공시 {x['orig']}) · 상세 접수번호 {x['det']} · 보류 행 {x['held']} · 같은 날 역순 {x['rev']}"
                           f" · listed {x['listed']} · noData {x['nodata']} · 옛 {x['old']} → 새 {x['new']} · 덮임 {x['covered']}")
        c = collections.Counter(shape(x) for x in sel)
        names = collections.defaultdict(set)
        for x in sel:
            names[shape(x)].add(x["t"])
        for s, n in sorted(c.items()):
            print(f"    {s}: {n} · 시험 {sorted(names[s])}")
        flip_in = [x for x in sel if x["old"] == "ok" and x["new"] != "ok"]
        flip_out = [x for x in sel if x["old"] != "ok" and x["new"] == "ok"]
        changed = [x for x in sel if x["old"] != "ok" and x["new"] != "ok" and x["old"] != x["new"]]
        print(f"  새로 판정 불가 {len(flip_in)} · 시험 {sorted({x['t'] for x in flip_in})}")
        for x in flip_in:
            print(f"    · {x['t']}: {shape(x)}")
        print(f"  판정 불가 → 확인 완료 {len(flip_out)} · 시험 {sorted({x['t'] for x in flip_out})}")
        print(f"  판정 불가 사유만 바뀜(둘 다 판정 불가) {len(changed)} · 시험 {sorted({x['t'] for x in changed})}")
        print(f"  같은 날 역순 쌍이 있는 자리 {sum(x['rev'] > 0 for x in sel)}(쌍 합 {sum(x['rev'] for x in sel)}) · 보류 행이 있는 자리 {sum(x['held'] > 0 for x in sel)}"
              f" · 덮임 수 분포 {dict(sorted(collections.Counter(x['covered'] for x in sel).items()))}")
    print("\n=== 실측 표본(건수만) ===")
    print("   ", json.dumps(sample, ensure_ascii=False, sort_keys=True))
    end = digest()
    head1 = subprocess.run(["git", "-C", WT, "rev-parse", "HEAD"], capture_output=True, text=True, check=True).stdout.strip()
    print(f"\n원본 sha256 {'불변' if end == start else '바뀜 — 결과 무효'} · HEAD 시작 = 끝: {head0 == head1}")
    sys.exit(0 if end == start and head0 == head1 else 1)


main()
