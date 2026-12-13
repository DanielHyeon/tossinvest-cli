#!/usr/bin/env python3
# a233 L1(레인 A 논리 손절, tasks 3.28) 구현자 변이. 브리프 「변이 최소 목록」 을 묶음:
#   H 보유(판정 불가를 사유처럼 · 근거 없는 사유로 매도 · 사유 있는 보유를 안 팜 · 정리 수량 절반)
#   N 신규(판정 불가를 통과로 · 사유를 통과로 · 검사를 점수 검사 앞으로 · 판정 불가 표지 끔)
#   T 역배열 추가 매수(판정 불가에도 주문 · Tranche 올림 · 돌파 없는 회차에도 기록)
#   A 조립(보유를 가격으로 거름 · 후보군 밖 보유 누락 · 가격 탈락 비보유도 받음 · 그 밖 배관)
#   K KR 조립에서 판정 불가를 「사유 없음」 으로 바꿈
#   U US(② · ③ 결측이 매수를 막음 · 합성 입력이 기록에 실림 · 자동 판정 없음 표지 빠짐)
#   P 리포트((가) = (나) · 0 일 때 줄 생략 · 보유 제외 안 함 · L1 전 단계 셈 · US 줄 · 절 호출)
#   V 단계 표지 무시(옛 기록 재계산)
# 틀은 공용 하네스(w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 · 앵커 1회 일치 아니면 NOT_APPLIED ·
# 원본 sha256 불변 · 빌드 실패는 CAUGHT 로 세지 않음. 바꾼 것: digest 가 testdata/ · rules/ 하위까지 셈(r1 하네스와 같음).
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]   (실호출 0 — 시험은 픽스처 · 가짜 전송 · 가짜 시계만 씀)
import hashlib, os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "l1_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-l1-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-l1-mut-"
PKG = ns["PKG"]


def digest():
    # 원본 패키지 무변이 확인 — 하위 폴더(testdata/ · rules/)까지(공용 틀은 맨 위 파일만 셈).
    h = hashlib.sha256()
    for dp, dns, fns in sorted(os.walk(PKG)):
        dns.sort()
        for n in sorted(fns):
            fp = os.path.join(dp, n)
            h.update(os.path.relpath(fp, PKG).encode()); h.update(open(fp, "rb").read())
    return h.hexdigest()


ns["digest"] = digest

LA, AL, SO, RL = "lanea.go", "assemble_lanea_logic.go", "supply_official.go", "report_l1.go"
STOP_BLOCK = ("\t// 논리 손절(L1 — 사람 결정 D10 114 ① 「레인 A 신규 매수도 논리 손절을 봅니다」). 맨 끝에 둬 logical_unjudgeable 가 「다른 조건은 다 통과했고\n"
              "\t// 이것 하나 때문에 못 삼」 을 뜻하게 하고, 앞 검사(특히 가격 선판정이 기대는 input_missing)를 가리지 않게 함. 표지가 꺼진 단계는 검사 없음(옛 기록 재계산 불변).\n"
              "\tif c.in.LaneALogicStop {\n\t\tswitch {\n\t\tcase cand.LogicStop == nil:\n"
              "\t\t\treturn ReasonLogicalUnjudgeable // 판정 불가 — 사지 않음(통과로 흘리지 않음)\n"
              "\t\tcase *cand.LogicStop != \"\":\n"
              "\t\t\treturn \"logic_stop\" // 사유 있음 — 사지 않음(레인 B 신규 후보와 같은 글자)\n\t\t}\n\t}\n")
HELD_LOOP = "\tfor _, p := range a.Positions {\n\t\tif p.Market != m {\n\t\t\tcontinue\n\t\t}\n\t\t// 논리 손절(L1"

