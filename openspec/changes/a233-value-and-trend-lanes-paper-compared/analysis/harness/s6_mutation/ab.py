#!/usr/bin/env python3
# a233 S6 A/B — S5 ab.py 를 본으로 함. 감사의견 판정을 편집 전(기준 리비전의 opendart_audit.go = D10 76 규칙)과 편집 후(작업 트리 = D10 80 · 83 규칙)로 재서 표로 냄.
# 모집단 둘을 따로 셈: (1) 실표본 — 감사의견 fixture 전부(dart-13~15 · 18~21, S4 ab.py 와 같은 7개), 파일마다 당기 판정 + 행마다 dartAuditClassify,
# (2) 합성 — 아래 SYN(S5 ab.py 의 46개 그대로 + S6 시험 · 사람 문장 + fail-closed 양쪽 후보, 실표본 아님). 바뀐 것은 방향(적정 → 비적정 · 비적정 → 적정 등)을 적음.
# 사본(tools/a233-s6-ab-<pid>/)에서만 돌고 끝나면 지움. OpenDART 호출 0(fixture 만 읽음).
# 실행: python3 -I <this> <저장소 루트> <기준 리비전>   (기준은 필수 — 커밋 뒤 HEAD 를 기준으로 주면 자기 자신과 견주게 되므로, 기준 파일이 작업 트리와 같으면 멈춤)
# 원본 패키지는 건드리지 않음 — 시작 · 끝에 원본 .go sha256 을 재서 같음을 단언(S5 리뷰).
import hashlib, json, os, shutil, signal, subprocess, sys

ROOT = os.path.abspath(sys.argv[1])
if len(sys.argv) != 3:
    sys.exit("usage: ab.py <repo root> <baseline revision>")
REV = sys.argv[2]
PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
CP = os.path.join(ROOT, "tools", f"a233-s6-ab-{os.getpid()}")
FIX = [("dart-13-audit-samsung-2025-11011.json", "00126380", 2025), ("dart-14-audit-taeyoung-2023-11011.json", "00153861", 2023),
       ("dart-15-audit-samsung-2026-11012.json", "00126380", 2026), ("dart-18-audit-kgmobility-2020-11011.json", "00138242", 2020),
       ("dart-19-audit-ihq-2023-11011.json", "00154426", 2023), ("dart-20-audit-dynamicdesign-2024-11011.json", "00453488", 2024),
       ("dart-21-audit-dynamicdesign-2025-11011.json", "00453488", 2025)]
