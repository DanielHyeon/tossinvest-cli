#!/usr/bin/env python3
# a233 W3c-A5 로트 끝(A5c 4593542f7) Manager 독립 변이 — 생산 diff(ac221fc31..4593542f7 의 opendart_audit.go)를 읽어 고름. 구현자 목록(N · C)은 보지 않음.
# 틀은 로트 브랜치의 공용 하네스(w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 · 앵커 1회 일치 아니면 NOT_APPLIED · 원본 sha256 앞뒤 · 사본 삭제.
# 실행: python3 -I <this> <로트 워크트리 루트> [--dry] [변이 id ...]
import os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "w3ca5c_mgr"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-w3ca5cmgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-w3ca5cmgr-mut-"
A = "opendart_audit.go"
END = "(k == len(rs) || nl[k] || !unicode.IsLetter(rs[k]))"
ns["M"] = [
    ("m1", A, [(END, "(k == len(rs) || nl[k] || !unicode.IsLetter(rs[k]) && !unicode.IsNumber(rs[k]))")], "숫자가 이어지면 끝이 아님(「해당사항 없음1)」 이 발동으로)"),
    ("m2", A, [(END, "(k == len(rs) || nl[k] || dartAuditClauseStop(rs[k]))")], "「끝」 을 절 경계로 좁힘(쉼표 · 여는 괄호 뒤가 끝이 아님)"),
    ("m3", A, [(END, "(k == len(rs) || nl[k] || !unicode.IsLetter(rs[k]) || rs[k] == '이')")], "조사 「이」 가 이어져도 끝(「없음이 아님」 누수)"),
    ("m4", A, [(END, "(k == len(rs) || nl[to] || !unicode.IsLetter(rs[k]))")], "줄바꿈을 끝 꼴 뒤가 아니라 예외 끝에서 봄"),
    ("m5", A, [("\t\tk := to + utf8.RuneCountInString(e)\n", "\t\tk := to + len(e)\n")], "끝 꼴 길이를 바이트로 셈"),
    ("m6", A, [("k <= len(rs) && string(rs[to:k]) == e && " + END, "k <= len(rs) && " + END)], "끝 꼴 글자를 안 맞춰 봄(길이만큼 건너뛴 자리가 끝이면 예외)"),
    ("m7", A, [("\tif slices.Contains(dartAuditVerbDenials, d) {\n\t\tends = dartAuditVerbEnds\n", "\tif !slices.Contains(dartAuditVerbDenials, d) {\n\t\tends = dartAuditVerbEnds\n")], "명사 꼴 · 동사 꼴의 끝 꼴을 맞바꿈"),
    ("m8", A, [('var dartAuditA4Denials = []string{dartAuditTermDenial, "없음", "해당없음"}', 'var dartAuditA4Denials = []string{dartAuditTermDenial, "없음"}')], "옛 예외 「해당없음」 이 끝 꼴 규칙을 탐(A4 와 달라짐)"),
    ("m9", A, [('var dartAuditA4Denials = []string{dartAuditTermDenial, "없음", "해당없음"}', 'var dartAuditA4Denials = []string{dartAuditTermDenial, "해당없음"}')], "옛 예외 「없음」 이 끝 꼴 규칙을 탐"),
    ("m10", A, [('var dartAuditA4Denials = []string{dartAuditTermDenial, "없음", "해당없음"}', 'var dartAuditA4Denials = []string{"없음", "해당없음"}')], "옛 예외 「아님」 이 끝 꼴 규칙을 탐"),
    ("m11", A, [('"", "음", "았음", "았습니다", "습니다", "는다", "았다"}', '"", "음", "았음", "았습니", "습니다", "는다", "았다"}')], "끝 꼴 「았습니다」 를 「았습니」 로(끝 꼴이 접두로만 맞음)"),
    ("m12", A, [("\tfor _, e := range ends {\n", "\tfor _, e := range ends[:1] {\n")], "끝 꼴을 첫째(빈 글자열)만 시도"),
    ("m13", A, [("\tdartAuditLongest(dartAuditQualifiedParticles) + dartAuditLongest(dartAuditQualifiedDenials)\n", "\tdartAuditLongest(dartAuditQualifiedParticles) + dartAuditLongest(dartAuditA4Denials)\n")], "용어 뒤 창을 옛 예외 길이로 셈(19 → 17)"),
    ("m14", A, [("\t\t\treturn dartAuditTermDenied(rs, nl, j)\n", "\t\t\treturn dartAuditTermDenied(rs, nl, j) || after.negated(rs, nl, i, j)\n")], "용어 꼴이 예외 밖이면 뒤 창 부정어로 떨어짐"),
    ("m15", A, [(END, "(k == len(rs) || nl[k] || !unicode.Is(unicode.Hangul, rs[k]))")], "한글만 글자로 봄(영문자 · 한자가 이어져도 끝)"),
    ("m16", A, [('var dartAuditQualifiedParticles = append(slices.Clone(dartAuditTermParticles), "을", "를")', 'var dartAuditQualifiedParticles = append(slices.Clone(dartAuditTermParticles), "을", "를", "에")')], "「한정」 쪽 조사에 「에」 를 더함(목록 밖 조사)"),
    ("m17", A, [("\tfrom, _ := dartAuditDeniedBy(rs, j, dartAuditCleanTermWindow, dartAuditTermParticles, []string{dartAuditTermDenial})\n", "\tfrom, _ := dartAuditDeniedBy(rs, j, dartAuditCleanTermWindow, dartAuditQualifiedParticles, []string{dartAuditTermDenial})\n")], "「적정」 쪽에도 조사 「을 · 를」(「적정의견을 아님」 이 확인 불가로)"),
]
if DRY:
    bad = 0
    for mid, f, pairs, _ in ns["M"]:
        s = open(os.path.join(ns["PKG"], f), encoding="utf-8").read()
        for old, _n in pairs:
            if s.count(old) != 1:
                bad += 1; print(f"NOT_APPLIED {mid}: {s.count(old)} matches: {old[:70]!r}")
    print(f"dry: {len(ns['M'])} mutants, bad {bad}"); sys.exit(1 if bad else 0)
ns["main"]()
