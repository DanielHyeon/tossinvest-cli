#!/usr/bin/env python3
# a233 로트 D 셋째 묶음(r1e — 사람 회신 2026-12-15 「a233 회신 — 리뷰 둘째 라운드: 1번 가, 2번 가, 3번 가」) 구현자 변이.
# 틀은 r1d_mutation/mutate.py 와 같음(공용 하네스 w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 GREEN ·
# 앵커 1회 일치 단언(아니면 NOT_APPLIED) · 원본 sha256 불변(testdata/ · rules/ 하위까지) · 빌드 실패는 CAUGHT 로 세지 않음 · 잡은 시험 이름 전부 출력 ·
# 변이마다 need(잡은 목록에 있어야) / deny(없어야) 판정 OK / BAD.
# 묶음:
#   list — ① 7번(목록 총건수 ↔ 받은 행 수): 가드 제거 · ≠ → < / > 한쪽만 · 「0건일 때만」 대조 · 마지막 쪽 행 수만 셈 ·
#          캐시 지우기 인식 제거 · 문구에서 두 수 뺌 · 실패 종류를 schema 밖으로.
#   liab — ③ 9번(부채총계 음수 → 항목 4 미채점, Manager 지시 2026-12-15 로 8번과 따로 진행): 가드 제거 · < 0 → <= 0 · < 0 → < -1 · 사유 글자 값 · 미채점 대신 0점 채점.
#   (② 8번은 구현하지 않음 — 실측 표본 대조에서 멈춤 조건에 걸려 사람 결정 대기.)
# 첫 판(2026-12-15) L1~L8 은 ① 커밋 2976402b9 에서, 리뷰 수리(L6 앵커가 바뀐 판정식) 뒤 둘째 판은 L6 · L7 · L9 만.
#   cb — r1e2 ② 8번 「가」: 가드 제거 · < ↔ <= · N 을 전체 행으로 · N 에서 날짜 거름 빼기 · 상세 쪽 거름 전 수 · 사유 글자 · 두 사유 순서 · 창 합치기(옛 캐시 · 새 칸 없음 꼴) ·
#        원 공시 칸 안 채움 · 판정 불가에서 cbOK · 정정본도 원 공시로.
# r1e2(2026-12-15 사람 회신 「생존은 시험 전용 커밋으로」): L9 의 need 를 새 시험 TestR1e2ListCountsUnlistedRows 로 바꾸고 N7(Manager 하네스와 같은 변이)을 need 와 함께 더함.
# r1e3(2026-12-15 Manager 「행 수가 아니라 서로 다른 접수번호 수」): 판정식이 len(got) < len(orig) 로 바뀌어 C1 · C2 · C5 · C7 앵커를 새 코드에 맞춤 — 변이 뜻은 그대로.
#   새 줄 변이 C12~C15: 원 공시 쪽 행 수로 셈 · 상세 쪽 행 수로 셈 · 원 공시를 집합에 안 넣음 · 상세 접수번호를 한 값으로 뭉갬.
# r1e4(2026-12-15 사람 회신 「r1e 검증: K3·K4 닫기」): Manager 하네스(r1e_mgr_mutation)의 생존 K3 · K4 와 같은 변이를 need 와 함께 더함 —
#   K3 창 합치기가 원 공시를 덮어씀 → TestR1e4CBWindowMergeAppends, K4 [기재정정] 만 머리로 봄 → TestR1e4CBBracketHeadNotOriginal(시험 전용 커밋).
# 실행: python3 -I <this> <워크트리 루트> [--dry] [묶음 이름 · 변이 id ...]   (실호출 0 — 시험은 지어낸 입력만 씀)
import hashlib, os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
args = [a for a in sys.argv[2:] if a != "--dry"]
sys.argv = [HARN, ROOT]
ns = {"__name__": "r1e_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1e-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1e-mut-"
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

OD = "opendart.go"
GUARD = "\t\t\tif rows != first.TotalCount {\n"
ACC = "\t\trows += len(p.Rows)\n"
FAILC = 'return DartCBList{}, discFail(&c.dart, dartHost+"/api/list.json", discReasonSchema, fmt.Sprintf("%s (total_count %d, rows %d)", dartCBRowsMismatch, first.TotalCount, rows))'
MOVED = 'de.Reason == discReasonSchema && (de.Detail == dartCBTotalsMoved || strings.HasPrefix(de.Detail, dartCBRowsMismatch))'
RM = "TestR1eListRowsMustMatchTotalCount"
NS = "TestR1eListMismatchNotStuck"
AS = "TestR1eListMismatchAssembly"
SC = "score.go"
LG = "\t\tif liab.Sign() < 0 {\n"
LMISS = "\t\t\titem4 = scoreMissing(4, ScoreReasonLiabilitiesNeg, nil)\n"
LREASON = 'ScoreReasonLiabilitiesNeg = "total_liabilities_negative"'
UN = "TestR1eLiabNegativeUnscored"
LA = "TestR1eLiabNegativeAssembly"
U9 = "TestR1e2ListCountsUnlistedRows"  # r1e2 ① — L9 생존을 닫는 시험(시험 전용 커밋)
N7T = "TestR1e2NegativeLiabilitiesWithNonPositiveEquity"
# r1e2 ② 8번 「가」(원 공시 수 대 상세 수)
LBF = "assemble_laneb.go"
CG = "\tif len(got) < len(orig) {\n"  # r1e3 — 서로 다른 접수번호 수 대조
CDET = "\tfor _, x := range sl.cb {\n\t\tgot[x.FilingID] = true\n"
CSET = "\t\t\torig[id] = true\n"
R3 = "TestR1e3CBDistinctFilingIDs"
CN = "\tfor _, id := range cb.Originals[sym] {\n\t\tif krFiledOnOrBefore(id, day) {\n"
CR = "\t\tsl.d.missing = append(sl.d.missing, \"cvbd_detail_incomplete\")\n"
CU = "\tif listed && (noData || len(sl.cb) == 0) {\n"
CMERGE = "\t\tfor k, v := range part.Originals { // 안 옮기면 세션 경로에서 원 공시 수가 0 이 되어 상세 전건 대조가 조용히 꺼짐\n\t\t\tout.Originals[k] = append(out.Originals[k], v...)\n\t\t}\n"
CADD = "\t\t\t\tm.Originals[r.StockCode] = append(m.Originals[r.StockCode], r.RceptNo)\n"
CBR = "\t\t\tif !strings.HasPrefix(r.ReportName, \"[\") {\n"
CLB, CLA, CCA = "TestR1e2CBDetailIncompleteLaneB", "TestR1e2CBDetailIncompleteLaneA", "TestR1e2CBDetailIncompleteCached"  # r1e2 ① — Manager 변이 N7 을 닫는 시험
K3T, K4T = "TestR1e4CBWindowMergeAppends", "TestR1e4CBBracketHeadNotOriginal"  # r1e4 — Manager 변이 K3 · K4 를 닫는 시험

# (id, 묶음, 파일, [(옛, 새)], 설명, need, deny)
M = [
    ("L1", "list", OD, [(GUARD, "\t\t\tif false {\n")], "가드 제거(총건수 ≠ 행 수도 통과)", [RM, NS, AS], []),
    ("L2", "list", OD, [(GUARD, "\t\t\tif rows < first.TotalCount {\n")], "≠ → <(더 온 목록 통과)", [RM], []),
    ("L3", "list", OD, [(GUARD, "\t\t\tif rows > first.TotalCount {\n")], "≠ → >(덜 온 목록 통과 — 「총 1건 · 0줄」 포함)", [RM, NS, AS], []),
    ("L4", "list", OD, [(GUARD, "\t\t\tif rows == 0 && rows != first.TotalCount {\n")], "수 대조를 0줄일 때만(행이 하나라도 오면 통과)", [RM, NS], []),
    ("L5", "list", OD, [(ACC, "\t\trows = len(p.Rows)\n")], "마지막 쪽 행 수만 셈(여러 쪽 합이 맞는 정상 목록 거부)", [RM], []),
    ("L6", "list", OD, [(MOVED, 'de.Reason == discReasonSchema && (de.Detail == dartCBTotalsMoved)')], "캐시 지우기 인식에서 행 수 실패를 뺌(같은 날 재실행이 묶임)", [RM, NS], []),
    ("L7", "list", OD, [(FAILC, 'return DartCBList{}, discFail(&c.dart, dartHost+"/api/list.json", discReasonSchema, dartCBRowsMismatch+" ()")')], "문구에서 두 수를 뺌", [RM, NS], []),
    # 자기 리뷰(testing specialist, 2026-12-15)가 든 변이 — 상장 행(stock_code 있음)만 셈. 생존하면 시험을 더하지 않고 보고(브리프).
    ("L9", "list", OD, [(ACC, "\t\tfor _, r := range p.Rows {\n\t\t\tif r.StockCode != \"\" {\n\t\t\t\trows++\n\t\t\t}\n\t\t}\n")], "상장 행만 셈(비상장 행이 든 정상 목록 거부)", [U9], []),
    ("L8", "list", OD, [(FAILC, FAILC.replace("discReasonSchema", "discReasonDartStatus"))], "실패 종류를 schema 밖(dart status)으로", [RM, NS], []),
    ("D1", "liab", SC, [(LG, "\t\tif false {\n")], "가드 제거(음수 부채총계가 다시 2점)", [UN, LA], []),
    ("D2", "liab", SC, [(LG, "\t\tif liab.Sign() <= 0 {\n")], "< 0 → <= 0(부채총계 0 도 미채점 — 정상 입력 거부)", [UN], []),
    ("D3", "liab", SC, [(LG, "\t\tif liab.Cmp(big.NewRat(-1, 1)) < 0 {\n")], "< 0 → < -1(-1 · -1/2 가 다시 채점)", [UN, LA], []),
    ("D4", "liab", SC, [(LREASON, 'ScoreReasonLiabilitiesNeg = "total_liabilities_negativ"')], "사유 글자 값 바꿈", [UN, LA], []),
    ("N7", "liab", SC, [(LG, "\t\tif liab.Sign() < 0 && eq.Sign() > 0 {\n")], "자본총계가 양수일 때만 미채점(Manager 변이 N7 — 부채 음수 · 자본 0 이하는 다시 채점)", [N7T], []),
    ("C1", "cb", LBF, [(CG, "\tif false {\n")], "가드 제거(원 공시보다 상세가 적어도 확인 완료)", [CLB, CLA, CCA], []),
    ("C2", "cb", LBF, [(CG, "\tif len(got) <= len(orig) {\n")], "< → <=(원 공시 수만큼 온 정상 상세 거부 — ⓑ · ⓓ)", [CLB, CLA], []),
    ("C3", "cb", LBF, [(CN, "\tfor _, f := range cb.Filings[sym] {\n\t\tif id := f.FilingID; krFiledOnOrBefore(id, day) {\n")], "N 을 정정 포함 전체 행으로(ⓑ 정상 정정 거부)", [CLB, CLA], []),
    ("C4", "cb", LBF, [("\t\tif krFiledOnOrBefore(id, day) {\n", "\t\tif id != \"\" {\n")], "N 에서 단계 날짜 거름 빼기(ⓕ)", [CLB], []),
    ("C5", "cb", LBF, [(CDET, "\tfor _, x := range decs {\n\t\tgot[x.FilingID] = true\n")], "상세 쪽을 단계 날짜 거름 전 수로 대조(ⓔ)", [CLB], []),
    ("C6", "cb", LBF, [(CR, CR.replace("cvbd_detail_incomplete", "cvbd_detail_incomplet"))], "사유 글자 값 바꿈", [CLB, CLA, CCA], []),
    ("C7", "cb", LBF, [(CU, "\tif k := func() int {\n\t\tc := map[string]bool{}\n\t\tfor _, id := range cb.Originals[sym] {\n\t\t\tif krFiledOnOrBefore(id, day) {\n\t\t\t\tc[id] = true\n\t\t\t}\n\t\t}\n\t\treturn len(c)\n\t}(); len(sl.cb) < k {\n" + CR + "\t\treturn nil\n\t}\n" + CU)], "두 사유 순서 뒤집기(상세 0건이 새 사유로 — ⓖ)", [CLB], []),
    ("C8", "cb", OD, [(CMERGE, "")], "창 합치기에서 원 공시 칸을 안 옮김(세션 경로 가드가 조용히 꺼짐 — 옛 캐시 · 새 칸 없음 꼴)", [CLB, CLA, CCA], []),
    ("C9", "cb", OD, [(CADD, "")], "목록에서 원 공시 칸을 안 채움(가드가 조용히 꺼짐)", [CLB, CLA, CCA], []),
    ("C10", "cb", LBF, [(CR, CR + "\t\tsl.cbOK = true\n")], "판정 불가에서도 cbOK 를 세움(논리 손절이 판정됨)", [CLB, CLA, CCA], []),
    ("C11", "cb", OD, [(CBR, "\t\t\tif true {\n")], "대괄호 머리(정정본)도 원 공시로 셈(ⓑ 정상 정정 거부)", [CLB, CLA], []),
    ("C12", "cb", LBF, [(CG, "\tif len(got) < func() int {\n\t\tc := 0\n\t\tfor _, id := range cb.Originals[sym] {\n\t\t\tif krFiledOnOrBefore(id, day) {\n\t\t\t\tc++\n\t\t\t}\n\t\t}\n\t\treturn c\n\t}() {\n")], "원 공시 쪽을 행 수로 셈(같은 원 공시가 두 창에 나온 정상 입력 거부 — r1e3 ⓐ)", [R3], []),
    ("C13", "cb", LBF, [(CG, "\tif len(sl.cb) < len(orig) {\n")], "상세 쪽을 행 수로 셈(한 공시의 상세 두 행이 다른 공시의 빠짐을 가림 — r1e3 ⓑ)", [R3], []),
    ("C14", "cb", LBF, [(CSET, "\t\t\t_ = id\n")], "원 공시를 집합에 안 넣음(가드가 조용히 꺼짐)", [CLB, CLA, CCA], []),
    ("C15", "cb", LBF, [("\t\tgot[x.FilingID] = true\n", "\t\tgot[x.FilingID[:0]] = true\n")], "상세 접수번호를 한 값으로 뭉갬(상세가 둘 이상인 정상 입력 거부 — 첫 판 got[\"\"] 는 x 미사용으로 빌드 실패, [:0] 로 고침)", [CLB, R3], []),
    ("D5", "liab", SC, [(LMISS, "\t\t\titem4 = scoreScored(4, 0, nil)\n")], "미채점 대신 0점 채점", [UN, LA], []),
    ("K3", "cb", OD, [("out.Originals[k] = append(out.Originals[k], v...)", "out.Originals[k] = v")], "창 합치기가 원 공시를 덮어씀(Manager K3 — 창 경계 양쪽에 나뉜 원 공시 중 한 창 것만 남음)", [K3T], []),
    ("K4", "cb", OD, [('if !strings.HasPrefix(r.ReportName, "[") {', 'if !strings.HasPrefix(r.ReportName, "[기재정정]") {')], "[기재정정] 이 아닌 대괄호 머리 행을 원 공시로 셈(Manager K4)", [K4T], []),
]

def groups_of(sel):
    names = {g for _, g, *_ in M}
    ids = set()
    for a in sel:
        if a in names:
            ids |= {mid for mid, g, *_ in M if g == a}
        else:
            ids.add(a)
    return ids


def run_all(only):
    # 공용 틀의 run_all 과 같은 순서(대조군 → 변이 → 끝 대조군 → sha256) — 변이마다 need/deny 판정만 더함.
    start = digest()
    print(f"SOURCE sha256 {start}", flush=True)
    ns["fresh"]()
    v, d = ns["run"]()
    print(f"CONTROL (무변이) {v} {d}", flush=True)
    if v != "SURVIVED":
        sys.exit("control not GREEN — stop")
    tally, bad = {}, 0
    for mid, g, f, pairs, desc, need, deny in M:
        if only and mid not in only:
            continue
        ns["fresh"]()
        miss = ns["apply"]((mid, f, pairs, desc))
        if miss:
            v, d = "NOT_APPLIED", [miss]
        else:
            v, d = ns["run"]()
        ok = v == "CAUGHT" and all(n in d for n in need) and not any(n in d for n in deny)
        bad += not ok
        tally[v] = tally.get(v, 0) + 1
        print(f"{mid} [{g}] {v} {'OK' if ok else 'BAD'} | {desc} | {f} | need {need} deny {deny} | 잡은 시험: {', '.join(d) if d else '-'}", flush=True)
    ns["fresh"]()
    v, d = ns["run"]()
    print(f"CONTROL-END (무변이) {v} {d}", flush=True)
    if v != "SURVIVED":
        sys.exit("end control not GREEN — results invalid")
    end = digest()
    print(f"SOURCE sha256 {end} {'unchanged' if end == start else 'CHANGED — results invalid'}", flush=True)
    if end != start:
        sys.exit("source package changed during the run")
    print("합계", " · ".join(f"{k} {v}" for k, v in sorted(tally.items())), "· need/deny 어긋남", bad)


ns["run_all"] = run_all
only = groups_of(args)

if DRY:
    bad = n = 0
    for mid, g, f, reps, *_ in M:
        if only and mid not in only:
            continue
        n += 1
        s = open(os.path.join(PKG, f), encoding="utf-8").read()
        for old, new in reps:
            c = s.count(old)
            if c != 1 or old == new:
                bad += 1
                print("ANCHOR", mid, c, repr(old[:70]))
    print("dry: 변이", n, "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
sys.argv = [HARN, ROOT] + sorted(only)
ns["main"]()
