#!/usr/bin/env python3
# a233 로트 D 셋째 묶음(r1e) — 가드 셋(7 · 8 · 9번)을 넣기 전에 「그 가드가 거부할 정상 입력」 을 시험 전건에서 셈(브리프 ① 3 ⓑ · ② 5 · ③ 4).
# 사본(<워크트리>/tools/a233-r1e-scan-<pid>)에 계측 셋을 넣고 시험 전건(go test -count=1 .)을 돌림 — 원본 패키지는 고치지 않음(sha256 앞뒤 대조):
#   list  — dartCBCollect 가 끝 쪽까지 다 읽고 성공으로 돌려주는 자리: (첫 쪽 total_count, 모든 쪽 행 수 합, 쪽 수). 합 ≠ 총건수 가 7번 가드가 거부할 모양.
#   cb    — laneBLoad 의 발행결정 상세를 받은 뒤(「listed && (noData || 0건)」 검사 바로 앞): 목록 발행결정 행 수(단계 날짜까지 접수 · 뒤 접수),
#           애매한 이름(Held) 행 수, 상세 행 수(전부 · 단계 날짜까지), 목록 접수번호가 상세 접수번호에 다 있는지(집합), 013 여부.
#           「목록 n ≥ 1 · 상세 1 이상이지만 n 보다 적음(수)」 · 「목록 접수번호 중 상세에 없는 것 있음(집합)」 이 8번 가드가 거부할 모양.
#   liab  — ScoreEvaluate 항목 4 를 정하기 직전: 부채총계 · 자본총계의 부호(nil 은 결측). 부채총계 < 0 이 9번 가드가 바꿀 모양.
# 양성 대조(사본에만 넣는 시험 zz_r1escan_pos_test.go): 계측이 세 모양을 실제로 보는지 — 총 2건 · 1줄 목록, 목록 2(원 공시 + 정정) · 상세 1(정정만),
# 부채총계 −1. 출력에는 시험 이름과 건수만 실음(종목 · 접수번호 · 수치는 싣지 않음).
# 실행: python3 -I <this> <워크트리 루트>   — 메모리 상한 6G · 앵커 1회 일치 단언 · 사본은 끝에 지움 · 실호출 0(시험은 가짜 전송만 씀).
import collections, hashlib, json, os, shutil, subprocess, sys, tempfile

WT = os.path.abspath(sys.argv[1])
PKG = os.path.join(WT, "tools/a233-lane-paper-compare")
D = os.path.join(WT, "tools", f"a233-r1e-scan-{os.getpid()}")
MEM = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]

HOOKS = [
    ("opendart.go", "\tvar first DartListPage\n", "\tvar first DartListPage\n\tscanRows := 0\n"),
    ("opendart.go", "\t\taddConvertibleBonds(out, p.Rows)\n\t\tif page >= p.TotalPage {\n\t\t\treturn out, nil\n",
     "\t\taddConvertibleBonds(out, p.Rows)\n\t\tscanRows += len(p.Rows)\n\t\tif page >= p.TotalPage {\n\t\t\tscanList(first.TotalCount, scanRows, page)\n\t\t\treturn out, nil\n"),
    ("assemble_laneb.go", "\tif listed && (noData || len(sl.cb) == 0) {\n", "\tscanCB(cb, sym, day, decs, sl.cb, noData)\n\tif listed && (noData || len(sl.cb) == 0) {\n"),
    ("assemble_laneb.go", "\tif !listed && len(cb.Held[sym]) == 0 {\n", "\tif !listed && len(cb.Held[sym]) == 0 {\n\t\tscanLine(map[string]any{\"k\": \"cb0\"})\n"),
    ("score.go", "\titem4 := scoreMissing(4, ScoreReasonInputMissing, nil)\n", "\tscanLiab(liab, eq)\n\titem4 := scoreMissing(4, ScoreReasonInputMissing, nil)\n"),
]