G = lambda n: "가" * n
SYN = [
    # 사람 결정 D10 76 의 시험 넷 · 새는 꼴 셋
    "…에 한정되지 않습니다", "한정의견", "적정의견", "부적정",
    "적정의견이 아니라 한정의견", "틀림없이 한정의견", "한정의견을 표명하지 않을 수 없었습니다",
    # S4 경계 표(opendart_audit_s4_test.go TestDartAuditQualifiedNegationBoundaries 의 의견 문자열)
    "적정의견.한정" + G(7) + "않", "적정의견.한정" + G(8) + "않", "적정의견.않" + G(7) + "한정", "적정의견.않" + G(8) + "한정",
    "적정의견.한정" + G(7) + "없", "적정의견.한정" + G(6) + "아니", "적정의견.한정" + G(7) + "아니",
    "적정의견.면제" + G(6) + "한정", "적정의견.면제" + G(7) + "한정",
    "적정의견. 한정되는 것으로 해석되지 않습니다", "적정의견. 감사증거를 입수할 수 없었습니다. 한정의견근거", "적정의견.한정.않",
    "적정의견. 한정되는 것은 아닙니다", "적정의견. 한정되지 아니합니다", "적정의견. 한정된 사항은 없습니다", "적정의견. 한정되지 않습니다",
    "적정의견. 면제 범위에 한정", "적정의견. 감사범위는 이에 한정되지 않습니다. 한정의견근거", "한정의견\n감사범위는 이에 한정되지 않습니다",
    "감사범위는 이에 한정되지 않습니다. 의견거절", "감사범위는 이에 한정되지 않습니다", "부적정의견이 없지 않습니다", "비적정 사항 없음",
    "의견거절이 아니라는 해석", "(연결)적정의견\n특기사항 없음\n(별도)한정의견", "(연결) 해당사항 없음\n(별도) 한정의견", "적정\n한정의견\n이상 없음",
    "적정 없음\r\n한정의견", "적정의견. 한정되지\n않습니다", "적정의견. 감사증거를 입수할 수 없었습니다． 한정의견근거", "적정의견。한정。않",
    # S5 리뷰(적대 · red team)가 든 꼴 — 규칙(D10 76)이 덮지 않는 실제 문장 꼴 후보, 판정은 사람 몫
    "적정(연결), 한정(별도) - 강조사항 없음", "적정 의견, 한정 - 해당 없음", "(연결)적정의견 (별도)한정감사의견을 표명하지 않을 수 없었습니다",
    "(연결)적정의견 (별도)한정｡ 계속기업 불확실성 없음", "(연결)적정의견 (별도)한정! 특기사항 없음",
    "(연결)적정의견 (별도)한정\u200b의견을 표명하지 않을 수 없었습니다", "적정의견이 아님", "적정의견 표명 거절",
    # S6 — 사람 문장(D10 80 시험 5 · v9 부록 C 12절 · D10 83 의 1)
    "적정의견 강조사항 없음", "적정의견. 강조사항 없음", "한정감사의견을 표명하지 않을 수 없었습니다", "한정 의견이 아님",
    # S6 — 정상(적정) 문장인데 이 규칙이 비적정 · 확인 불가로 거부할 수 있는 후보(오탐 쪽)
    "적정의견. 감사범위는 이에 한정(제한)되지 않습니다", "적정의견. 한정의견이 아닙니다", "적정의견. 한정의견이 아니다",
    "적정의견. 한정의견을 표명할 사유가 없음", "적정의견. 한정이 아님", "적정의견을 표명하지 아니할 수 없었습니다",
    "재무제표가 적정하게 표시되지 아니한 사항은 없습니다", "적정의견(감사인 변경 거절 사유 없음)", "㈜한정상사 적정의견",
    "(연결)적정의견\n(별도)적정의견이 아님", "적정의견이며 한정의견이 아님",
    # S6 — 비적정 문장인데 이 규칙이 통과 · 확인 불가로 흘릴 수 있는 후보(누출 쪽)
    "(연결)적정의견 (별도)한정 - 강조사항 없음", "(연결)적정의견, (별도)한정되지 않을 수 없었습니다", "(연결)적정의견 (별도)면제 사유 없는 한정",
    "(연결)적정의견 (별도)한정의견이 아님을 확인할 수 없음", "(연결)적정의견 (별도)한·정의견", "(연결)적정의견 (별도)限定意見",
    "(연결)적정의견 (별도)Qualified opinion", "(연결)적정의견 (별도)한정의견이 아니라고 할 수 없음", "(연결)적정의견 (별도)한정의견을 표명하지 아니할 수 없었습니다",
    "(연결)적정의견 (별도)한정(감사범위 제한) 없음", "적정（연결）, 한정（별도） - 강조사항 없음", "(연결)적정의견 (별도)한\u00ad정의견을 표명하지 않을 수 없었습니다",
    "(연결)적정의견 (별도)\u1112\u1161\u11ab\u110c\u1165\u11bc 사항 없음",
    # S6 리뷰(적대 · red team · testing)가 든 꼴 — 위 두 목록에 같은 축으로 더함
    "적정(연결)이 아님", "적정의견 표명\n거절", "적정의견…이 아님", "「적정」의견이 아님", "적정의견을 표명할 수 없음",
    "(연결) 적정의견, (별도) 한정의견 - 강조사항 아님", "(연결)적정의견 (별도)한\u034f정의견", "(연결)적정의견 (별도)한\u3164정의견",
    "(연결)적정의견 (별도)한\u0301정의견", "한정(限定)되지 않습니다. 적정의견", "감사범위는 이에 「한정」되지 않습니다. 적정의견",
    "적정의견. 재무제표에 대한 정보를 제공합니다", "구체적 정보 불충분",
]
DUMP = """package main

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestS6ABDump(t *testing.T) {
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
		b, _ := json.Marshal(map[string]any{"k": f.name, "outcome": v.Outcome, "unconfirmed": v.Unconfirmed, "word": v.NonCleanWord, "rows": rows})
		fmt.Println("S6AB " + string(b))
	}
	var syn []string
	if err := json.Unmarshal([]byte(%s), &syn); err != nil {
		t.Fatal(err)
	}
	for _, op := range syn {
		op := op
		v := dartAuditCurrentVerdict(DartAudit{FilingID: "합성", Rows: []DartAuditRow{{Period: "제1기(당기)", Opinion: &op}}})
		b, _ := json.Marshal(map[string]any{"k": op, "outcome": v.Outcome, "unconfirmed": v.Unconfirmed, "word": v.NonCleanWord})
		fmt.Println("S6AB " + string(b))
	}
}
"""


