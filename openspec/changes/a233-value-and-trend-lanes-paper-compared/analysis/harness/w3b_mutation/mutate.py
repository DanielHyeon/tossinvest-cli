#!/usr/bin/env python3
# a233 W3b 자기 변이 하네스 — W2c 구현자 하네스(../w2c_mutation/mutate.py)의 틀을 그대로 씀(V2 v2_mutation 과 같은 방식):
# 사본 tools/a233-w3b-mut-<pid>/ 에서만 변이 · 무변이 대조군 처음과 끝 GREEN · 앵커가 정확히 한 곳이 아니면 NOT_APPLIED ·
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
ns = {"__name__": "w3b"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-w3b-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-w3b-mut-"

AB, LS, SO = "assemble_laneb.go", "logicstop.go", "supply_official.go"
FF, AC, LA, LB = "finfilter.go", "account.go", "lanea.go", "laneb.go"
# V2 생존 k6a · k6b 의 앵커(v2_mutation/manager_mutate.py 와 같음)
GATE = "\t\tif why != \"\" {\n\t\t\tlog.event(a, m, sig.Symbol, EventNotHeld, why, \"\")\n\t\t\tcontinue\n\t\t}\n\t\tif newCount == newBuysPerDay {"
GATE_M = GATE.replace("\t\t\tcontinue\n", "\t\t\tnewCount++\n\t\t\tcontinue\n", 1)
POS = "\t\tfor _, p := range a.Positions {\n\t\t\tif p.Market == m {\n\t\t\t\tout = append(out, p.Symbol)\n\t\t\t}\n\t\t}\n"

M = [
    # --- 보유 예외(D10 75) · 가격 선판정(D10 50) ---
    ("W01", AB, [("\t\tcase slices.Contains(heldB, cand.Symbol):", "\t\tcase false && slices.Contains(heldB, cand.Symbol):")], "보유 예외 삭제(가격 탈락 보유 종목 공시 0)"),
    ("W02", AB, [("\t\tcase laneBPriceScreen(c, cand.Symbol) == \"\":", "\t\tcase true:")], "가격 선판정 호출 삭제 = 신규 후보에도 예외 적용"),
    ("W03", AB, [("\t\tif a.ID != AccountB && a.ID != AccountBNoAvg {", "\t\tif a.ID != AccountB && a.ID != AccountBNoAvg && a.ID != AccountA {")], "보유 집합에 계좌 A 포함"),
    ("W04", AB, [(POS, POS + "\t\tfor _, o := range a.Orders {\n\t\t\tif o.Market == m {\n\t\t\t\tout = append(out, o.Symbol)\n\t\t\t}\n\t\t}\n")], "보유 집합에 대기 주문 포함"),
    ("W05", SO, [("s.signals(&in, day, held, laneBHeld(prev, s.m))", "s.signals(&in, day, held, held)")], "공급자가 heldSymbols(세 계좌 · 대기 주문)를 보유 예외로 넘김"),
    ("W06", SO, [("\t\t\tif !slices.ContainsFunc(in.Day.CandidatesB, func(c CandidateB) bool { return c.Symbol == sym }) {",
                  "\t\t\tif false && !slices.ContainsFunc(in.Day.CandidatesB, func(c CandidateB) bool { return c.Symbol == sym }) {")], "후보군 밖 보유 종목을 CandidatesB 에 안 붙임"),
    ("W07", SO, [("\t\ts.ds.held, s.ds.heldB = held, heldB\n", "\t\ts.ds.held = held\n")], "공급자가 세션에 heldB 를 안 넘김"),
    # --- 실패 격리 · 한도 · 메우기 ---
    ("W08", AB, [("\t\tw, ok := discMissReason(discDocShares, err)\n\t\tif !ok {", "\t\tw, ok := discMissReason(discDocShares, err)\n\t\tif true || !ok {")], "주식 총수 문서 하나의 결정적 실패가 단계를 멈춤"),
    ("W09", AB, [("\t\tw, ok := discMissReason(discDocCvbd, err)\n\t\tif !ok {", "\t\tw, ok := discMissReason(discDocCvbd, err)\n\t\tif true || !ok {")], "발행결정 상세 하나의 결정적 실패가 단계를 멈춤"),
    ("W10", AB, [("\t\t\t\tpeers = append(peers, p)\n", "\t\t\t\tif !p.QueryFailed {\n\t\t\t\t\tpeers = append(peers, p)\n\t\t\t\t}\n")], "실패한 비교 기업을 목록에서 뺌"),
    ("W11", AB, [("\tfailed.IndustryCode = co.IndustryCode\n", "")], "업종을 안 뒤 재무만 실패한 비교 기업의 업종 코드를 버림"),
    ("W12", AB, [("\thard := func(err error) bool { return !discLimit(err) && discTransient(err) }", "\thard := func(err error) bool { return false }")], "비교 기업 일시 실패(5xx)를 QueryFailed 로 삼킴"),
    ("W13", AB, [("\t\theldB = ds.heldB\n", "\t\theldB = ds.heldB\n\t\tds.backfill = false\n")], "메우기 단계에서 실호출"),
    ("W14", AB, [("ok && discBackfillMiss(w) {", "false && ok && discBackfillMiss(w) {")], "메우기 원문 없음(시장 문서)이 단계를 멈춤"),
    ("W15", AB, [("\t\t\t\t\tif !discLimit(err) {\n", "\t\t\t\t\tif true {\n")], "한도가 refresh_deferred 대신 단계 오류"),
    ("W16", AB, [("load(heldIdx, &calls.Held)", "load(heldIdx, &calls.Candidates)")], "보유분 호출을 후보분으로 셈(나눔 삭제)"),
    ("W17", AB, [("\t\tcalls.Peers = dartCalls() - n\n", "\t\tcalls.Candidates += dartCalls() - n\n")], "비교 기업 호출을 후보분으로 셈"),
    ("W18", AB, [("\t\tvar peers []FinPeer\n", "\t\tpeers := []FinPeer{}\n")], "후보군 기록이 없어도 빈 비교 집합으로 필터를 돌림(적용 불가 통과)"),
    # --- KR 일봉 520 / 3 ---
    ("D01", SO, [("\tsupplyKRDailyWant  = 520\n", "\tsupplyKRDailyWant  = 250\n")], "KR 신호 단계 일봉 520 → 250"),
    ("D02", SO, [("\tsupplyKRDailyPages = 3\n", "\tsupplyKRDailyPages = 2\n")], "KR 신호 단계 쪽 상한 3 → 2"),
    ("D03", SO, [("\t\twant, pages = supplyKRDailyWant, supplyKRDailyPages\n", "\t\twant, pages = supplyDailyWant, supplyDailyPages\n")], "KR 신호 단계가 기본 250/2 를 씀"),
    ("D04", SO, [("\treturn s.daily(day, held, in.Day.Daily, supplyDailyWant, supplyDailyPages)\n", "\treturn s.daily(day, held, in.Day.Daily, supplyKRDailyWant, supplyKRDailyPages)\n")], "체결 단계도 520/3"),
    # --- 논리 손절 v6 ① ---
    ("L01", LS, [("\t\tcase prior.Sign() > 0:\n", "\t\tcase true:\n")], "① 직전 4분기 합을 안 봄(계속 적자도 사유 — 상태를 잡음)"),
    ("L02", LS, [("\t\tcase prior.Sign() > 0:\n", "\t\tcase prior.Sign() >= 0:\n")], "① 직전 합 0 도 흑자로 봄"),
    ("L03", LS, [("\tcase cur.Sign() < 0:\n", "\tcase cur.Sign() <= 0:\n")], "① 최근 분기 0 을 적자로 봄"),
    ("L04", LS, [("\tcase cur == nil:\n\t\tundecided = true\n", "\tcase cur == nil:\n\t\tundecided = true\n\tcase cur.Sign() >= 0:\n\t\tif p, _ := vr.ttm(y, q, valItemOperating); p == nil {\n\t\t\tundecided = true\n\t\t}\n")],
     "① 최근 분기 흑자여도 옛 보고서를 읽어 결측이면 판정 불가(짧게 끊기 삭제)"),
    ("L05", LS, [("\t\tpy, pq := y, q-1\n", "\t\tpy, pq := y, q\n")], "① 직전 4분기 창이 최신 분기를 포함"),
    ("L06", LS, [("\t\tcase prior == nil:\n\t\t\tundecided = true\n", "\t\tcase prior == nil:\n")], "① 직전 합 결측을 사유 없음으로"),
    ("L07", LS, [("\t\t\tif latest >= 0 && in.Reports[latest].FilingID != \"\" {", "\t\t\tif latest >= 0 {")], "① 근거 접수번호 없이도 사유"),
    ("L08", LS, [("\tcase turn:\n", "\tcase turn && best == nil:\n")], "② 가 ① 보다 앞섬"),
    ("L09", LS, [("\t\tpy, pq := y, q-1\n\t\tif pq == 0 {\n\t\t\tpy, pq = y-1, 4\n\t\t}\n", "\t\tpy, pq := y, q-1\n")], "① 해 넘김(최신 1분기 → 전년 4분기) 삭제"),
    # --- 논리 손절 v6 ② ---
    ("C01", LS, [("r.Cmp(logicStopCBRatioMin) >= 0", "r.Cmp(logicStopCBRatioMin) > 0")], "② 30% 경계를 넘을 때만(정확히 30% 놓침)"),
    ("C02", LS, [("big.NewRat(3, 10)", "big.NewRat(29, 100)")], "② 문턱 30% → 29%"),
    ("C03", LS, [("\tvar best *big.Rat\n", "\tvar best *big.Rat\n\tacc := new(big.Rat)\n"),
                 ("\t\t\t\trec.Ratio = r.RatString()\n", "\t\t\t\trec.Ratio = r.RatString()\n\t\t\t\tacc.Add(acc, r)\n\t\t\t\tr = new(big.Rat).Set(acc)\n")], "② 건별 대신 합산"),
    ("C04", LS, [("\t\t\tif r == nil {\n\t\t\t\tundecided = true\n", "\t\t\tif r == nil {\n")], "② 비율 미상 건을 무시(판정 불가 대신 사유 없음)"),
    ("C05", LS, [("\tif !in.CBChecked {\n\t\tundecided = true\n", "\tif !in.CBChecked {\n")], "② 확인 못 한 CB 를 「없음」으로"),
    ("C06", AB, [("\tif listed && (noData || len(sl.cb) == 0) {", "\tif false {")], "목록엔 있는데 상세가 비면 「없음」으로(cvbd_unmatched 삭제)"),
    ("C07", AB, [("\tif !listed && len(cb.Held[sym]) == 0 {", "\tif false {")], "목록에 없는 종목도 상세 조회(호출 증가)"),
    ("C08", AB, [("\tif !listed && len(cb.Held[sym]) == 0 {", "\tif !listed {")], "애매한 이름 행 종목은 상세를 안 받고 「없음」"),
    ("C09", AB, [("\t\tif krFiledOnOrBefore(x.FilingID, day) {", "\t\tif true {")], "단계 날짜 뒤 접수된 발행결정(미래 정보)을 씀"),
    # --- ③ 삭제 · 기록만 ---
    ("U01", AB, [("\t\tcand.LogicStop, rec.LogicStopFiling, rec.LogicStopRatio, rec.CB = ls.Reason, ls.FilingID, ls.Ratio, ls.CB\n",
                  "\t\tcand.LogicStop, rec.LogicStopFiling, rec.LogicStopRatio, rec.CB = ls.Reason, ls.FilingID, ls.Ratio, ls.CB\n\t\tif rec.UpsideNonPositive != \"\" {\n\t\t\tx := \"upside_nonpositive\"\n\t\t\tcand.LogicStop = &x\n\t\t}\n")],
     "③ 되살림: 보유 종목 상승여력 ≤ 0 → 논리 손절(정리)"),
    ("U02", AB, [("\t\t\t\trec.UpsideNonPositive = p.Upside", "\t\t\t\t_ = p.Upside")], "보유 종목 상승여력 ≤ 0 기록 삭제"),
    # --- 생존 변이 닫기(W3a b1 · b3, V2 k3 · k6a · k6b) ---
    ("b1", FF, [("\t\tpd, err := finDivision(p.IndustryCode)\n\t\tif err != nil {", "\t\tpd, err := finDivision(p.IndustryCode)\n\t\tif err != nil && !p.QueryFailed {")], "조회 실패 기업의 깨진 업종 코드 오류를 삼킴(W3a 생존)"),
    ("b3", FF, [("\tcase len(failed) > 0:", "\tcase len(failed) > 0 && !(totalEq != nil && totalEq.Sign() <= 0):")], "자본총계 ≤ 0 제외가 조회 실패 보류를 이김(W3a 생존)"),
    ("k3", AC, [("\tt.Level = p.StopPrice\n", "\tt.Level = t.Price\n")], "손절 체결의 규칙 값에 체결가를 적음(V2 생존)"),
    ("k6a", LA, [(GATE, GATE_M)], "레인 A: ATR 결측 후보가 하루 2건 한도를 차지(V2 생존)"),
    ("k6b", LB, [(GATE, GATE_M)], "레인 B: ATR 결측 후보가 하루 2건 한도를 차지(V2 생존)"),
    # --- 둘째 판(자기 리뷰 수리 뒤 트리): W02 빌드 실패 대체 + 리뷰가 짚은 미고정 갈래 · 수리 두 곳 ---
    ("W02b", AB, [("\t\tcase laneBPriceScreen(c, cand.Symbol) == \"\":", "\t\tcase laneBPriceScreen(c, cand.Symbol) == \"\" || true:")], "가격 선판정 무력화(빌드되는 W02) = 탈락 신규 후보도 공시를 받음"),
    ("L05b", LS, [("\t\tprior, err := vr.ttm(y, q-1, valItemOperating)", "\t\tprior, err := vr.ttm(y, q, valItemOperating)")], "① 직전 4분기 창이 최신 분기를 포함(수리 뒤 앵커 — L05 대체)"),
    ("C01b", LS, [("\t\t\t\tcase r.Cmp(logicStopCBRatioMin) < 0:", "\t\t\t\tcase r.Cmp(logicStopCBRatioMin) <= 0:")], "② 정확히 30% 놓침(수리 뒤 앵커 — C01 대체)"),
    ("R01", LS, [("\t\t\t\tcase d.FilingID == \"\":", "\t\t\t\tcase false && d.FilingID == \"\":")], "② 문턱 넘는 접수번호 없는 건을 판정 불가로 안 둠(리뷰 수리)"),
    ("R02", AB, [("\t\trec.Missing = append(append(rec.Missing, \"logic_stop_undecided\"), ls.Missing...)", "\t\trec.Missing = append(rec.Missing, \"logic_stop_undecided\")")], "논리 손절 판정 불가의 까닭을 기록에서 버림(리뷰 수리)"),
    ("R03", AB, [("\tcase !krFiledOnOrBefore(sh.FilingID, day):", "\tcase false:")], "단계 날짜 뒤 접수 주식 총수를 씀"),
    ("R04", AB, [("\tif listed && (noData || len(sl.cb) == 0) {", "\tif listed && noData {")], "목록 발행결정의 상세가 전부 단계 뒤 접수여도 확인 끝으로 봄"),
    ("R05", AB, [("\tcase err != nil && hard(err):", "\tcase false:")], "비교 기업 최신 정기보고서 일시 실패를 QueryFailed 로 삼킴"),
    ("R06", AB, [("\thard := func(err error) bool { return !discLimit(err) && discTransient(err) }", "\thard := func(err error) bool { return discTransient(err) }")], "비교 기업 차례의 한도를 단계 오류로"),
    ("R07", AB, [("\t\tif discLimit(err) {\n\t\t\twhy = disclosureGapDeferred", "\t\tif false {\n\t\t\twhy = disclosureGapDeferred")], "시장 전체 문서의 한도를 단계 오류로"),
    ("R08", AB, [("\t\t\tConvertibleBondChecked: len(cb.Held[cand.Symbol]) == 0}", "\t\t\tConvertibleBondChecked: true}")], "애매한 이름의 CB 검사 보류를 「확인함」으로"),
    ("R09", AB, [("\t\t\tConvertibleBondFilings: cb.Filings[cand.Symbol],", "\t\t\tConvertibleBondFilings: nil,")], "목록 발행결정을 재무 필터에 안 넘김"),
    ("R10", AB, [("\treturn assembleLaneB(ctx, ds, in)\n}", "\treturn nil\n}")], "생산 조립기가 레인 B 를 안 돌림"),
    ("R11", LS, [("(r.Cmp(best) == 0 && d.FilingID < bestID)", "(r.Cmp(best) == 0 && d.FilingID > bestID)")], "같은 비율이면 뒤 접수번호를 근거로"),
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