HOOKF = '''package main

import (
	"encoding/json"
	"math/big"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
)

// 사본 전용 계측(r1e_scan) — 한 줄 JSON 을 A233_SCAN_OUT 파일에 덧붙임.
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

func scanLine(m map[string]any) {
	m["t"] = scanTestName()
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

func scanList(total, rows, pages int) {
	scanLine(map[string]any{"k": "list", "total": total, "rows": rows, "pages": pages})
}

func scanCB(cb DartCBList, sym, day string, all, kept []DartCBDecision, noData bool) {
	var ids []string
	for _, x := range kept {
		ids = append(ids, x.FilingID)
	}
	listIn, listAfter, missing := 0, 0, 0
	for _, f := range cb.Filings[sym] {
		if !krFiledOnOrBefore(f.FilingID, day) {
			listAfter++
			continue
		}
		listIn++
		if !slices.Contains(ids, f.FilingID) {
			missing++
		}
	}
	scanLine(map[string]any{"k": "cb", "list": listIn, "list_after": listAfter, "held": len(cb.Held[sym]), "detail_all": len(all), "detail": len(kept), "set_missing": missing, "nodata": noData})
}

func scanLiab(liab, eq *big.Rat) {
	sg := func(x *big.Rat) string {
		if x == nil {
			return "nil"
		}
		return map[int]string{-1: "neg", 0: "zero", 1: "pos"}[x.Sign()]
	}
	scanLine(map[string]any{"k": "liab", "liab": sg(liab), "eq": sg(eq)})
}
'''

