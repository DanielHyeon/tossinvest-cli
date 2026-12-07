#!/usr/bin/env python3
# a233 S4 실표본 전수 A/B — 감사의견 fixture 전부(dart-13~15 · 18~21)의 판정을 편집 전(git HEAD 의 opendart_audit.go)과
# 편집 후(작업 트리)로 재서 표로 냄. 사본(tools/a233-s4-ab-<pid>/)에서만 돌고 끝나면 지움. OpenDART 호출 0(fixture 만 읽음).
# 판정 단위: 파일마다 당기 판정(outcome · unconfirmed · word · filing) + 행마다 dartAuditClassify(전기 · 전전기 행 포함).
# 실행: python3 -I <this> <저장소 루트> [기준 리비전, 기본 HEAD]
import json, os, shutil, subprocess, sys

ROOT = os.path.abspath(sys.argv[1])
REV = sys.argv[2] if len(sys.argv) > 2 else "HEAD"
PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
CP = os.path.join(ROOT, "tools", f"a233-s4-ab-{os.getpid()}")
FIX = [("dart-13-audit-samsung-2025-11011.json", "00126380", 2025), ("dart-14-audit-taeyoung-2023-11011.json", "00153861", 2023),
       ("dart-15-audit-samsung-2026-11012.json", "00126380", 2026), ("dart-18-audit-kgmobility-2020-11011.json", "00138242", 2020),
       ("dart-19-audit-ihq-2023-11011.json", "00154426", 2023), ("dart-20-audit-dynamicdesign-2024-11011.json", "00453488", 2024),
       ("dart-21-audit-dynamicdesign-2025-11011.json", "00453488", 2025)]
DUMP = """package main

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestS4ABDump(t *testing.T) {
	for _, f := range []struct {
		name, corp string
		year       int
	}{%s} {
		a, err := parseDartAudit(discFixture(t, f.name), f.corp, f.year)
		if err != nil {
			t.Fatal(err)
		}
		v := dartAuditCurrentVerdict(a)
		rows := []string{}
		for _, r := range a.Rows {
			out, word, reason := dartAuditClassify(r.Opinion)
			rows = append(rows, string(out)+"/"+word+"/"+reason)
		}
		b, _ := json.Marshal(map[string]any{"f": f.name, "outcome": v.Outcome, "unconfirmed": v.Unconfirmed, "word": v.NonCleanWord,
			"raw_len": len(v.OpinionRaw), "filing": v.FilingID, "rows": rows})
		fmt.Println("S4AB " + string(b))
	}
}
"""


def dump(label):
    r = subprocess.run(["rtk", "proxy", "go", "test", "-count=1", "-run", "^TestS4ABDump$", "-v", "."], cwd=CP,
                       capture_output=True, text=True, timeout=900)
    if r.returncode != 0:
        sys.exit(f"{label} run failed:\n{r.stdout}{r.stderr}")
    return {d["f"]: d for d in (json.loads(l[5:]) for l in r.stdout.splitlines() if l.startswith("S4AB "))}


def main():
    if any(d.startswith("a233-s4-ab-") for d in os.listdir(os.path.join(ROOT, "tools"))):
        sys.exit("stale A/B copy under tools/ — remove it first")
    lit = ", ".join(f'{{"{n}", "{c}", {y}}}' for n, c, y in FIX)
    try:
        shutil.copytree(PKG, CP)
        open(os.path.join(CP, "s4ab_dump_test.go"), "w", encoding="utf-8").write(DUMP % lit)
        after = dump("after")
        old = subprocess.run(["git", "-C", ROOT, "show", f"{REV}:tools/a233-lane-paper-compare/opendart_audit.go"],
                             capture_output=True, check=True).stdout
        open(os.path.join(CP, "opendart_audit.go"), "wb").write(old)
        # 편집 후 시험 파일은 편집 전 코드에 없는 필드를 쓰므로 빼고 잼(덤프 시험만 필요)
        os.remove(os.path.join(CP, "opendart_audit_s4_test.go"))
        before = dump("before")
    finally:
        shutil.rmtree(CP, ignore_errors=True)
    rev = subprocess.run(["git", "-C", ROOT, "rev-parse", REV], capture_output=True, text=True, check=True).stdout.strip()
    print(f"# 기준 {REV} = {rev}")
    print("| fixture | 편집 전 당기 판정 | 편집 후 당기 판정 | 행별 classify(전 → 후) | 같음 |")
    print("|---|---|---|---|---|")
    diff = 0
    for n, _, _ in FIX:
        b, a = before[n], after[n]
        same = b == a
        diff += not same
        fmt = lambda d: f"{d['outcome']} {d['word'] or d['unconfirmed'] or '-'}"
        rows = " · ".join(x if x == y else f"{x}→{y}" for x, y in zip(b["rows"], a["rows"]))
        print(f"| {n} | {fmt(b)} | {fmt(a)} | {rows} | {'예' if same else '**아니오**'} |")
    print(f"# 달라진 표본 {diff} / {len(FIX)}")
    if len(before) != len(FIX) or len(after) != len(FIX):
        sys.exit("fixture count mismatch")


main()
