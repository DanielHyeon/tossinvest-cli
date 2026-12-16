#!/usr/bin/env python3
# a233 r1e2 ② 8번 「가」 — 가드를 넣기 전에 「새로 판정 불가가 되는 정상 입력」 을 패키지 시험 전건에서 셈(브리프 r1e2 ② 순서 2).
# 사본(<워크트리>/tools/a233-r1e2-scan-<pid>)에만 계측을 넣고 시험 전건(go test -count=1 .)을 돌림 — 원본 패키지는 고치지 않음(sha256 앞뒤 대조):
#   사본의 DartCBList 에 원 공시 접수번호(대괄호 머리 없는 발행결정 행 — 상장 종목만) 칸을 더해 addConvertibleBonds 가 채우게 하고,
#   laneBLoad 가 상세를 거른 직후(「listed && (noData || 0건)」 검사 바로 앞)에 한 줄씩 적음:
#   N(단계 날짜 이하 접수 원 공시 행 — 접수번호 앞 8자리, 상세 쪽 krFiledOnOrBefore 와 같은 기준) · 원 공시 전체 · 정정 등 대괄호 행 수 ·
#   상세 전체 · 단계 날짜 이하 상세 · noData · listed · 지금 판정 · 새 규칙 판정.
# 새 규칙: listed && (noData || 상세 0) → cvbd_unmatched(지금 그대로), 그 밖에 상세 < N → cvbd_detail_incomplete, 아니면 확인 완료.
# 창 합치기(dartCBCollectWindows)도 원 공시 칸을 옮기게 함 — 첫 판은 이 hook 이 없어 양성 대조가 안 잡혀(원 공시 전체 0) 무효였음.
# 양성 대조(사본에만 넣는 시험): 원 공시 2 · 상세 1 → 새로 판정 불가여야 함 / 원 공시 + [기재정정] · 상세 정정본 1 → 확인 완료여야 함(정상 정정 꼴).
# 출력은 시험 이름과 건수만(종목 · 접수번호 · 수치 없음). 실행: python3 -I <this> <워크트리 루트> — 메모리 상한 6G · 앵커 1회 일치 단언 · 사본은 끝에 지움 · 실호출 0.
import collections, hashlib, json, os, shutil, subprocess, sys, tempfile

WT = os.path.abspath(sys.argv[1])
PKG = os.path.join(WT, "tools/a233-lane-paper-compare")
D = os.path.join(WT, "tools", f"a233-r1e2-scan-{os.getpid()}")
MEM = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]

HOOKS = [
    ("opendart.go", "\tHeld    map[string][]string    `json:\"held\"`\n}\n",
     "\tHeld    map[string][]string    `json:\"held\"`\n\tScanOrig map[string][]string `json:\"-\"`\n}\n"),
    ("opendart.go", "\treturn DartCBList{Filings: map[string][]FinFiling{}, Held: map[string][]string{}}\n",
     "\treturn DartCBList{Filings: map[string][]FinFiling{}, Held: map[string][]string{}, ScanOrig: map[string][]string{}}\n"),
    ("opendart.go", "\t\t\tm.Filings[r.StockCode] = append(m.Filings[r.StockCode], FinFiling{FilingID: r.RceptNo, Date: date})\n",
     "\t\t\tm.Filings[r.StockCode] = append(m.Filings[r.StockCode], FinFiling{FilingID: r.RceptNo, Date: date})\n"
     "\t\t\tif !strings.HasPrefix(r.ReportName, \"[\") && m.ScanOrig != nil {\n\t\t\t\tm.ScanOrig[r.StockCode] = append(m.ScanOrig[r.StockCode], r.RceptNo)\n\t\t\t}\n"),
    ("opendart.go", "\t\tfor k, v := range part.Held {\n\t\t\tout.Held[k] = append(out.Held[k], v...)\n\t\t}\n",
     "\t\tfor k, v := range part.Held {\n\t\t\tout.Held[k] = append(out.Held[k], v...)\n\t\t}\n"
     "\t\tfor k, v := range part.ScanOrig {\n\t\t\tout.ScanOrig[k] = append(out.ScanOrig[k], v...)\n\t\t}\n"),
    ("assemble_laneb.go", "\tif listed && (noData || len(sl.cb) == 0) {\n",
     "\tscanCB2(cb, sym, day, decs, sl.cb, noData, listed)\n\tif listed && (noData || len(sl.cb) == 0) {\n"),
]

HOOKF = '''package main

import (
	"encoding/json"
	"os"
	"runtime"
	"strings"
	"sync"
)

// 사본 전용 계측(r1e2_scan) — 한 줄 JSON 을 A233_SCAN_OUT 파일에 덧붙임.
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

func scanCB2(cb DartCBList, sym, day string, all, kept []DartCBDecision, noData, listed bool) {
	n, orig := 0, len(cb.ScanOrig[sym])
	for _, id := range cb.ScanOrig[sym] {
		if krFiledOnOrBefore(id, day) {
			n++
		}
	}
	now, next := "ok", "ok"
	switch {
	case listed && (noData || len(kept) == 0):
		now, next = "cvbd_unmatched", "cvbd_unmatched"
	case len(kept) < n:
		next = "cvbd_detail_incomplete"
	}
	m := map[string]any{"t": scanTestName(), "n": n, "orig": orig, "bracket": len(cb.Filings[sym]) - orig, "held": len(cb.Held[sym]),
		"detail_all": len(all), "detail": len(kept), "nodata": noData, "listed": listed, "now": now, "next": next}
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

POSF = '''package main