POSF = '''package main

import (
	"testing"
)

// 양성 대조(사본 전용): 계측이 세 모양을 실제로 보는지.
func TestR1eScanPosList(t *testing.T) {
	c := &discClient{}
	c.dartCBCollect(func(page int) (DartListPage, error) {
		return DartListPage{TotalPage: 1, TotalCount: 2, Rows: []DartListRow{{CorpCode: "00000001", ReportName: "x", RceptNo: "20261201000001", RceptDt: "20261201"}}}, nil
	})
}

func TestR1eScanPosCB(t *testing.T) {
	d := laneBDocs(t)
	d.docs["list 1"] = laneBCBPage(t, laneBCBUnrelated, [4]string{"00000100", "000100", laneBCBName, "20260520000001"},
		[4]string{"00000100", "000100", "[기재정정]" + laneBCBName, "20260520000002"})
	d.docs["cvbd 00000100"] = laneBCvbd(t, "00000100", [2]string{"20260520000002", "1,000"})
	in := laneBDay(t, krDay, map[string][]dspec{"000100": laneBBase(300)}, "000100")
	if _, err := laneBAssemble(t, &in, &discMem{resp: laneBResp(d)}, 1000); err != nil {
		t.Fatal(err)
	}
}

func TestR1eScanPosLiab(t *testing.T) {
	in := scoreBase()
	valEdit(t, in.Reports, 2025, ValKindFY, func(r *ValReport) { r.TotalLiabilities = valS("-1") })
	if _, err := ScoreEvaluate(in); err != nil {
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
    out = tempfile.mkstemp(prefix="r1escan-", suffix=".jsonl", dir=os.environ.get("TMPDIR"))[1]
    try:
        shutil.copytree(PKG, D)
        for f, anc, rep in HOOKS:
            p = os.path.join(D, f)
            s = open(p, encoding="utf-8").read()
            assert s.count(anc) == 1, (f, "anchor", anc[:50])
            open(p, "w", encoding="utf-8").write(s.replace(anc, rep))
        open(os.path.join(D, "zz_r1escan_hook.go"), "w", encoding="utf-8").write(HOOKF)
        open(os.path.join(D, "zz_r1escan_pos_test.go"), "w", encoding="utf-8").write(POSF)
        r = subprocess.run(MEM + ["rtk", "proxy", "go", "test", "-count=1", "."], cwd=D, env=dict(os.environ, A233_SCAN_OUT=out),
                           capture_output=True, text=True, timeout=1800)
        tail = (r.stdout + r.stderr)[-400:]
        print("HEAD", head0, "· go test rc", r.returncode)
        if r.returncode != 0:
            print(tail)
            sys.exit("suite not GREEN in the instrumented copy — results invalid")
        rows = [json.loads(l) for l in open(out, encoding="utf-8")]
    finally:
        shutil.rmtree(D, ignore_errors=True)
        if os.path.exists(out):
            os.remove(out)
    pos = {"TestR1eScanPosList", "TestR1eScanPosCB", "TestR1eScanPosLiab"}
    for part in ("양성 대조", "시험 전건(양성 대조 밖)"):
        sel = [x for x in rows if (x["t"] in pos) == (part == "양성 대조")]
        print(f"\n=== {part} ===")
        # 7번: 목록 모음
        L = [x for x in sel if x["k"] == "list"]
        bad = [x for x in L if x["rows"] != x["total"]]
        print(f"[7 list] 성공한 모음 {len(L)} · 행 수 합 ≠ total_count {len(bad)}"
              f" (합 < 총 {sum(x['rows'] < x['total'] for x in bad)} · 합 > 총 {sum(x['rows'] > x['total'] for x in bad)})"
              f" · 총 0 · 0줄 {sum(x['total'] == 0 and x['rows'] == 0 for x in L)} · 여러 쪽 {sum(x['pages'] > 1 for x in L)}")
        for t, n in sorted(collections.Counter(x["t"] for x in bad).items()):
            print(f"    어긋남 시험 {t} × {n}")
        # 8번: 발행결정 상세
        C = [x for x in sel if x["k"] == "cb"]
        print(f"[8 cb] 목록에 없어 호출 0(cb0) {sum(x['k'] == 'cb0' for x in sel)} · 상세를 받은 자리 {len(C)}")
        shapes = collections.Counter()
        names = collections.defaultdict(set)
        for x in C:
            if x["list"] == 0:
                shape = "목록 0(애매한 이름만 — Held)" if x["held"] else "목록 0 · Held 0(?)"
            elif x["detail"] == 0:
                shape = "목록 ≥1 · 상세 0(지금 cvbd_unmatched)"
            elif x["detail"] < x["list"]:
                shape = "목록 ≥1 · 상세 일부(수 부족 — 8번 수 규칙이 거부)"
            elif x["set_missing"]:
                shape = "목록 ≥1 · 상세 수는 충분 · 목록 접수번호 일부가 상세에 없음(8번 집합 규칙만 거부)"
            else:
                shape = "목록 ≥1 · 목록 접수번호 전부가 상세에 있음"
            if x["list_after"]:
                shape += " [목록에 단계 날짜 뒤 접수 행 있음]"
            if x["held"]:
                shape += " [Held 도 있음]"
            shapes[shape] += 1
            names[shape].add(x["t"])
        for s, n in sorted(shapes.items()):
            print(f"    {s}: {n} · 시험 {sorted(names[s])}")
        # 9번: 부채총계
        Z = [x for x in sel if x["k"] == "liab"]
        key = lambda x: f"부채 {x['liab']} · 자본 {x['eq']}"
        sh = collections.Counter(key(x) for x in Z)
        print(f"[9 liab] 항목 4 를 정한 자리 {len(Z)}")
        for s, n in sorted(sh.items()):
            who = sorted({x["t"] for x in Z if key(x) == s}) if s.startswith("부채 neg") or s.startswith("부채 zero") else None
            print(f"    {s}: {n}" + (f" · 시험 {who}" if who else ""))
    end = digest()
    head1 = subprocess.run(["git", "-C", WT, "rev-parse", "HEAD"], capture_output=True, text=True, check=True).stdout.strip()
    print(f"\n원본 sha256 {'불변' if end == start else '바뀜 — 결과 무효'} · HEAD 시작 = 끝: {head0 == head1}")
    sys.exit(0 if end == start and head0 == head1 else 1)


main()
