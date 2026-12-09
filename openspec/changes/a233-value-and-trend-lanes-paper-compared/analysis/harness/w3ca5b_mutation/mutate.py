#!/usr/bin/env python3
# a233 W3c-A5b 자기 변이 하네스 — W3c-A5 하네스(../w3ca5_mutation/mutate.py)의 N01~N21 을 그대로 싣고 b1 · b2 변이 B01~B10 을 더함. 같은 틀(W2c 하네스 ../w2c_mutation/mutate.py 를 그대로 씀):
# 사본 tools/a233-w3ca5b-mut-<pid>/ 에서만 변이 · 무변이 대조군 처음과 끝 GREEN · 앵커가 정확히 한 곳이 아니면 NOT_APPLIED ·
# 원본 패키지 sha256 전후 대조 · 한 번에 한 판 · 끝나면 사본 삭제 · 시험은 메모리 상한 6G cgroup(MEMCAP — W2c 하네스에 들어 있음).
# 대상은 W3c-A5 가 바꾼 것(D10 90 — 용어 꼴 예외 넷 · 조사 「을 · 를」 · 예외 뒤 이중 부정 꼬리 · 「아니할수없」 · 창 길이 유도)과 건드리지 말라는 것(「적정」 쪽 예외 · 조사 · 창).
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
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-w3ca5b-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-w3ca5b-mut-"

AU = "opendart_audit.go"
DEN = 'var dartAuditQualifiedDenials = []string{dartAuditTermDenial, "없음", "해당없음", "없습니다", "해당사항없음", "표명하지않", "내지않"}'
PART = 'var dartAuditQualifiedParticles = append(slices.Clone(dartAuditTermParticles), "을", "를")'
DBL = 'var dartAuditDoubleNegation = []string{"않을수없", "않으면안", "아니할수없"}'
TAIL = "\tfor _, d := range dartAuditDoubleNegation {\n\t\tif k := strings.Index(tail, d); k >= 0 && k <= len(string(rs[from:to])) {"
TAILEND = "tail := string(rs[from:min(to+dartAuditLongest(dartAuditDoubleNegation), len(rs))])"
WIN = "dartAuditDeniedBy(rs, j, dartAuditTermWindow, "
CLEAN = "dartAuditDeniedBy(rs, j, dartAuditCleanTermWindow, dartAuditTermParticles, []string{dartAuditTermDenial})"
TERM = "\t\tif strings.HasPrefix(rest, t) {\n\t\t\treturn dartAuditTermDenied(rs, nl, j)\n"


def tail_without(w):
    # 꼬리 검사만 꼴 하나를 뺀 목록으로 — 공유 목록(그 밖 갈래 뒤 창)은 그대로
    keep = ", ".join(f'"{x}"' for x in ["않을수없", "않으면안", "아니할수없"] if x != w)
    return [(TAIL, TAIL.replace("range dartAuditDoubleNegation", "range []string{" + keep + "}"))]


