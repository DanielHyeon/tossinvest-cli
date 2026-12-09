#!/usr/bin/env python3
# a233 W3c-A5c 자기 변이 하네스 — W3c-A5b 하네스(../w3ca5b_mutation/mutate.py)에서 지운 코드에 걸린 변이를 빼고 끝 꼴 규칙 변이 C01~C15 를 더함. 같은 틀(W2c 하네스 ../w2c_mutation/mutate.py 를 그대로 씀):
# 사본 tools/a233-w3ca5c-mut-<pid>/ 에서만 변이 · 무변이 대조군 처음과 끝 GREEN · 앵커가 정확히 한 곳이 아니면 NOT_APPLIED ·
# 원본 패키지 sha256 전후 대조 · 한 번에 한 판 · 끝나면 사본 삭제 · 시험은 메모리 상한 6G cgroup(MEMCAP — W2c 하네스에 들어 있음).
# 뺀 변이(Manager A5c 가 그 코드를 지움 — 앵커가 없어 적용 불가, 같은 뜻은 끝 꼴 변이가 대신 잼):
#   N07~N10 · N17~N20(E3 꼬리 검사 — tail · dartAuditDoubleNegation 반복문 삭제), B02~B10(b2 — dartAuditVerbNegated · dartAuditVerbNegation 삭제).
#   B01(b1 되돌림)은 C14(옛 셋에도 끝 규칙)로 다시 씀. N11(E4 — 공유 목록, 그 밖 갈래)은 남김.
# 실행: python3 -I <this> <저장소 루트> [변이 id ...] [--dry]
# 실호출 0: 시험은 testdata · 코드로 만든 입력 · 가짜 전송 · 가짜 시계만 씀.
import os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
HARN = os.path.join(HERE, "..", "w2c_mutation", "mutate.py")
ROOT = os.path.abspath(sys.argv[1])
rest = [a for a in sys.argv[2:] if a != "--dry"]
DRY = "--dry" in sys.argv[2:]
src = open(HARN, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
sys.argv = [HARN, ROOT] + rest
ns = {"__name__": "w3ca5"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-w3ca5c-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-w3ca5c-mut-"

AU = "opendart_audit.go"
DEN = 'var dartAuditQualifiedDenials = []string{dartAuditTermDenial, "없음", "해당없음", "없습니다", "해당사항없음", "표명하지않", "내지않"}'
PART = 'var dartAuditQualifiedParticles = append(slices.Clone(dartAuditTermParticles), "을", "를")'
DBL = 'var dartAuditDoubleNegation = []string{"않을수없", "않으면안", "아니할수없"}'
WIN = "dartAuditDeniedBy(rs, j, dartAuditTermWindow, "
CLEAN = "dartAuditDeniedBy(rs, j, dartAuditCleanTermWindow, dartAuditTermParticles, []string{dartAuditTermDenial})"
TERM = "\t\tif strings.HasPrefix(rest, t) {\n\t\t\treturn dartAuditTermDenied(rs, nl, j)\n"



M = [
    ("N01", AU, [(DEN, DEN.replace(', "없습니다"', ""))], "E1 예외 「없습니다」 뺌"),
    ("N02", AU, [(DEN, DEN.replace(', "해당사항없음"', ""))], "E1 예외 「해당사항없음」 뺌"),
    ("N03", AU, [(DEN, DEN.replace(', "표명하지않"', ""))], "E1 예외 「표명하지않」 뺌"),
    ("N04", AU, [(DEN, DEN.replace(', "내지않"', ""))], "E1 예외 「내지않」 뺌"),
    ("N05", AU, [(PART, PART.replace('"을", ', ""))], "E2 조사 「을」 뺌"),
    ("N06", AU, [(PART, PART.replace(', "를"', ""))], "E2 조사 「를」 뺌"),
    ("N11", AU, [(DBL, DBL.replace(', "아니할수없"', ""))], "E4 「아니할수없」 뺌(공유 목록 — 그 밖 갈래 · 꼬리 둘 다)"),
    ("N12", AU, [(CLEAN, CLEAN.replace("[]string{dartAuditTermDenial}", "dartAuditQualifiedDenials"))], "예외 넷(과 없음 · 해당없음)을 「적정」 쪽에도 적용"),
    ("N13", AU, [(CLEAN, CLEAN.replace("dartAuditTermParticles,", "dartAuditQualifiedParticles,"))], "조사 「을 · 를」 을 「적정」 쪽에도"),
    ("N14", AU, [(WIN, "dartAuditDeniedBy(rs, j, dartAuditTermWindow-1, ")], "E5 창 길이 1 줄임(19 → 18)"),
    ("N15", AU, [(TERM, TERM.replace("if strings.HasPrefix", "if false && strings.HasPrefix"))], "용어 꼴 갈래 삭제(한 경로 — 용어 꼴도 그 밖 갈래 규칙을 탐)"),
    ("N16", AU, [(CLEAN, CLEAN.replace("dartAuditCleanTermWindow,", "15,"))], "「적정」 쪽 창을 「적정」 목록 셈(15)으로 줄임 — A4 의 17 보존 확인"),
    ("N21", AU, [(CLEAN, CLEAN.replace("dartAuditCleanTermWindow,", "dartAuditTermWindow,"))], "「적정」 쪽 창을 19 로 늘림 — A4 의 17 위쪽 경계"),
]

VE = 'var dartAuditVerbEnds = []string{"", "음", "았음", "았습니다", "습니다", "는다", "았다"}'
NE = '\tends := []string{""}\n'
END = "(k == len(rs) || nl[k] || !unicode.IsLetter(rs[k]))"
OLD = "\tif slices.Contains(dartAuditA4Denials, d) {"


def ve_without(e):
    return [(VE, VE.replace(f'"{e}", ' if e != "았다" else ', "았다"', "", 1))]


M += [
    ("C01", AU, ve_without(""), "동사 끝 꼴 「」(빈 글자열 — 「…않」 바로 뒤가 끝) 뺌"),
    ("C02", AU, ve_without("음"), "동사 끝 꼴 「음」 뺌"),
    ("C03", AU, ve_without("았음"), "동사 끝 꼴 「았음」 뺌"),
    ("C04", AU, ve_without("았습니다"), "동사 끝 꼴 「았습니다」 뺌"),
    ("C05", AU, ve_without("습니다"), "동사 끝 꼴 「습니다」 뺌"),
    ("C06", AU, ve_without("는다"), "동사 끝 꼴 「는다」 뺌"),
    ("C07", AU, ve_without("았다"), "동사 끝 꼴 「았다」 뺌"),
    ("C08", AU, [(NE, '\tends := []string{}\n')], "명사 꼴 끝 꼴 「」 뺌(명사 꼴은 늘 발동)"),
    ("C09", AU, [(NE, "\tends := dartAuditVerbEnds\n")], "명사 꼴에 동사 끝 꼴 허용"),
    ("C10", AU, [(END, "(k < len(rs) && (nl[k] || !unicode.IsLetter(rs[k])))")], "「끝」 조건 글 끝 삭제(글 끝은 끝 아님)"),
    ("C11", AU, [(END, END.replace("nl[k] || ", ""))], "「끝」 조건 줄바꿈 삭제"),
    ("C12", AU, [(END, END.replace(" || !unicode.IsLetter(rs[k])", ""))], "「끝」 조건 글자 아님 삭제"),
    ("C13", AU, [(END, END.replace("!unicode.IsLetter(rs[k])", "true"))], "!IsLetter 를 항상 참으로(무엇이 이어져도 끝)"),
    ("C14", AU, [(OLD, OLD.replace("if slices", "if false && slices"))], "옛 셋(아님 · 없음 · 해당없음)에도 끝 규칙 적용"),
    ("C15", AU, [(NE, "\treturn true\n" + NE)], "끝 꼴 없이 예외만 맞으면 참(A5 로 되돌림)"),
]

# Manager 독립 변이(A5c 검증) 중 살아남은 넷 — 변이 문자열은 Manager 지시 그대로, 잡는 시험 TestW3ca5cManagerSurvivors 를 더한 뒤 잼
A4D = 'var dartAuditA4Denials = []string{dartAuditTermDenial, "없음", "해당없음"}'
M += [
    ("m8", AU, [(A4D, 'var dartAuditA4Denials = []string{dartAuditTermDenial, "없음"}')], "Manager m8 — 옛 셋에서 「해당없음」 뺌(끝 꼴 규칙을 탐)"),
    ("m9", AU, [(A4D, 'var dartAuditA4Denials = []string{dartAuditTermDenial, "해당없음"}')], "Manager m9 — 옛 셋에서 「없음」 뺌(끝 꼴 규칙을 탐)"),
    ("m15", AU, [("!unicode.IsLetter(rs[k])", "!unicode.Is(unicode.Hangul, rs[k])")], "Manager m15 — 글자 아님 → 한글 아님(영문자 · 한자가 이어져도 끝)"),
    ("m16", AU, [('append(slices.Clone(dartAuditTermParticles), "을", "를")', 'append(slices.Clone(dartAuditTermParticles), "을", "를", "에")')], "Manager m16 — 목록 밖 조사 「에」 더함"),
]

ns["M"] = M

if DRY:
    bad = 0
    for mid, f, pairs, _ in M:
        s = open(os.path.join(ns["PKG"], f), encoding="utf-8").read()
        for old, _new in pairs:
            n = s.count(old)
            if n != 1:
                bad += 1
                print(f"NOT_APPLIED {mid}: {n} matches in {f}: {old[:70]!r}")
    print(f"dry: {len(M)} mutants, bad {bad}")
    sys.exit(1 if bad else 0)

ns["main"]()
