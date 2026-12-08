#!/usr/bin/env python3
# a233 W3c-A Manager 독립 변이 — 구현자 목록(w3ca_mutation · w3ca2_mutation · w3ca3_mutation)을 보지 않고 생산 diff(d99cae19d..로트 끝)를 읽어 고른 변이.
# 틀은 로트 브랜치의 공용 하네스(w2c_mutation/mutate.py — 메모리 상한 6G 포함): 사본에서만 변이 · 무변이 대조군 앞뒤 · 앵커 1회 일치 아니면 NOT_APPLIED ·
# 원본 sha256 앞뒤 · 사본 삭제. 끝나지 않는 변이(창 전진 삭제 = 구현자 X01)는 넣지 않음 — 창 전진은 a4(하루 빈틈)로 잼.
# 실행: python3 -I <this> <로트 워크트리 루트> [--dry] [변이 id ...]
import os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv  # argv 를 고치기 전에 읽음(뒤에 읽으면 늘 False — 2026-12-09 실제 실행이 한 번 돎)
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "w3ca_mgr"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-w3camgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-w3camgr-mut-"
O, C, B, L = "opendart.go", "disclosure_cache.go", "assemble_laneb.go", "logicstop.go"
ns["M"] = [
    # --- 전환사채 목록 창 나누기 ---
    ("a1", O, [("\t\tif s.Before(b) {\n\t\t\ts = b\n\t\t}\n", "")], "마지막 창이 bgn 앞으로 넘어감(12개월 밖을 물음)"),
    ("a2", O, [("const dartCBListWindowMonths = 3\n", "const dartCBListWindowMonths = 12\n")], "창 길이를 12개월로 되돌림(서버 3개월 제한 위반)"),
    ("a3", O, [("\tfor !e.Before(b) {\n", "\tfor e.After(b) {\n")], "bgn 하루짜리 마지막 창을 안 물음"),
    ("a4", O, [("\t\te = s.AddDate(0, 0, -1)\n", "\t\te = s.AddDate(0, 0, -2)\n")], "창 사이 하루 빈틈"),
    ("a5", O, [("\t\tif err != nil {\n\t\t\treturn DartCBList{}, err\n\t\t}\n\t\tfor k, v := range part.Filings {", "\t\tif err != nil {\n\t\t\tcontinue\n\t\t}\n\t\tfor k, v := range part.Filings {")], "실패한 창을 건너뛰고 나머지로 목록을 만듦(부분 목록 = 공시 없음)"),
    ("a6", O, [("\t\tfor k, v := range part.Held {\n\t\t\tout.Held[k] = append(out.Held[k], v...)\n\t\t}\n", "")], "창을 합칠 때 애매한 이름(Held)을 버림"),
    ("a7", O, [("\t\t\tout.Filings[k] = append(out.Filings[k], v...)\n", "\t\t\tout.Filings[k] = v\n")], "뒤 창이 앞 창의 같은 종목 발행결정을 덮음"),
    ("a8", O, [("\treturn errors.As(err, &de) && de.Reason == discReasonSchema && de.Detail == dartCBTotalsMoved\n", "\treturn errors.As(err, &de) && de.Reason == discReasonSchema\n")], "다른 schema 실패에도 쪽 캐시를 지움"),
    ("a9", O, [("return get(w[0], w[1], page) })", "_ = w; return get(bgn, end, page) })")], "창은 나눴지만 질의는 12개월 통째"),
    # --- 캐시 고착 풀기 ---
    ("c1", C, [("\tif dartCBListTotalsMoved(err) && !s.backfill {\n", "\tif dartCBListTotalsMoved(err) {\n")], "메우기에서도 원문을 지움"),
    ("c2", C, [("\t\ts.dropCBListWindow(wb, we, day)\n", "\t\t_, _ = wb, we\n")], "총계 바뀜 뒤 캐시를 안 지움(고착 그대로)"),
    ("c3", C, [("strings.Join([]string{discGroupDART, discDocCBList, wb, we}, \"_\") + \"_\"", "strings.Join([]string{discGroupDART, discDocCBList}, \"_\") + \"_\"")], "다른 창의 쪽 캐시까지 지움"),
    ("c4", C, [("strings.HasPrefix(ent.Name(), prefix) && strings.HasSuffix(ent.Name(), \"_d\"+day+\".json\")", "strings.HasPrefix(ent.Name(), prefix)")], "다른 단계 날짜의 쪽 캐시까지 지움"),
    ("c5", C, [("\t\twb, we = b, e\n", "\t\tif wb == \"\" {\n\t\t\twb, we = b, e\n\t\t}\n")], "실패 창이 아니라 첫 창의 캐시를 지움"),
    ("c6", C, [("kind: discDocAudit, parts: []string{corp, strconv.Itoa(year), dartReprtFY}, daily: true}", "kind: discDocAudit, parts: []string{corp, strconv.Itoa(year), dartReprtFY}, daily: false}")], "감사의견 문서를 단계 날짜 이름이 아닌 고정 이름으로"),
    # --- 레인 B 조립: 감사의견 받기 ---
    ("b1", B, [("\tcase a.FilingID != \"\" && !krFiledOnOrBefore(a.FilingID, day):\n\t\tsl.d.missing = append(sl.d.missing, \"audit_filed_after_stage\")\n", "")], "단계 날짜 뒤 접수된 감사의견을 판정에 씀(미래 정보)"),
    ("b2", B, [("\tcase noData:\n\t\tsl.d.missing = append(sl.d.missing, \"audit_report_absent\")\n", "\tcase noData:\n\t\tsl.audit = &LogicStopAudit{Outcome: string(DartAuditPass)}\n")], "사업보고서 없음(013)을 통과로"),
    ("b3", B, [("\t\tw, ok := discMissReason(discDocAudit, err)\n\t\tif !ok {\n\t\t\treturn err\n\t\t}\n", "\t\tw, _ := discMissReason(discDocAudit, err)\n")], "감사의견 일시 실패를 결측으로 삼키고 단계를 씀"),
    ("b4", B, [("ds.dartAudit(ctx, d.corp, d.dpsYear, day)", "ds.dartAudit(ctx, d.corp, d.dpsYear-1, day)")], "한 해 전 사업보고서의 감사의견을 봄"),
    ("b5", B, [("\trec.Audit = sl.audit\n", "")], "감사의견을 기록에 안 남김"),
    ("b6", B, [("Word: v.NonCleanWord, Sentence: v.OpinionSentence, FilingID: v.FilingID}", "Word: v.NonCleanWord, FilingID: v.FilingID}")], "원문 문장을 기록에 안 남김"),
    # --- 논리 손절 ③ ---
    ("l1", L, [("\tcase a.Outcome == string(DartAuditNonClean) && a.FilingID != \"\":\n", "\tcase a.Outcome == string(DartAuditNonClean):\n")], "접수번호 없는 비적정으로 매도"),
    ("l2", L, [("\tcase a == nil:\n\t\tundecided = true\n", "\tcase a == nil:\n")], "감사의견 못 읽음을 「사유 없음」 으로(신규 매수 계속)"),
    ("l3", L, [("\tcase a.Outcome == string(DartAuditUnconfirmed) && a.Reason != \"\":\n\t\tundecided = true\n", "\tcase a.Outcome == string(DartAuditUnconfirmed) && a.Reason != \"\":\n")], "확인 불가를 「사유 없음」 으로"),
    ("l4", L, [("\t\tundecided = true // 사유 없는 확인 불가", "\t\t// 사유 없는 확인 불가")], "모르는 갈래를 「사유 없음」 으로"),
    ("l5", L, [("\tcase a.Outcome == string(DartAuditPass):\n", "\tcase a.Outcome != string(DartAuditNonClean):\n")], "비적정이 아니면 전부 통과(확인 불가 · 모르는 갈래 포함)"),
    ("l6", L, [("\t\tres.Reason, res.FilingID = &reason, in.Audit.FilingID\n", "\t\tres.Reason = &reason\n")], "감사의견 매도 사유에 접수번호가 없음"),
    ("l7", L, [("\tcase best != nil:\n\t\treason := LogicStopConvertibleBond\n\t\tres.Reason, res.FilingID, res.Ratio = &reason, bestID, best.RatString()\n\tcase audit:\n\t\treason := LogicStopAuditNonClean\n\t\tres.Reason, res.FilingID = &reason, in.Audit.FilingID\n",
                "\tcase audit:\n\t\treason := LogicStopAuditNonClean\n\t\tres.Reason, res.FilingID = &reason, in.Audit.FilingID\n\tcase best != nil:\n\t\treason := LogicStopConvertibleBond\n\t\tres.Reason, res.FilingID, res.Ratio = &reason, bestID, best.RatString()\n")], "사유 순서 ② ↔ ③ 뒤집기"),
]
ns["M"] += globals().get("EXTRA", [])
if DRY:
    bad = 0
    for mid, f, pairs, _ in ns["M"]:
        s = open(os.path.join(ns["PKG"], f), encoding="utf-8").read()
        for old, _n in pairs:
            if s.count(old) != 1:
                bad += 1; print(f"NOT_APPLIED {mid}: {s.count(old)} matches: {old[:70]!r}")
    print(f"dry: {len(ns['M'])} mutants, bad {bad}"); sys.exit(1 if bad else 0)
ns["main"]()
