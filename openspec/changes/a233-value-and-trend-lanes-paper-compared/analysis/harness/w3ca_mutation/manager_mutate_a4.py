#!/usr/bin/env python3
# a233 W3c-A 로트 끝(A4 5822f53a4) Manager 독립 변이 — w3ca_mgr_mutate.py 의 28개(창 나누기 · 캐시 · 조립 · 논리 손절 ③)에
# 감사의견 「한정」 판정 쪽 변이(A4 생산 diff 68e174a96..5822f53a4 를 읽어 고름, 구현자 목록 M01~M18 은 보지 않음)를 EXTRA 로 더해 돌림.
# 실행: python3 -I <this> <로트 워크트리 루트> [--dry] [변이 id ...]
import os, sys

BASE = os.path.join(os.path.dirname(os.path.abspath(__file__)), "manager_mutate.py")
A = "opendart_audit.go"
EXTRA = [
    ("e1", A, [("unicode.Is(unicode.Pe, r) && r != '」'\n", "unicode.Is(unicode.Pe, r)\n")], "닫는 낫표가 다시 절 경계(규칙 1 되돌림)"),
    ("e2", A, [("unicode.Is(unicode.Pe, r) && r != '」'\n", "unicode.Is(unicode.Pe, r) && r != '」' && r != '』'\n")], "겹낫표 「』」 도 경계에서 뺌(문서가 이름 대지 않은 글자)"),
    ("e3", A, [("if n := dartAuditEmphasisAt(rs[k:end]); n > 0 {", "if n := dartAuditEmphasisAt(rs[k:end]); n < 0 {")], "「강조사항 없음」 선삭제 안 함(규칙 3)"),
    ("e4", A, [("for end < len(rs) && !dartAuditClauseStop(rs[end]) && !nl[end] {", "for end < len(rs) && end < i+12 && !dartAuditClauseStop(rs[end]) && !nl[end] {")], "뒤 창을 다시 12자로(규칙 4 되돌림)"),
    ("e5", A, [("for end < len(rs) && !dartAuditClauseStop(rs[end]) && !nl[end] {", "for end < len(rs) && !dartAuditClauseStop(rs[end]) {")], "뒤 창이 줄바꿈을 넘음"),
    ("e6", A, [("\treturn a.neg >= d && a.dbl < d\n", "\treturn a.neg >= d\n")], "이중 부정을 안 봄(규칙 5)"),
    ("e7", A, [("\treturn a.neg >= d && a.dbl < d\n", "\treturn a.neg >= 0 && a.dbl < d\n")], "같은 절 앞쪽 「한정」 몫의 부정어가 뒤 「한정」 도 지움"),
    ("e8", A, [("\treturn a.neg >= d && a.dbl < d\n", "\treturn a.neg >= d && a.dbl < 0\n")], "같은 절 앞쪽 이중 부정이 뒤 「한정」 의 부정을 지움(발동 쪽)"),
    ("e9", A, [("\tif a.pos == nil || j > a.end {\n", "\tif a.pos == nil {\n")], "절이 바뀌어도 앞 절의 창을 다시 씀"),
    ("e10", A, [('[]string{dartAuditTermDenial, "없음", "해당없음"}', "[]string{dartAuditTermDenial}")], "용어 꼴 예외 「없음 · 해당없음」 삭제(D10 89 되돌림)"),
    ("e11", A, [("\treturn dartAuditDeniedBy(rs, j, []string{dartAuditTermDenial})\n", "\treturn dartAuditDeniedBy(rs, j, dartAuditQualifiedDenials)\n")], "예외가 「적정」 쪽에도 걸림(「적정의견 없음」 이 확인 불가로)"),
    ("e12", A, [('[]string{"아니", "아님", "없", "않"}', '[]string{"아니", "없", "않"}')], "뒤 부정어 「아님」 삭제"),
    ("e13", A, [("\t\tif strings.HasPrefix(rest, s) {\n\t\t\treturn false\n", "\t\tif strings.HasPrefix(rest, s) || strings.HasSuffix(string(rs[max(i-4, 0):i]), s) {\n\t\t\treturn false\n")], "앞 표지 「(연결)한정」 규칙 되살림(D10 88 ① 되돌림)"),
    ("e14", A, [("\t\t\treturn dartAuditDeniedBy(rs, j, dartAuditQualifiedDenials)\n", "\t\t\tif dartAuditDeniedBy(rs, j, dartAuditQualifiedDenials) {\n\t\t\t\treturn true\n\t\t\t}\n")], "용어 꼴이 예외 밖이면 일반 규칙(면제 · 뒤 창)으로 떨어짐"),
    ("e15", A, [('[]string{"강조사항없", "강조사항아님", "강조사항아니"}', '[]string{"강조사항없", "강조사항아님"}')], "선삭제에서 「강조사항 아니…」 빠짐"),
    ("e16", A, [('[]string{"강조사항없", "강조사항아님", "강조사항아니"}', '[]string{"강조사항없", "강조사항아니"}')], "선삭제에서 「강조사항 아님」 빠짐"),
    ("e17", A, [('[]string{"않을수없", "않으면안"}', '[]string{"않을수없"}')], "이중 부정 「않으면 안」 빠짐"),
    ("e18", A, [('[]string{"않을수없", "않으면안"}', '[]string{"않으면안"}')], "이중 부정 「않을 수 없」 빠짐"),
    ("e19", A, [("rest := string(rs[j:min(j+17, len(rs))])", "rest := string(rs[j:min(j+16, len(rs))])")], "용어 바로 뒤 창 17 → 16자(가장 긴 꼴의 「해당없음」 이 잘림)"),
    ("e20", A, [("\trest := string(rs[j:min(j+4, len(rs))])\n", "\trest := string(rs[j:min(j+3, len(rs))])\n")], "꼴 인식 창 4 → 3자(「감사의견」 · 「(별도)」 를 못 봄)"),
    ("e21", A, [("\treturn dartAuditAny(string(rs[lo:j]), dartAuditNegationBefore) || after.negated(rs, nl, i, j)\n", "\treturn after.negated(rs, nl, i, j)\n")], "앞 창 「면제」 를 안 봄"),
    ("e22", A, [("\t\ta.end, a.base, a.pos = end, i, make([]int, end-i)\n", "\t\ta.end, a.base, a.pos = len(rs), i, make([]int, end-i)\n")], "창 캐시의 절 끝을 문서 끝으로 기억(다음 절의 「한정」 이 앞 절 창을 씀)"),
]
src = open(BASE, encoding="utf-8").read()
exec(compile(src, BASE, "exec"), {"__name__": "__main__", "__file__": BASE, "EXTRA": EXTRA})
