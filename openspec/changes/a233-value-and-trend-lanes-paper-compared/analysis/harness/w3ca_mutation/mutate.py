#!/usr/bin/env python3
# a233 W3c-A 자기 변이 하네스 — W2c 구현자 하네스(../w2c_mutation/mutate.py)의 틀을 그대로 씀(W3b w3b_mutation 과 같은 방식):
# 사본 tools/a233-w3ca-mut-<pid>/ 에서만 변이 · 무변이 대조군 처음과 끝 GREEN · 앵커가 정확히 한 곳이 아니면 NOT_APPLIED ·
# 원본 패키지 sha256 전후 대조 · 한 번에 한 판 · 끝나면 사본 삭제 · -trimpath 안 씀. 변이 목록과 사본 이름만 바꿈.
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
ns = {"__name__": "w3ca"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-w3ca-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-w3ca-mut-"

OD, DC, AU = "opendart.go", "disclosure_cache.go", "opendart_audit.go"
AB, LS = "assemble_laneb.go", "logicstop.go"
NC = "\tcase a.Outcome == string(DartAuditNonClean) && a.FilingID != \"\":\n"

M = [
    # --- 1. 전환사채 목록 3개월 창(D10 84) ---
    # X01 은 마지막 창(s = bgn 으로 자름)에서 e = bgn 이 되풀이되어 루프가 끝나지 않음 — 시험 바이너리가 메모리 상한에 죽음(KILLED, 2026-12-08 호스트 OOM 두 번의 원인).
    # 무한 루프도 실제 결함 모양이라 남기고, 「하루 겹침」 은 끝나는 X14 로 잼.
    ("X01", OD, [("\t\te = s.AddDate(0, 0, -1)\n", "\t\te = s\n")], "창 겹침: 다음 창 끝 = 이 창 시작(하루 겹침) — 끝나지 않는 꼴(KILLED 기대)"),
    ("X14", OD, [("\t\te = s.AddDate(0, 0, -1)\n", "\t\tif s.Equal(b) {\n\t\t\tbreak\n\t\t}\n\t\te = s\n")], "창 겹침(끝나는 꼴): 다음 창 끝 = 이 창 시작(하루 겹침), bgn 에 닿으면 멈춤"),
    ("X02", OD, [("\t\te = s.AddDate(0, 0, -1)\n", "\t\te = s.AddDate(0, 0, -2)\n")], "창 빈틈: 다음 창 끝 = 이 창 시작 이틀 전(하루 빠짐)"),
    ("X03", OD, [("\t\ts := e.AddDate(0, -months, 0)\n", "\t\ts := e.AddDate(0, -months, -1)\n")], "창 경계 +1일(창이 3개월 + 2일)"),
    ("X04", OD, [("\t\ts := e.AddDate(0, -months, 0)\n", "\t\ts := e.AddDate(0, -months, 1)\n")], "창 경계 −1일(창이 하루 짧음 — 창 수 · 경계 바뀜)"),
    ("X05", OD, [("\t\tif s.Before(b) {\n\t\t\ts = b\n\t\t}\n", "")], "마지막 창을 bgn 에서 안 자름(12개월 밖 질의)"),
    ("X06", OD, [("const dartCBListWindowMonths = 3\n", "const dartCBListWindowMonths = 12\n")], "창 길이 12(한 번 질의로 되돌림)"),
    ("X07", OD, [("\tfor !e.Before(b) {\n", "\tfor e.After(b) {\n")], "창 끝 = bgn 인 하루짜리 마지막 창을 빠뜨림"),
    ("X08", OD, [(" || b.After(e) || months < 1 {", " {")], "창 인자 검사 삭제(bgn > end · months 0)"),
    ("X09", OD, [("\t\tif err != nil {\n\t\t\treturn DartCBList{}, err\n\t\t}\n\t\tfor k, v := range part.Filings {", "\t\tif err != nil {\n\t\t\tcontinue\n\t\t}\n\t\tfor k, v := range part.Filings {")], "실패한 창 하나를 건너뜀(나머지 창으로 목록)"),
    ("X10", OD, [("\t\tfor k, v := range part.Held {\n\t\t\tout.Held[k] = append(out.Held[k], v...)\n\t\t}\n", "")], "창별 애매한 이름 행(Held)을 안 합침"),
    ("X11", OD, [("\t\tbody, err := c.dartJSONBody(ctx, path, dartCBListQuery(wb, we, page))", "\t\tbody, err := c.dartJSONBody(ctx, path, dartCBListQuery(bgn, end, page))")], "클라이언트 직접 읽기가 창 대신 12개월로 물음"),
    ("X12", DC, [("\t\t\traw, err := s.c.dartJSONBody(ctx, \"/api/list.json\", dartCBListQuery(b, e, page))", "\t\t\traw, err := s.c.dartJSONBody(ctx, \"/api/list.json\", dartCBListQuery(bgn, end, page))")], "공시 세션이 창 대신 12개월로 물음"),
    ("X13", OD, [("\t\tpart, err := c.dartCBCollect(func(page int) (DartListPage, error) { return get(w[0], w[1], page) })", "\t\t_ = w\n\t\tpart, err := c.dartCBCollect(func(page int) (DartListPage, error) { return get(bgn, end, page) })")], "창마다 같은 12개월을 물음(중복) — 첫 판은 w 미사용 빌드 실패(하네스 결함), `_ = w` 로 고침"),
    # --- 2. 캐시 고착 ---
    ("K01", DC, [("\tif dartCBListTotalsMoved(err) && !s.backfill {\n", "\tif false {\n")], "총계 바뀜 뒤 캐시 무효화 건너뜀"),
    ("K02", DC, [("\tif dartCBListTotalsMoved(err) && !s.backfill {\n", "\tif dartCBListTotalsMoved(err) {\n")], "메우기에서도 원문을 지움"),
    ("K03", DC, [("\t\twb, we = b, e\n", "")], "실패한 창 이름을 안 잡음(아무것도 안 지움)"),
    ("K04", DC, [("strings.HasSuffix(ent.Name(), \"_d\"+day+\".json\")", "strings.HasSuffix(ent.Name(), \".json\")")], "다른 날짜 쪽 캐시도 지움(날짜 거름 삭제)"),
    ("K05", OD, [("\treturn errors.As(err, &de) && de.Reason == discReasonSchema && de.Detail == dartCBTotalsMoved\n", "\treturn errors.As(err, &de) && de.Reason == discReasonSchema && de.Detail == \"\"\n")], "총계 바뀜 판별이 늘 거짓"),
    # --- 3. 감사의견 LS1 — 판정 ---
    ("A01", LS, [(NC, "\tcase a.Outcome == string(DartAuditNonClean):\n")], "근거 없는 매도: 접수번호 없이도 비적정 사유"),
    ("A02", LS, [(NC, "\tcase (a.Outcome == string(DartAuditNonClean) || a.Outcome == string(DartAuditUnconfirmed)) && a.FilingID != \"\":\n")], "확인 불가를 매도로"),
    ("A03", LS, [("\tcase a.Outcome == string(DartAuditPass):\n", "\tcase a.Outcome == string(DartAuditPass) || a.Outcome == string(DartAuditUnconfirmed):\n")], "확인 불가를 통과(사유 없음 — 매수 허용)로"),
    ("A04", LS, [("\tcase a == nil:\n\t\tundecided = true\n", "\tcase a == nil:\n")], "못 읽은 감사의견을 통과로"),
    ("A05", LS, [("\tdefault:\n\t\tundecided = true // 사유 없는", "\tdefault:\n\t\tif false {\n\t\t\tundecided = true\n\t\t} // 사유 없는")], "모르는 갈래를 통과로"),
    ("A06", LS, [("\t\tres.Reason, res.FilingID = &reason, in.Audit.FilingID\n", "\t\tres.Reason = &reason\n")], "사유에 근거 접수번호를 안 남김"),
    ("A07", LS, [("\tcase best != nil:\n", "\tcase best != nil && !audit:\n")], "③ 이 ② 보다 앞섬(순서)"),
    ("A08", LS, [("\tcase audit:\n\t\treason := LogicStopAuditNonClean\n", "\tcase audit && !undecided:\n\t\treason := LogicStopAuditNonClean\n")], "다른 판정 불가가 확정된 ③ 을 가림"),
    ("A09", LS, [("\t\tvr.missing = append(vr.missing, a.Reason)\n", "")], "확인 불가 사유를 결측에 안 남김"),
    # --- 4. 감사의견 — 조립 · 기록 ---
    ("B01", AB, [("\tcase a.FilingID != \"\" && !krFiledOnOrBefore(a.FilingID, day):\n", "\tcase false:\n")], "단계 날짜 뒤 접수 감사의견(미래 정보)을 씀"),
    ("B02", AB, [("Sentence: v.OpinionSentence, ", "")], "기록에 원문 문장 없음"),
    ("B03", AB, [("FilingID: v.FilingID}", "}")], "기록에 접수번호 없음 → 근거 없음(매도 없음)"),
    ("B04", AB, [("Word: v.NonCleanWord, ", "")], "기록에 걸린 낱말 없음"),
    ("B05", AB, [("\trec.Audit = sl.audit\n", "")], "레인 B 기록에 감사의견을 안 실음"),
    ("B06", AB, [("CBDecisions: sl.cb, Audit: sl.audit})", "CBDecisions: sl.cb, Audit: &LogicStopAudit{Outcome: string(DartAuditPass)}})")], "판정에 감사의견 대신 통과를 넘김"),
    ("B07", AB, [("\ta, noData, err := ds.dartAudit(ctx, d.corp, d.dpsYear, day)\n", "\ta, noData, err := ds.dartAudit(ctx, d.corp, d.dpsYear-1, day)\n")], "감사의견 사업연도를 한 해 앞(최근 사업보고서 아님)"),
    ("B08", AB, [("\t\tw, ok := discMissReason(discDocAudit, err)\n\t\tif !ok {", "\t\tw, ok := discMissReason(discDocAudit, err)\n\t\tif true || !ok {")], "감사의견 문서 하나의 결정적 실패가 단계를 멈춤"),
    ("B09", AB, [("\t\tsl.d.missing = append(sl.d.missing, \"audit_report_absent\")\n", "\t\tsl.audit = &LogicStopAudit{Outcome: string(DartAuditPass)}\n")], "사업보고서 없음(013)을 통과로"),
    # --- 5. 해석기 — 전각 · 확인 불가 원문 문장 · n3 ---
    ("P01", AU, [("\treturn strings.Contains(norm.NFKC.String(period), dartAuditCurrentMark)\n", "\treturn strings.Contains(period, dartAuditCurrentMark)\n")], "당기 표지를 NFKC 없이 찾음(전각 「（당기）」 놓침)"),
    ("P02", AU, [("\t\t\t\tv.OpinionSentence = dartAuditUnknownSentence(*r.Opinion) // 첫 모르는 표기 행만\n", "")], "확인 불가 원문 문장 버림"),
    ("P03", AU, [("\tif i := dartAuditCleanDeniedAt(rs); i >= 0 {\n", "\tif i := dartAuditCleanDeniedAt(rs); false && i >= 0 {\n")], "확인 불가 문장이 부정된 「적정」 대신 첫 문장"),
    ("P04", AU, [("\t\t\tif !unknown {\n\t\t\t\tv.OpinionSentence", "\t\t\tif true {\n\t\t\t\tv.OpinionSentence")], "확인 불가 문장이 첫 행 대신 마지막 행"),
    ("P05", AU, [("if strings.HasPrefix(rest, s) || strings.HasSuffix(before, s) {", "if strings.Contains(rest, s) || strings.HasSuffix(before, s) {")], "S6 n3: 떨어진 범위 표지 「…않습니다(별도)」 도 비적정"),
    # --- 5b. D10 85 — S6 질문 넷 승인 ---
    ("S01", AU, [(" || strings.HasSuffix(before, s) {", " || false && strings.HasSuffix(before, s) {")], "D10 85-1: 앞붙이 「(별도)한정」 을 비적정으로 안 봄 — 첫 판은 before 미사용 빌드 실패(하네스 결함), 사용은 남기고 거짓으로 고침"),
    ("S02", AU, [("\t\t\treturn dartAuditDeniedAfter(rs, j)\n", "\t\t\treturn strings.Contains(string(rs[i:dartAuditAfterEnd(rs, nl, i, j)]), dartAuditTermDenial)\n")], "D10 85-2: 한정 용어 꼴의 「아님」 을 12자 창에서 찾음(바로 뒤 아님)"),
    ("S03", AU, [("\tfor _, p := range dartAuditTermParticles {\n", "\tfor _, p := range []string{} {\n")], "D10 85-2: 조사(이 · 가 …)를 안 건너뜀"),
    ("S04", AU, [("append(slices.Clone(dartAuditQualifiedTerms), dartAuditQualifiedScopes...)", "append(slices.Clone(dartAuditQualifiedTerms), dartAuditQualifiedScopes[:0]...)")], "D10 85-2: 「아님」 앞 범위 표지를 안 건너뜀 — 첫 판은 slices 미사용 빌드 실패(하네스 결함), 빈 조각으로 고침"),
    ("S05", AU, [(" || dartAuditDeniedAfter(rs, i+len(w))) {", ") {")], "D10 85-2: 「적정」 바로 뒤 「아님」 을 안 봄(「적정의견이 아님」 통과)"),
    # S06 앵커는 W3c-A2(D10 86)가 dartAuditAttachedClose 인자에서 nl 을 빼 바뀜 — 같은 손짓을 새 호출에 맞춤(뜻: 「(限定)」 의 닫는 괄호도 경계)
    ("S06", AU, [("\tskip := dartAuditAttachedClose(rs, j, hi)\n", "\tskip := -1\n")], "D10 85-3 → 86: 붙은 「(限定)」 의 닫는 괄호도 경계"),
    ("S07", AU, [("dartAuditClauseStop(rs[k]) && k != skip || nl[k]", "dartAuditClauseStop(rs[k]) && (!unicode.Is(unicode.Pe, rs[k]) || skip < -1) || nl[k]")], "D10 85-3: 닫는 괄호 전부를 경계에서 뺌 — 첫 판은 skip 미사용 빌드 실패(하네스 결함), 늘 거짓인 skip < -1 로 사용 유지"),
    # S08(묶음 안 마침표도 붙은 괄호로 봄) · S10(「한정」 바로 뒤 낫표를 경계로)은 W3c-A2(D10 86)가 그 코드(Ps 묶음 훑기 · Pe 갈래)를 지워 앵커가 없음 — 목록에서 뺌.
    # 뜻이 이어지는 변이는 w3ca2_mutation/mutate.py 의 G01 · G07 · G11(괄호 묶음 일반 넘김 되살림 · Pe 갈래 되살림 · 묶음 안 줄바꿈 넘김).
    ("S09", AU, [("var dartAuditCleanNegation = []string{\"아니\", \"거절\", \"표명할수없\"}", "var dartAuditCleanNegation = []string{\"아니\", \"거절\"}")], "D10 85-4: 「표명할 수 없」 을 통과로"),
    ("S11", AU, [("var dartAuditCleanNegation = []string{\"아니\", \"거절\", \"표명할수없\"}", "var dartAuditCleanNegation = []string{\"아니\", \"거절\", \"표명할수없\", \"아님\"}")], "D10 85-2: 「적정」 12자 창에 「아님」 되살림"),
    ("P06", AU, [("\twEnd = min(wEnd, len(raw))\n", "")], "자기 리뷰: NFKC 로 늘어난 글자 끝이 원문 끝을 넘음(패닉)"),
    # --- 6. W3b 생존 w10 ---
    ("w10", AB, [("\t\t\tif sl.held && up.Sign() <= 0 {\n", "\t\t\tif up.Sign() <= 0 {\n")], "신규 후보에도 상승여력 0 이하 표지(W3b 생존)"),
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