M = [
    # --- 보유 ---
    ("H01", LA, [("\t\tif stop != \"\" {\n\t\t\tmergeSell(", "\t\tif stop != \"\" || unjudged {\n\t\t\tmergeSell(")],
     "보유 · 판정 불가를 사유처럼 전량 매도"),
    ("H02", "lanea_logic.go", [("\t\tif cand.Symbol != sym {\n\t\t\tcontinue\n\t\t}\n\t\tif cand.LogicStop == nil {",
                                "\t\tif false && cand.Symbol != sym {\n\t\t\tcontinue\n\t\t}\n\t\tif cand.LogicStop == nil {")],
     "근거 없는 사유로 매도(다른 종목 줄의 판정을 보유에 씀)"),
    ("H03", LA, [("\t\t\tmergeSell(sells, m, p.Symbol, mustRat(p.Qty), \"logic_stop:\"+stop, c.in.Date)\n", "")],
     "사유 있는 보유를 안 팜(나머지 판정만 건너뜀)"),
    ("H04", LA, [("mergeSell(sells, m, p.Symbol, mustRat(p.Qty), \"logic_stop:\"+stop, c.in.Date)",
                  "lh, _ := halfQty(mustRat(p.Qty))\n\t\t\tmergeSell(sells, m, p.Symbol, lh, \"logic_stop:\"+stop, c.in.Date)")],
     "논리 손절 정리 수량 절반"),
    ("H05", LA, [("\t\t\tmergeSell(sells, m, p.Symbol, mustRat(p.Qty), \"logic_stop:\"+stop, c.in.Date)\n\t\t\tcontinue\n",
                  "\t\t\tmergeSell(sells, m, p.Symbol, mustRat(p.Qty), \"logic_stop:\"+stop, c.in.Date)\n")],
     "사유 매도 뒤 나머지 판정을 건너뛰지 않음(ma60 절반이 덮을 수 있음)"),
    # --- 신규 ---
    ("N01", LA, [("\t\t\treturn ReasonLogicalUnjudgeable // 판정 불가", "\t\t\treturn \"\" // 판정 불가")],
     "신규 · 판정 불가를 통과로"),
    ("N02", LA, [("\t\t\treturn \"logic_stop\" // 사유 있음", "\t\t\treturn \"\" // 사유 있음")],
     "신규 · 사유를 통과로"),
    ("N03", LA, [(STOP_BLOCK, ""), ("\tif total < laneAPass {\n", STOP_BLOCK + "\tif total < laneAPass {\n")],
     "신규 · 논리 손절 검사를 점수 검사 앞으로"),
    ("N04", LA, [("\tsig.LogicUnjudgeable = c.in.LaneALogicStop && cand.LogicStop == nil\n", "")],
     "신규 · 판정 불가 표지(logic_unjudgeable)를 안 남김"),
    ("N05", LA, [("\tif c.in.LaneALogicStop {\n\t\tswitch {\n\t\tcase cand.LogicStop == nil:", "\tif true {\n\t\tswitch {\n\t\tcase cand.LogicStop == nil:")],
     "신규 · 단계 표지 무시(L1 전 기록에도 검사)"),
    # --- 역배열 추가 매수 ---
    ("T01", LA, [("\t\t\tcase unjudged:\n", "\t\t\tcase false && unjudged:\n")],
     "판정 불가에도 추가 매수 주문"),
    ("T02", LA, [(HELD_LOOP, HELD_LOOP.replace("for _, p :=", "for pi, p :=")),
                 ("\t\t\t\tlog.event(a, m, p.Symbol, EventLegBlocked, ReasonLogicalUnjudgeable, \"\")\n",
                  "\t\t\t\tlog.event(a, m, p.Symbol, EventLegBlocked, ReasonLogicalUnjudgeable, \"\")\n\t\t\t\ta.Positions[pi].Tranche++\n")],
     "판정 불가로 멈춘 회차에 Tranche 올림(단계 소비)"),
    ("T03", LA, [("\t\t\tcase err != nil || !up:\n\t\t\tcase unjudged:", "\t\t\tcase (err != nil || !up) && !unjudged:\n\t\t\tcase unjudged:")],
     "돌파 없는 회차에도 leg_blocked 기록"),
    ("T04", LA, [("\t\t\t\tlog.event(a, m, p.Symbol, EventLegBlocked, ReasonLogicalUnjudgeable, \"\")\n", "")],
     "멈춘 회차 기록(logical_unjudgeable) 삭제"),
    # --- 조립 ---
    ("A01", AL, [("if slices.Contains(heldA, cand.Symbol) || laneAInUniverse(", "if laneAInUniverse(")],
     "보유를 가격 · 후보군으로 거름"),
    ("A02", SO, [("\tfor _, sym := range heldA {\n", "\tfor _, sym := range heldA[:0] {\n")],
     "후보군 밖 계좌 A 보유를 후보 줄에 안 붙임"),
    ("A03", AL, [("laneAInUniverse(in.Universe, cand.Symbol) && laneAPriceScreen(c, cand.Symbol) == \"\"", "laneAInUniverse(in.Universe, cand.Symbol) && (laneAPriceScreen(c, cand.Symbol) == \"\" || true)")],  # pass1 은 c 미사용으로 BUILD-FAIL — 호출을 남김
     "가격 탈락 비보유 후보도 문서를 받음(D10 50)"),
    ("A04", SO, [("s.ds.held, s.ds.heldB, s.ds.heldA = held, heldB, heldA", "s.ds.held, s.ds.heldB = held, heldB")],
     "공급자가 계좌 A 보유를 세션에 안 넘김"),
    ("A05", "assemble_lanea.go", [("if laneAInUniverse(in.Universe, cand.Symbol) && laneAPriceScreen(c, cand.Symbol) == \"\" {", "if laneAPriceScreen(c, cand.Symbol) == \"\" {")],
     "후보군 밖 보유 줄도 점수를 매김"),
    ("A06", AL, [("laneAFetchOrder(in.Day.CandidatesA, judge, heldA)", "laneAFetchOrder(in.Day.CandidatesA, judge, nil)")],
     "받는 순서 보유 먼저를 뺌"),
    ("A07", AL, [("\t\t\t\tif !discLimit(err) {\n\t\t\t\t\treturn fmt.Errorf(\"a233: lane A logic stop", "\t\t\t\tif true {\n\t\t\t\t\treturn fmt.Errorf(\"a233: lane A logic stop")],
     "종목 한도를 단계 오류로(단계 미기록)"),
    ("A08", AL, [("\t\tif discLimit(err) {\n\t\t\twhy = disclosureGapDeferred", "\t\tif false {\n\t\t\twhy = disclosureGapDeferred")],
     "시장 전체 문서 한도를 단계 오류로"),
    ("A09", AL, [("\tin.Day.LaneALogicStop = true\n", "")],
     "조립기가 단계 표지를 안 켬"),
    ("A10", "assemble_laneb.go", [("\tif err := assembleLaneALogic(ctx, ds, in); err != nil {\n\t\treturn err\n\t}\n", "")],
     "생산 조립기에서 논리 손절 조립 호출 삭제"),
    ("A11", SO, [("\tfor _, r := range in.LaneALogic { // 레인 A 논리 손절(L1)", "\tfor _, r := range in.LaneALogic[:0] { // 레인 A 논리 손절(L1)")],
     "stdout 지연 기록에서 레인 A 논리 손절 기록을 뺌"),
    # --- KR 조립: 판정 불가를 「사유 없음」 으로 ---
    ("K01", AL, [("\t\trec.Missing = append(rec.Missing, \"logic_stop_undecided\") // 정기보고서를 못 받음",
                  "\t\trec.LogicStop = new(string)\n\t\trec.Missing = append(rec.Missing, \"logic_stop_undecided\") // 정기보고서를 못 받음")],
     "KR 정기보고서 못 받음을 사유 없음으로"),
    ("K02", AL, [("recs[k], srcs[k] = LaneALogicRecord{Missing: []string{disclosureGapDeferred}}, nil",
                  "recs[k], srcs[k] = LaneALogicRecord{LogicStop: new(string), Missing: []string{disclosureGapDeferred}}, nil")],
     "종목 한도(refresh_deferred)를 사유 없음으로"),
    ("K03", AL, [("\t\t\trecs[k] = LaneALogicRecord{Missing: []string{why}}\n", "\t\t\trecs[k] = LaneALogicRecord{LogicStop: new(string), Missing: []string{why}}\n")],
     "시장 전체 한도를 사유 없음으로"),
    # --- US ---
    ("U01", AL, [("Reports: reports, CBChecked: true,", "Reports: reports, CBChecked: false,")],
     "US ② 결측이 판정 불가 → US 매수를 막음"),
    ("U02", AL, [("Audit: &LogicStopAudit{Outcome: string(DartAuditPass)}})", "Audit: nil})")],
     "US ③ 결측이 판정 불가 → US 매수를 막음"),
    ("U03", AL, [("\tres.CB = nil\n", "")],
     "US 합성 입력(전환사채 확인 끝)이 결과에 남음"),
    ("U04", AL, [("\t\trec.LogicStop, rec.LogicStopFiling = ls.Reason, ls.FilingID\n",
                  "\t\trec.LogicStop, rec.LogicStopFiling, rec.Audit = ls.Reason, ls.FilingID, &LogicStopAudit{Outcome: string(DartAuditPass)}\n")],
     "US 합성 감사의견(통과)이 기록에 실림"),
    ("U05", AL, [("\t\t\tr.NotJudged = slices.Clone(laneALogicUSNotJudged)\n", "")],
     "US 기록에 자동 판정 없음(not_judged) 표지 빠짐"),
    # --- 리포트 ---
    ("P01", RL, [("\t\t\t\tif s.Reason == ReasonLogicalUnjudgeable {", "\t\t\t\tif true {")],
     "(나) = (가)"),
    ("P02", RL, [("\t\tfmt.Fprintf(b, \"- %s 판정 불가로 안 산 후보", "\t\tif all > 0 {\n\t\tfmt.Fprintf(b, \"- %s 판정 불가로 안 산 후보"),
                 ("보유 종목 제외): %d건(후보 · 일) · %d종목\\n\", m, all, len(allSyms))\n", "보유 종목 제외): %d건(후보 · 일) · %d종목\\n\", m, all, len(allSyms))\n\t\t}\n")],
     "(가) 0 이면 줄 생략"),
    ("P03", RL, [("\t\tfmt.Fprintf(b, \"- %s 그중 판정 불가", "\t\tif solo > 0 {\n\t\tfmt.Fprintf(b, \"- %s 그중 판정 불가"),
                 ("logical_unjudgeable): %d건(후보 · 일) · %d종목\\n\", m, solo, len(soloSyms))\n", "logical_unjudgeable): %d건(후보 · 일) · %d종목\\n\", m, solo, len(soloSyms))\n\t\t}\n")],
     "(나) 0 이면 줄 생략"),
    ("P04", RL, [("\t\tfmt.Fprintf(b, \"- %s 멈춘 역배열", "\t\tif blocked > 0 {\n\t\tfmt.Fprintf(b, \"- %s 멈춘 역배열"),
                 ("단계 소비 없음): %d건\\n\", m, blocked)\n", "단계 소비 없음): %d건\\n\", m, blocked)\n\t\t}\n")],
     "멈춘 추가 매수 0 이면 줄 생략"),
    ("P05", RL, [("!s.LogicUnjudgeable || held[s.Symbol] {", "!s.LogicUnjudgeable {")],
     "(가) · (나) 에서 보유 종목을 안 뺌"),
    ("P06", RL, [("\t\t\tif l.in.Day.LaneALogicStop {\n\t\t\t\ton = append(on, l)", "\t\t\tif true {\n\t\t\t\ton = append(on, l)")],
     "L1 전 단계(표지 없음)를 0 건으로 셈"),
    ("P07", RL, [("\t\tif m == MarketUS {\n\t\t\tfmt.Fprintf(b, \"- %s 전환사채(②)", "\t\tif false {\n\t\t\tfmt.Fprintf(b, \"- %s 전환사채(②)")],
     "US ② · ③ 자동 판정 없음 줄 삭제"),
    ("P08", "report.go", [("\tr.laneALogicSection(b) //", "\t// r.laneALogicSection(b) //")],
     "리포트 본문에서 절 호출 삭제"),
    ("P09", RL, [("\t\t\tif pre > 0 {\n\t\t\t\tfmt.Fprintf(b, \"- %s %s(L1 전 기록", "\t\t\tif false {\n\t\t\t\tfmt.Fprintf(b, \"- %s %s(L1 전 기록")],
     "L1 전 기록 단계 수 안내 삭제(「기록 없음」 만)"),
    # --- 단계 표지 무시(옛 기록 재계산) ---
    ("V01", "lanea_logic.go", [("\tif !c.in.LaneALogicStop {\n\t\treturn \"\", false\n\t}\n", "")],
     "보유 판정에서 단계 표지 무시(L1 전 기록이 판정 불가로 추가 매수를 멈춤)"),
]
ns["M"] = M

if DRY:
    bad = 0
    for mid, f, reps, _ in M:
        s = open(os.path.join(PKG, f), encoding="utf-8").read()
        for a, b in reps:
            n = s.count(a)
            if n != 1 or a == b:
                bad += 1
                print("ANCHOR", mid, n, repr(a[:70]))
            s = s.replace(a, b, 1)
    print("dry: 변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
ns["main"]()
