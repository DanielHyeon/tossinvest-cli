#!/usr/bin/env python3
# a233 L1(레인 A 논리 손절, 로트 55ec67425) Manager 독립 변이 — 구현자 목록(H · N · T · A · K · U · P · V 43개)을 보기 전에 생산 코드만 읽고 고른 꼴.
# 중점: 「안 팔아야 할 것을 파는」 길(s3 · g3) · 판정 불가를 「사유 없음」 으로 흘리는 길(g1 · a1 · a2) · 시장 · 계좌 경계(a8 · a9) · 가격 매도 보존(g5).
#   g1 표지가 켜졌는데 그 종목 줄이 없으면 판정 불가가 아니라 「사유 없음」(역배열 추가 매수가 계속 섬)
#   g2 「사유 없음("")」 을 판정 불가로 취급(판정이 돌아와도 추가 매수가 계속 멈춤)
#   g3 사유 있는 보유의 정리를 일봉이 있을 때만(일봉 유무보다 앞이라는 자리를 뒤로)
#   g5 판정 불가면 60일선 이탈 절반 매도도 멈춤(가격 매도는 그대로여야 함)
#   g6 신규 후보의 사유 글자 둘을 맞바꿈(사유 → logical_unjudgeable, 판정 불가 → logic_stop)
#   a1 KR 전환사채 확인 여부를 늘 「확인함」 으로(목록 · 상세 실패가 「사유 없음」 으로 흐름)
#   a2 KR 감사의견을 못 읽으면 통과로 채움
#   a3 기록의 held 표지를 늘 false 로(리포트의 (가) · (나) 가 보유 종목을 셈)
#   a5 US 최신 보고서를 가장 이른 보고서로 고름
#   a8 후보군 밖 계좌 A 보유를 KR 단계에만 붙임(US 보유는 줄이 없어 영영 판정 불가)
#   a9 laneAHeld 가 계좌를 가리지 않음(레인 B 계좌 보유도 레인 A 줄로)
#   s3 종목 문서를 받을 때 자리 번호를 후보 번호로 잘못 씀(다른 종목의 판정이 이 종목 줄에 실림 — 틀린 종목을 팔 수 있음)
# 틀은 공용 하네스(w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 · 앵커 1회 일치 아니면 NOT_APPLIED · 원본 sha256 불변.
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]
import os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "l1_mgr"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-l1mgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-l1mgr-mut-"
LA, LL, AL, SO = "lanea.go", "lanea_logic.go", "assemble_lanea_logic.go", "supply_official.go"
M = [
    ("g1", LL, [("\t\treturn *cand.LogicStop, false\n\t}\n\treturn \"\", true\n}", "\t\treturn *cand.LogicStop, false\n\t}\n\treturn \"\", false\n}")],
     "표지 켜짐 · 그 종목 줄 없음을 「사유 없음」 으로(추가 매수 계속)"),
    ("g2", LL, [("\t\treturn *cand.LogicStop, false\n", "\t\treturn *cand.LogicStop, *cand.LogicStop == \"\"\n")],
     "「사유 없음」 을 판정 불가로(판정이 돌아와도 추가 매수 멈춤)"),
    ("g3", LA, [("\t\tif stop != \"\" {\n\t\t\tmergeSell(", "\t\tif _, w := c.seriesAt(p.Symbol); stop != \"\" && w == \"\" {\n\t\t\tmergeSell(")],
     "사유 있는 보유의 정리를 일봉이 있을 때만"),
    ("g5", LA, [("\t\tcase err60 == nil && errV == nil && down60 && surge:", "\t\tcase err60 == nil && errV == nil && down60 && surge && !unjudged:")],
     "판정 불가면 60일선 이탈 절반 매도도 멈춤"),
    ("g6", LA, [("\t\t\treturn ReasonLogicalUnjudgeable // 판정 불가", "\t\t\treturn \"logic_stop\" // 판정 불가"),
                ("\t\t\treturn \"logic_stop\" // 사유 있음", "\t\t\treturn ReasonLogicalUnjudgeable // 사유 있음")],
     "신규 후보의 사유 글자 둘을 맞바꿈"),
    ("a1", AL, [("\t\tCBChecked: sl.cbOK, CBDecisions: sl.cb, Audit: sl.audit})", "\t\tCBChecked: true, CBDecisions: sl.cb, Audit: sl.audit})")],
     "KR 전환사채 확인 여부를 늘 확인함으로"),
    ("a2", AL, [("\tls, err := LogicStopDecide(LogicStopInput{LatestFiscalYear: sl.d.p.latestY,",
                 "\tif sl.audit == nil {\n\t\tsl.audit = &LogicStopAudit{Outcome: string(DartAuditPass)}\n\t}\n\tls, err := LogicStopDecide(LogicStopInput{LatestFiscalYear: sl.d.p.latestY,")],
     "KR 감사의견을 못 읽으면 통과로 채움"),
    ("a3", AL, [("\t\tr.Symbol, r.Held = cand.Symbol, slices.Contains(heldA, cand.Symbol)", "\t\tr.Symbol, r.Held = cand.Symbol, false")],
     "기록의 held 표지를 늘 false 로"),
    ("a5", AL, [("\tlast := ef.Reports[len(ef.Reports)-1].Report", "\tlast := ef.Reports[0].Report")],
     "US 최신 보고서를 가장 이른 보고서로"),
    ("a8", SO, [("\tfor _, sym := range heldA {\n\t\tif !slices.ContainsFunc(in.Day.CandidatesA,", "\tfor _, sym := range heldA {\n\t\tif s.m == MarketKR && !slices.ContainsFunc(in.Day.CandidatesA,")],
     "후보군 밖 계좌 A 보유를 KR 단계에만 붙임"),
    ("a9", LL, [("\t\tif a.ID != AccountA {\n\t\t\tcontinue\n\t\t}\n\t\tfor _, p := range a.Positions {\n\t\t\tif p.Market == m {\n\t\t\t\tout = append(out, p.Symbol)",
                 "\t\tfor _, p := range a.Positions {\n\t\t\tif p.Market == m {\n\t\t\t\tout = append(out, p.Symbol)")],
     "laneAHeld 가 계좌를 가리지 않음"),
    ("s3", AL, [("\t\t\tsym := in.Day.CandidatesA[judge[k]].Symbol\n", "\t\t\tsym := in.Day.CandidatesA[k].Symbol\n")],
     "종목 문서를 받을 때 자리 번호를 후보 번호로 잘못 씀(다른 종목의 판정이 실림)"),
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
