#!/usr/bin/env python3
# a233 W3c-A7 Manager 독립 변이 — 생산 diff(opendart_audit.go, ac016b8dd..67aa6e409)를 읽어 구현자 목록(M01~M22)과 다른 축을 고름.
# 틀은 공용 하네스(w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 · 앵커 1회 일치 아니면 NOT_APPLIED · 원본 sha256 불변.
# 실행: python3 -I <this> <로트 워크트리 루트> [--dry] [변이 id ...]
import os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "w3ca7_mgr"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-w3ca7mgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-w3ca7mgr-mut-"
A = "opendart_audit.go"
FIN = "\tcase absent || blank == current: "
BLK = '\treturn s == "" || s == "-"\n'
IFB = "\t\t\tif dartAuditBlankAuditor(r.Auditor) {\n"
CUR = "\treturn strings.Contains(s, dartAuditCurrentMark) || strings.Contains(s, dartAuditCurrentMarkSplit)\n"
SQ = '\treturn strings.Join(strings.Fields(norm.NFKC.String(s)), "")\n'
M = [
    ("m1", A, [(FIN, "\tcase absent || blank == len(a.Rows): ")], "전부 빈 칸을 당기 행 수가 아니라 전체 행 수와 견줌(전기 행이 있으면 빈 칸만으로 통과)"),
    ("m2", A, [(FIN, "\tcase absent || blank*2 >= current: ")], "당기 행의 절반이 빈 칸이면 확인 불가(옛 동작에 가까움)"),
    ("m3", A, [("\tcase unknown:\n", "\tcase unknown && blank == 0:\n")], "빈 칸이 섞이면 모르는 표기를 못 본 척함((모르는 표기, 빈 칸) → 통과)"),
    ("m4", A, [(BLK, '\treturn s == "" || strings.HasPrefix(s, "-")\n')], "감사인이 「-」 로 시작하기만 하면 빈 칸"),
    ("m5", A, [(BLK, "\treturn utf8.RuneCountInString(s) <= 1\n")], "감사인이 한 글자면 무엇이든 빈 칸(다른 대시 포함)"),
    ("m6", A, [(BLK, '\treturn s == "-"\n')], "감사인 빈 값은 빈 칸 아님"),
    ("m8", A, [(IFB, "\t\t\tif r.Opinion == nil && dartAuditBlankAuditor(r.Auditor) {\n")], "의견 키가 없을 때만 빈 칸(공백뿐 의견은 빈 칸 아님)"),
    ("m9", A, [("\t\tcase reason == dartAuditOpinionUnknown:\n", "\t\tcase reason == dartAuditOpinionUnknown && dartAuditBlankAuditor(r.Auditor):\n\t\t\tblank++\n\t\tcase reason == dartAuditOpinionUnknown:\n")], "모르는 표기 + 감사인 「-」 도 빈 칸으로 뺌"),
    ("m10", A, [("\t\tcase out == DartAuditNonClean:\n", "\t\tcase out == DartAuditPass && dartAuditBlankAuditor(r.Auditor):\n\t\t\tblank++\n\t\tcase out == DartAuditNonClean:\n")], "적정 + 감사인 「-」 도 빈 칸으로 뺌(실제 3행 모양)"),
    ("m11", A, [(CUR, CUR.replace(" || ", " && "))], "두 표지가 다 있어야 당기"),
    ("m12", A, [(SQ, '\treturn strings.ReplaceAll(norm.NFKC.String(s), " ", "")\n')], "띄어쓰기만 지움(줄바꿈 · 탭은 남김)"),
    ("m14", A, [(CUR, CUR.replace("strings.Contains(s, dartAuditCurrentMarkSplit)", "strings.HasSuffix(s, dartAuditCurrentMarkSplit)"))], "「(당)기」 가 끝에 있을 때만 당기"),
    ("m15", A, [(CUR, CUR.replace("strings.Contains(s, dartAuditCurrentMark)", "strings.HasSuffix(s, dartAuditCurrentMark)"))], "「(당기)」 가 끝에 있을 때만 당기"),
    ("m16", A, [('const dartAuditCurrentMarkSplit = "(당)기"', 'const dartAuditCurrentMarkSplit = "(당)"')], "둘째 표지를 「(당)」 으로 넓힘(「(당)분기」 도 당기)"),
]
ns["M"] = M
if DRY:
    bad = 0
    for mid, f, reps, _ in M:
        s = open(os.path.join(ROOT, "tools/a233-lane-paper-compare", f), encoding="utf-8").read()
        for a, b in reps:
            if s.count(a) != 1 or a == b:
                bad += 1
                print("ANCHOR", mid, s.count(a), repr(a[:70]))
    print("dry: 변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
ns["main"]()
