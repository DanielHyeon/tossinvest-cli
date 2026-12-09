#!/usr/bin/env python3
# a233 W3c-A7 자기 변이 하네스 — 공용 틀(W2c 하네스 ../w2c_mutation/mutate.py)을 그대로 씀(W3c-A6 하네스와 같은 감쌈):
# 사본 tools/a233-w3ca7-mut-<pid>/ 에서만 변이 · 무변이 대조군 처음과 끝 GREEN · 앵커가 정확히 한 곳이 아니면 NOT_APPLIED ·
# 원본 패키지 sha256 전후 대조 · 한 번에 한 판 · 끝나면 사본 삭제 · 시험은 메모리 상한 6G cgroup(MEMCAP — 공용 틀에 들어 있음, 올리지 않음).
# 대상: opendart_audit.go 의 dartAuditIsCurrent · dartAuditCurrentVerdict 와 새 도우미 dartAuditSquash · dartAuditBlankAuditor(D10 99 ① ②).
# 실행: python3 -I <this> <저장소 루트> [변이 id ...] [--dry]
# 실호출 0: 시험은 코드로 만든 입력 · testdata 만 씀.
import os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
HARN = os.path.join(HERE, "..", "w2c_mutation", "mutate.py")
ROOT = os.path.abspath(sys.argv[1])
rest = [a for a in sys.argv[2:] if a != "--dry"]
DRY = "--dry" in sys.argv[2:]
src = open(HARN, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
sys.argv = [HARN, ROOT] + rest
ns = {"__name__": "w3ca7"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-w3ca7-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-w3ca7-mut-"

AU = "opendart_audit.go"
ISC = "\treturn strings.Contains(s, dartAuditCurrentMark) || strings.Contains(s, dartAuditCurrentMarkSplit)\n"
SQ = '\treturn strings.Join(strings.Fields(norm.NFKC.String(s)), "")\n'
BA = '\treturn s == "" || s == "-"\n'
SPLIT = 'const dartAuditCurrentMarkSplit = "(당)기"'
BLANKIF = "\t\t\tif dartAuditBlankAuditor(r.Auditor) {\n"
BLANKINC = "\t\t\t\tblank++ // 빈 칸 — 판정에서 뺌(D10 99 ①)\n"
ELSE = "\t\t\t\tabsent = true // 의견 없음 + 감사인 값 있음은 빈 칸 아님(확인 불가 그대로)\n"
FIN = "\tcase absent || blank == current: // 당기 행이 전부 빈 칸이면 확인 불가(빈 칸만으로 통과 금지)\n"
CUR0 = "\tcase current == 0:\n"
INC = "\t\tcurrent++\n"
ISCUR = "\t\tif !dartAuditIsCurrent(r.Period) {\n"

M = [
    # --- ① 빈 칸 조건 ---
    ("M01", AU, [(BLANKIF, "\t\t\tif true {\n")], "빈 칸 조건에서 의견 쪽만 남김(감사인 무시) → 감사인 이름 · 「해당사항없음」 · 「–」 행이 빈 칸으로 빠짐"),
    ("M02", AU, [(INC, INC + "\t\tif dartAuditBlankAuditor(r.Auditor) {\n\t\t\tblank++\n\t\t\tcontinue\n\t\t}\n")], "빈 칸 조건에서 감사인 쪽만 남김(의견 무시, 분류 전에 건너뜀) → 「부적정의견 + 감사인 -」 이 빠짐"),
    ("M03", AU, [(BA, '\treturn s == ""\n')], "감사인 「-」 를 빈 칸에서 뺌 → 594 회사 모양(의견 없음 + 「-」)"),
    ("M04", AU, [(BA, '\treturn s == "" || s == "-" || s == "해당사항없음"\n')], "감사인 「해당사항없음」 을 빈 칸에 넣음 → 「해당사항없음」 행 확인 불가 고정"),
    ("M05", AU, [(FIN, "\tcase absent:\n")], "전부 빈 칸을 통과로 → 빈 칸만으로 통과 금지 걸쇠"),
    ("M06", AU, [(CUR0, "\tcase current == blank:\n")], "전부 빈 칸을 audit_current_row_absent 로 → 사유 audit_opinion_absent 고정"),
    ("M07", AU, [(BLANKINC, BLANKINC + "\t\t\t\tif !absent && !unknown {\n\t\t\t\t\tv.Outcome = DartAuditPass\n\t\t\t\t\treturn v\n\t\t\t\t}\n")],
     "빈 칸에서 비적정 검사보다 먼저 통과로 return → (빈 칸, 의견거절) · 전부 빈 칸"),
    ("M08", AU, [(BLANKINC, BLANKINC + "\t\t\t\treturn v\n")], "빈 칸에서 바로 return(확인 불가) → (빈 칸, 적정) · (빈 칸, 의견거절)"),
    ("M09", AU, [(ISCUR, "\t\tif r.Opinion == nil && dartAuditBlankAuditor(r.Auditor) {\n\t\t\tblank++\n\t\t}\n" + ISCUR)],
     "빈 칸 세기를 전기 · 전전기 행에도 → 전기 빈 칸이 당기 전부 빈 칸 걸쇠를 풂"),
    ("M10", AU, [(ELSE, "\t\t\t\t_ = absent\n")], "의견 없음 + 감사인 값 있음을 확인 불가로 안 둠 → 감사인 이름 46행 모양"),
    ("M11", AU, [(FIN, "\tcase absent || blank > 0:\n")], "빈 칸이 하나라도 있으면 확인 불가(옛 동작) → 594 회사 모양"),
    ("M12", AU, [(BA, '\treturn strings.Trim(s, "-") == ""\n')], "대시 여러 개(「--」)도 빈 칸 → 「--」 행"),
    # --- ② 당기 표지 ---
    ("M13", AU, [(ISC, "\treturn strings.Contains(s, dartAuditCurrentMarkSplit)\n")], "표지 「(당기)」 를 뺌 → 지금 잡히는 표기 전부"),
    ("M14", AU, [(ISC, "\treturn strings.Contains(s, dartAuditCurrentMark)\n")], "표지 「(당)기」 를 뺌 → 「제57(당)기」 류 다섯"),
    ("M15", AU, [("\ts := dartAuditSquash(period)\n", "\ts := norm.NFKC.String(period)\n")], "기간 이름 공백 제거 뺌(NFKC 만) → 「(당   기)」 · 「제 57 (당) 기」"),
    ("M16", AU, [(SQ, "\treturn norm.NFKC.String(s)\n")], "도우미 공백 제거 뺌(기간 이름 · 감사인 둘 다) → 「(당   기)」 · 감사인 「 - 」"),
    ("M17", AU, [(SQ, "\treturn strings.TrimSpace(norm.NFKC.String(s))\n")], "앞뒤 공백만 지움(안쪽 공백 남김) → 「(당   기)」 · 「제57 (당)기」"),
    ("M18", AU, [(SQ, '\treturn strings.Join(strings.Fields(s), "")\n')], "NFKC 뺌 → 전각 「（당기）」 · 전각 감사인 「－」"),
    ("M19", AU, [(SPLIT, 'const dartAuditCurrentMarkSplit = "당)기"')], "「(당)기」 를 「당)기」 로 → 합성 「제57기(분당)기」"),
    ("M20", AU, [(ISC, "\treturn strings.Contains(s, dartAuditCurrentMark) || strings.Contains(s, dartAuditCurrentMarkSplit) || strings.Contains(s, \"(전)기\")\n")],
     "「(전)기」 를 표지에 더함 → 「제56(전)기」 · 전기 의견거절이 당기로"),
    ("M21", AU, [(ISC, "\treturn strings.Contains(s, \"당기\") || strings.Contains(s, dartAuditCurrentMarkSplit)\n")], "「당기」 낱말 포함으로 넓힘 → 「2025년도(제57기, 당기)」 · 「제57기 당기」"),
    ("M22", AU, [("\ts := dartAuditSquash(auditor)\n", "\ts := norm.NFKC.String(auditor)\n")], "감사인 공백 제거 뺌 → 「 - 」 · 공백뿐 감사인"),
    # --- Manager 변이 생존 둘(m14 · m16) 보강 뒤 같은 치환 ---
    ("M23", AU, [(ISC, "\treturn strings.Contains(s, dartAuditCurrentMark) || strings.HasSuffix(s, dartAuditCurrentMarkSplit)\n")], "「(당)기」 를 끝 일치로 좁힘(Manager m14) → 합성 「제57(당)기\\n(2025년)」 · 「제57(당)기(주1)」"),
    ("M24", AU, [(SPLIT, 'const dartAuditCurrentMarkSplit = "(당)"')], "둘째 표지를 「(당)」 으로 줄임(Manager m16) → 합성 「제57(당)분기」 · 「제57(당)반기」 · 「제57(당)」"),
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
