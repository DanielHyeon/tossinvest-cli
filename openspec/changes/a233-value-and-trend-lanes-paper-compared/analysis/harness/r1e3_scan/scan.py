#!/usr/bin/env python3
# a233 r1e3 — 8번 「가」 대조를 행 수에서 서로 다른 접수번호 수로 바꾸기 전 픽스처 전수(브리프 r1e3 순서 2).
# 사본(<워크트리>/tools/a233-r1e3-scan-<pid>)에만 계측 한 줄을 넣고 시험 전건을 돌림 — 원본 불변(sha256 앞뒤 대조).
# laneBLoad 의 「listed && (noData || 0건)」 검사 바로 앞에서 적음: 원 공시(단계 날짜 이하) 행 수 · 서로 다른 접수번호 수, 상세(단계 날짜 이하) 행 수 ·
# 서로 다른 접수번호 수, 한 접수번호가 상세 여러 행인 접수번호 수, 원 공시 중복 접수번호 수, 지금 판정(행 수 규칙) · 새 판정(접수번호 수 규칙).
# 양성 대조: 상세에 같은 접수번호 행 둘 + 다른 원 공시의 상세 빠짐 → 지금 확인 완료(가려짐) · 새 판정 불가여야 함.
# 음성 대조: 같은 원 공시가 목록에 두 번(중복) · 상세 전건 → 지금 판정 불가(잘못 거부) · 새 확인 완료여야 함.
# 출력은 시험 이름과 건수만. 실행: python3 -I <this> <워크트리 루트> — 메모리 상한 6G · 앵커 1회 일치 단언 · 사본은 끝에 지움 · 실호출 0.
import collections, hashlib, json, os, shutil, subprocess, sys, tempfile

WT = os.path.abspath(sys.argv[1])
PKG = os.path.join(WT, "tools/a233-lane-paper-compare")
D = os.path.join(WT, "tools", f"a233-r1e3-scan-{os.getpid()}")
MEM = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]

HOOKS = [
    ("assemble_laneb.go", "\tif listed && (noData || len(sl.cb) == 0) {\n",
     "\tscanCB3(cb, sym, day, sl.cb, noData, listed)\n\tif listed && (noData || len(sl.cb) == 0) {\n"),
]