M = [
    ("N01", AU, [(DEN, DEN.replace(', "없습니다"', ""))], "E1 예외 「없습니다」 뺌"),
    ("N02", AU, [(DEN, DEN.replace(', "해당사항없음"', ""))], "E1 예외 「해당사항없음」 뺌"),
    ("N03", AU, [(DEN, DEN.replace(', "표명하지않"', ""))], "E1 예외 「표명하지않」 뺌"),
    ("N04", AU, [(DEN, DEN.replace(', "내지않"', ""))], "E1 예외 「내지않」 뺌"),
    ("N05", AU, [(PART, PART.replace('"을", ', ""))], "E2 조사 「을」 뺌"),
    ("N06", AU, [(PART, PART.replace(', "를"', ""))], "E2 조사 「를」 뺌"),
    ("N07", AU, [(TAIL, TAIL.replace("k >= 0 &&", "false && k >= 0 &&"))], "E3 꼬리 검사 삭제(예외가 맞으면 이중 부정이 이어져도 미발동)"),
    ("N08", AU, tail_without("않을수없"), "E3 꼬리 꼴 「않을수없」 뺌(꼬리 검사만)"),
    ("N09", AU, tail_without("않으면안"), "E3 꼬리 꼴 「않으면안」 뺌(꼬리 검사만)"),
    ("N10", AU, tail_without("아니할수없"), "E3 꼬리 꼴 「아니할수없」 뺌(꼬리 검사만)"),
    ("N11", AU, [(DBL, DBL.replace(', "아니할수없"', ""))], "E4 「아니할수없」 뺌(공유 목록 — 그 밖 갈래 · 꼬리 둘 다)"),
    ("N12", AU, [(CLEAN, CLEAN.replace("[]string{dartAuditTermDenial}", "dartAuditQualifiedDenials"))], "예외 넷(과 없음 · 해당없음)을 「적정」 쪽에도 적용"),
    ("N13", AU, [(CLEAN, CLEAN.replace("dartAuditTermParticles,", "dartAuditQualifiedParticles,"))], "조사 「을 · 를」 을 「적정」 쪽에도"),
    ("N14", AU, [(WIN, "dartAuditDeniedBy(rs, j, dartAuditTermWindow-1, ")], "E5 창 길이 1 줄임(19 → 18)"),
    ("N15", AU, [(TERM, TERM.replace("if strings.HasPrefix", "if false && strings.HasPrefix"))], "용어 꼴 갈래 삭제(한 경로 — 용어 꼴도 그 밖 갈래 규칙을 탐)"),
    ("N16", AU, [(CLEAN, CLEAN.replace("dartAuditCleanTermWindow,", "15,"))], "「적정」 쪽 창을 「적정」 목록 셈(15)으로 줄임 — A4 의 17 보존 확인"),
    # 아래 N17~N21 은 자기 리뷰(시험 전문가)가 「잡는 시험 없음」 으로 예측한 변이 — TestW3ca5ReviewGaps 를 더한 뒤 잼
    ("N17", AU, [(TAIL, TAIL.replace("k <= len(", "k < len("))], "E3 경계 — 예외 끝에서 바로 시작하는 이중 부정을 놓침(<= → <)"),
    ("N18", AU, [(TAIL, TAIL.replace(" && k <= len(string(rs[from:to]))", ""))], "E3 경계 삭제 — 꼬리 어디서든 이중 부정이면 발동"),
    ("N19", AU, [(TAILEND, TAILEND.replace("to+dartAuditLongest(dartAuditDoubleNegation)", "to+3"))], "E3 꼬리 길이 줄임(+5 → +3)"),
    ("N20", AU, [(TAILEND, TAILEND.replace("len(rs))", "j+dartAuditTermWindow, len(rs))"))], "E3 꼬리를 창 끝에서 자름(rs 가 아니라 창에서 읽음)"),
    ("N21", AU, [(CLEAN, CLEAN.replace("dartAuditCleanTermWindow,", "dartAuditTermWindow,"))], "「적정」 쪽 창을 19 로 늘림 — A4 의 17 위쪽 경계"),
]

VN = 'var dartAuditVerbNegation = []string{"아니", "아닙", "없", "않"}'
B1 = "\tif slices.Contains(dartAuditA4Denials, string(rs[from:to])) {"
B2 = "\treturn !slices.Contains(dartAuditVerbDenials, string(rs[from:to])) || !dartAuditVerbNegated(rs, nl, to)\n"
BLOOP = "for k := to; k < len(rs) && !dartAuditClauseStop(rs[k]) && !nl[k]; {"
BEMP = "if n := dartAuditEmphasisAt(rs[k:]); n > 0 && !slices.Contains(nl[k+1:k+n], true) {"
M += [
    ("B01", AU, [(B1, B1.replace("if slices", "if false && slices"))], "b1 되돌림 — 꼬리 검사를 옛 예외 셋에도"),
    ("B02", AU, [(B2, "\treturn true\n")], "b2 삭제"),
    ("B03", AU, [(VN, VN.replace('"아니", ', ""))], "b2 부정어 「아니」 뺌"),
    ("B04", AU, [(VN, VN.replace('"아닙", ', ""))], "b2 부정어 「아닙」 뺌"),
    ("B05", AU, [(VN, VN.replace('"없", ', ""))], "b2 부정어 「없」 뺌"),
    ("B06", AU, [(VN, VN.replace(', "않"', ""))], "b2 부정어 「않」 뺌"),
    ("B07", AU, [(B2, B2.replace("!slices.Contains(dartAuditVerbDenials, string(rs[from:to])) ||", "false ||"))], "b2 를 명사 꼴에도"),
    ("B08", AU, [(BLOOP, BLOOP.replace(" && !dartAuditClauseStop(rs[k])", ""))], "b2 창이 절 경계(마침표 · 닫는 괄호)를 넘음"),
    ("B09", AU, [(BLOOP, BLOOP.replace(" && !nl[k]", ""))], "b2 창이 줄바꿈을 넘음"),
    ("B10", AU, [(BEMP, BEMP.replace("n > 0 &&", "false && n > 0 &&"))], "b2 를 선삭제 앞에서 봄(「강조사항 없음」 을 셈)"),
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