def dump(label):
    r = subprocess.run(["rtk", "proxy", "go", "test", "-count=1", "-run", "^TestS6ABDump$", "-v", "."], cwd=CP,
                       capture_output=True, text=True, timeout=900)
    if r.returncode != 0:
        sys.exit(f"{label} run failed:\n{r.stdout}{r.stderr}")
    return {d["k"]: d for d in (json.loads(l[5:]) for l in r.stdout.splitlines() if l.startswith("S6AB "))}


def snapshot():
    return {f: hashlib.sha256(open(os.path.join(PKG, f), "rb").read()).hexdigest() for f in sorted(os.listdir(PKG)) if f.endswith(".go")}


def main():
    if any(d.startswith(("a233-s6-ab-", "a233-s6-mut-")) for d in os.listdir(os.path.join(ROOT, "tools"))):
        sys.exit("stale A/B or mutation copy under tools/ — remove it first")
    old = subprocess.run(["git", "-C", ROOT, "show", f"{REV}:tools/a233-lane-paper-compare/opendart_audit.go"],
                         capture_output=True, check=True).stdout
    if old == open(os.path.join(PKG, "opendart_audit.go"), "rb").read():
        sys.exit(f"baseline {REV} opendart_audit.go equals the working tree — nothing to compare")
    # SIGTERM 으로 멈춰도 finally 가 돌아 사본이 지워지게 함(mutate.py 와 같음)
    signal.signal(signal.SIGTERM, lambda *_: sys.exit(143))
    start = snapshot()
    lit = ", ".join(f'{{"{n}", "{c}", {y}}}' for n, c, y in FIX)
    syn = json.dumps(json.dumps(SYN, ensure_ascii=False), ensure_ascii=False)  # Go 문자열 리터럴로 넣을 JSON
    try:
        shutil.copytree(PKG, CP)
        open(os.path.join(CP, "s6ab_dump_test.go"), "w", encoding="utf-8").write(DUMP % (lit, syn))
        after = dump("after")
        open(os.path.join(CP, "opendart_audit.go"), "wb").write(old)
        before = dump("before")
    finally:
        shutil.rmtree(CP, ignore_errors=True)
    if snapshot() != start:
        sys.exit("original package changed during the run")
    rev = subprocess.run(["git", "-C", ROOT, "rev-parse", REV], capture_output=True, text=True, check=True).stdout.strip()
    if len(before) != len(FIX) + len(SYN) or len(after) != len(FIX) + len(SYN):
        sys.exit(f"count mismatch before {len(before)} after {len(after)} want {len(FIX) + len(SYN)}")
    fmt = lambda d: f"{d['outcome']} {d['word'] or d['unconfirmed'] or '-'}"
    print(f"# 기준 {REV} = {rev} (편집 전 = D10 76 규칙) · 편집 후 = 작업 트리(D10 80 · 83 규칙) · 원본 opendart_audit.go sha256 {start['opendart_audit.go']} (시작 · 끝 같음)")
    print("## (1) 실표본 — 감사의견 fixture 7개(S4 · S5 A/B 와 같은 모집단)")
    print("| fixture | 편집 전 당기 판정 | 편집 후 당기 판정 | 행별 classify(전 → 후) | 같음 |")
    print("|---|---|---|---|---|")
    diff = 0
    for n, _, _ in FIX:
        b, a = before[n], after[n]
        same = b == a
        diff += not same
        rows = " · ".join(x if x == y else f"{x}→{y}" for x, y in zip(b["rows"], a["rows"]))
        print(f"| {n} | {fmt(b)} | {fmt(a)} | {rows} | {'예' if same else '**아니오**'} |")
    print(f"# 실표본 달라진 것 {diff} / {len(FIX)}")
    print("## (2) 합성 — 실표본 아님(시험 표 · 사람이 든 문장)")
    print("| 의견(합성) | 편집 전 | 편집 후 | 방향 |")
    print("|---|---|---|---|")
    tally = {}
    for op in SYN:
        b, a = before[op], after[op]
        if b == a:
            d = "같음"
        elif a["outcome"] == "nonclean" and b["outcome"] != "nonclean":
            d = "느슨 → 엄격(" + b["outcome"] + " → 비적정)"
        elif b["outcome"] == "nonclean" and a["outcome"] != "nonclean":
            d = "**엄격 → 느슨(비적정 → " + a["outcome"] + ")**"
        else:
            d = "기타 변화"
        tally[d.strip("*")] = tally.get(d.strip("*"), 0) + 1
        print(f"| {json.dumps(op, ensure_ascii=False)} | {fmt(b)} | {fmt(a)} | {d} |")
    print("# 합성 집계: " + " · ".join(f"{k} {v}" for k, v in sorted(tally.items())) + f" (전체 {len(SYN)})")


main()