HOOKF = '''package main

import (
	"encoding/json"
	"os"
	"runtime"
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

func scanCB3(cb DartCBList, sym, day string, kept []DartCBDecision, noData, listed bool) {
	origRows, orig := 0, map[string]int{}
	for _, id := range cb.Originals[sym] {
		if krFiledOnOrBefore(id, day) {
			origRows++
			orig[id]++
		}
	}
	det := map[string]int{}
	for _, x := range kept {
		det[x.FilingID]++
	}
	multi, dupOrig := 0, 0
	for _, n := range det {
		if n > 1 {
			multi++
		}
	}
	for _, n := range orig {
		if n > 1 {
			dupOrig++
		}
	}
	now, next := "ok", "ok"
	switch {
	case listed && (noData || len(kept) == 0):
		now, next = "cvbd_unmatched", "cvbd_unmatched"
	default:
		if len(kept) < origRows {
			now = "cvbd_detail_incomplete"
		}
		if len(det) < len(orig) {
			next = "cvbd_detail_incomplete"
		}
	}
	m := map[string]any{"t": scanTestName(), "orig_rows": origRows, "orig_ids": len(orig), "dup_orig": dupOrig, "det_rows": len(kept), "det_ids": len(det),
		"multi": multi, "listed": listed, "nodata": noData, "now": now, "next": next}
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

func r1e3ScanRun(t *testing.T, list []byte, dets ...[2]string) {
	t.Helper()
	d := laneBDocs(t)
	d.docs["list 1"] = list
	d.docs["cvbd 00000100"] = laneBCvbd(t, "00000100", dets...)
	in := laneBDay(t, krDay, map[string][]dspec{"000100": laneBBase(300)}, "000100")
	if _, err := laneBAssemble(t, &in, &discMem{resp: laneBResp(d)}, 1000); err != nil {
		t.Fatal(err)
	}
}

// 양성 대조(지어낸 값): 원 공시 둘 · 상세는 한 접수번호 행 둘(다른 원 공시 상세 빠짐) → 새 규칙이 판정 불가로 봐야 함.
func TestR1e3ScanPosDupDetail(t *testing.T) {
	r1e3ScanRun(t, laneBCBPage(t, laneBCBUnrelated, [4]string{"00000100", "000100", laneBCBName, "20260520000001"},
		[4]string{"00000100", "000100", laneBCBName, "20260610000001"}),
		[2]string{"20260520000001", "1,000"}, [2]string{"20260520000001", "1,000"})
}

// 음성 대조(지어낸 값): 같은 원 공시 행이 목록에 두 번 · 상세 전건 → 새 규칙이 확인 완료로 봐야 함.
func TestR1e3ScanNegDupOriginal(t *testing.T) {
	r1e3ScanRun(t, laneBCBPage(t, laneBCBUnrelated, [4]string{"00000100", "000100", laneBCBName, "20260520000001"},
		[4]string{"00000100", "000100", laneBCBName, "20260520000001"}),
		[2]string{"20260520000001", "1,000"})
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
    out = tempfile.mkstemp(prefix="r1e3scan-", suffix=".jsonl", dir=os.environ.get("TMPDIR"))[1]
    try:
        shutil.copytree(PKG, D)
        for f, anc, rep in HOOKS:
            p = os.path.join(D, f)
            s = open(p, encoding="utf-8").read()
            assert s.count(anc) == 1, (f, "anchor", anc[:60])
            open(p, "w", encoding="utf-8").write(s.replace(anc, rep))
        open(os.path.join(D, "zz_r1e3scan_hook.go"), "w", encoding="utf-8").write(HOOKF)
        open(os.path.join(D, "zz_r1e3scan_pos_test.go"), "w", encoding="utf-8").write(POSF)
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
    ctl = {"TestR1e3ScanPosDupDetail", "TestR1e3ScanNegDupOriginal"}
    for part in ("양성 · 음성 대조", "시험 전건(대조 밖)"):
        sel = [x for x in rows if (x["t"] in ctl) == (part == "양성 · 음성 대조")]
        print(f"\n=== {part} === 상세를 받은 자리 {len(sel)}")
        shape = lambda x: (f"원 공시 행 {x['orig_rows']} · 접수번호 {x['orig_ids']} (중복 {x['dup_orig']}) · 상세 행 {x['det_rows']} · 접수번호 {x['det_ids']}"
                           f" (여러 행 {x['multi']}) · listed {x['listed']} · noData {x['nodata']} · 지금 {x['now']} → 새 {x['next']}")
        c = collections.Counter(shape(x) for x in sel)
        names = collections.defaultdict(set)
        for x in sel:
            names[shape(x)].add(x["t"])
        for s, n in sorted(c.items()):
            print(f"    {s}: {n} · 시험 {sorted(names[s])}")
        flip_in = [x for x in sel if x["now"] == "ok" and x["next"] != "ok"]
        flip_out = [x for x in sel if x["now"] != "ok" and x["next"] == "ok"]
        print(f"  새로 판정 불가 {len(flip_in)} · 시험 {sorted({x['t'] for x in flip_in})}")
        print(f"  판정 불가 → 확인 완료 {len(flip_out)} · 시험 {sorted({x['t'] for x in flip_out})}")
        print(f"  한 접수번호 · 상세 여러 행이 있는 자리 {sum(x['multi'] > 0 for x in sel)} · 원 공시 중복이 있는 자리 {sum(x['dup_orig'] > 0 for x in sel)}")
    end = digest()
    head1 = subprocess.run(["git", "-C", WT, "rev-parse", "HEAD"], capture_output=True, text=True, check=True).stdout.strip()
    print(f"\n원본 sha256 {'불변' if end == start else '바뀜 — 결과 무효'} · HEAD 시작 = 끝: {head0 == head1}")
    sys.exit(0 if end == start and head0 == head1 else 1)


main()