import "testing"

// 양성 대조(사본 전용, 지어낸 값): 원 공시 둘 · 상세 하나 → 새 규칙이 판정 불가로 봐야 함.
func TestR1e2ScanPosIncomplete(t *testing.T) {
	d := laneBDocs(t)
	d.docs["list 1"] = laneBCBPage(t, laneBCBUnrelated, [4]string{"00000100", "000100", laneBCBName, "20260520000001"},
		[4]string{"00000100", "000100", laneBCBName, "20260610000001"})
	d.docs["cvbd 00000100"] = laneBCvbd(t, "00000100", [2]string{"20260520000001", "1,000"})
	in := laneBDay(t, krDay, map[string][]dspec{"000100": laneBBase(300)}, "000100")
	if _, err := laneBAssemble(t, &in, &discMem{resp: laneBResp(d)}, 1000); err != nil {
		t.Fatal(err)
	}
}

// 음성 대조(사본 전용, 지어낸 값): 원 공시 + [기재정정] · 상세는 정정본 하나 → 정상 정정 꼴이라 확인 완료여야 함.
func TestR1e2ScanPosCorrection(t *testing.T) {
	d := laneBDocs(t)
	d.docs["list 1"] = laneBCBPage(t, laneBCBUnrelated, [4]string{"00000100", "000100", laneBCBName, "20260520000001"},
		[4]string{"00000100", "000100", "[기재정정]" + laneBCBName, "20260520000002"})
	d.docs["cvbd 00000100"] = laneBCvbd(t, "00000100", [2]string{"20260520000002", "1,000"})
	in := laneBDay(t, krDay, map[string][]dspec{"000100": laneBBase(300)}, "000100")
	if _, err := laneBAssemble(t, &in, &discMem{resp: laneBResp(d)}, 1000); err != nil {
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
    out = tempfile.mkstemp(prefix="r1e2scan-", suffix=".jsonl", dir=os.environ.get("TMPDIR"))[1]
    try:
        shutil.copytree(PKG, D)
        for f, anc, rep in HOOKS:
            p = os.path.join(D, f)
            s = open(p, encoding="utf-8").read()
            assert s.count(anc) == 1, (f, "anchor", anc[:60])
            open(p, "w", encoding="utf-8").write(s.replace(anc, rep))
        open(os.path.join(D, "zz_r1e2scan_hook.go"), "w", encoding="utf-8").write(HOOKF)
        open(os.path.join(D, "zz_r1e2scan_pos_test.go"), "w", encoding="utf-8").write(POSF)
        r = subprocess.run(MEM + ["rtk", "proxy", "go", "test", "-count=1", "."], cwd=D, env=dict(os.environ, A233_SCAN_OUT=out),
                           capture_output=True, text=True, timeout=1800)
        print("HEAD", head0, "· go test rc", r.returncode)
        if r.returncode != 0:
            print((r.stdout + r.stderr)[-600:])
            sys.exit("suite not GREEN in the instrumented copy — results invalid")
        rows = [json.loads(l) for l in open(out, encoding="utf-8")]
    finally:
        shutil.rmtree(D, ignore_errors=True)
        if os.path.exists(out):
            os.remove(out)
    pos = {"TestR1e2ScanPosIncomplete", "TestR1e2ScanPosCorrection"}
    for part in ("양성 · 음성 대조", "시험 전건(대조 밖)"):
        sel = [x for x in rows if (x["t"] in pos) == (part == "양성 · 음성 대조")]
        print(f"\n=== {part} === 상세를 받은 자리 {len(sel)}")
        shape = lambda x: (f"N {x['n']} · 원 공시 전체 {x['orig']} · 대괄호 행 {x['bracket']} · Held {x['held']} · 상세 {x['detail']}/{x['detail_all']}"
                           f" · noData {x['nodata']} · listed {x['listed']} · 지금 {x['now']} → 새 {x['next']}")
        c = collections.Counter(shape(x) for x in sel)
        names = collections.defaultdict(set)
        for x in sel:
            names[shape(x)].add(x["t"])
        for s, n in sorted(c.items()):
            print(f"    {s}: {n} · 시험 {sorted(names[s])}")
        flip = [x for x in sel if x["now"] == "ok" and x["next"] != "ok"]
        print(f"  새로 판정 불가가 되는 자리 {len(flip)} · 시험 {sorted({x['t'] for x in flip})}")
    end = digest()
    head1 = subprocess.run(["git", "-C", WT, "rev-parse", "HEAD"], capture_output=True, text=True, check=True).stdout.strip()
    print(f"\n원본 sha256 {'불변' if end == start else '바뀜 — 결과 무효'} · HEAD 시작 = 끝: {head0 == head1}")
    sys.exit(0 if end == start and head0 == head1 else 1)


main()
