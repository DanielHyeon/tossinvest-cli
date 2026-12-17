#!/usr/bin/env python3
# a233 r1i(외부 리뷰 셋째 묶음 지적 1 · 2 — 사람 회신 2026-12-17) 구현자 변이: 검증 진입 조건(verify_gate.go · Run · runCommand · Verify)과
# 지수 봉 가드(regime_index_guard.go · RegimeAt) · 판정 불가 목록 한 곳 · 리포트 줄.
# 틀은 r1f_mutation/mutate.py 와 같음(공용 하네스 w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 GREEN ·
# 앵커 정확히 한 번(아니면 NOT_APPLIED) · 원본 sha256 불변(testdata/ 하위까지) · 빌드 실패 · 메모리 상한은 CAUGHT 로 세지 않음.
# 변이마다 need(잡아야 할 시험 이름 — 미리 적음)를 두고, 잡은 시험에 need 가 전부 있고 panic 이 없을 때만 CAUGHT
# (need 없이 실패 = CAUGHT-OTHER, panic 이 낌 = CAUGHT-PANIC — 둘 다 잡힌 것으로 세지 않음).
# 하지 않은 갈래(브리프 최소 목록 중): report 진입 조건 — 사람 답 대기라 대상 코드가 없음.
# r1i 이어 하기(⑤ · (3)): 사슬 C · 목록 합집합 U · 검증 결과 넘김 V · 사유 글자 L · 다시 계산 실패 분류 K 를 더하고, 바뀐 앵커(G01 · G08 · G15 · G16)를 새 코드로 옮김.
#   need 는 글자 그대로 단언하는 시험만(사유 상수 이름 비교 시험 금지 — 브리프 2 「R05/R06 교훈」).
# r1i 셋째 지시(r1i6 — report 진입 조건 · 6번 겹친 날): 갈래 P 를 더함. 읽기 · 판정을 나눠(readState · judgeState) 옮긴 앵커 G04 를 같은 뜻으로
#   judgeState 로, 6번이 지운 리포트 줄 셈 R21 을 같은 뜻(malformed 를 안 셈)으로 새 셈에 옮김. 위 「하지 않은 갈래(report 진입 조건)」 는 이제 P 로 함.
# r1i8(사람 회신 2026-12-17 「디스크 — 문턱을 규칙으로」): main() 에 디스크 문턱 — 변이 20개 이상이면 여유 20 GB 미만에서 시작 거절,
#   시작 · 10개마다 · 끝 · 최솟값을 DISK 줄로 찍고, 대조군 무효 사유에 수치를 붙이고, 도는 중 2 GB 아래로 내려갔으면 판 무효. 끄는 길 없음.
#   갈래 P 에 P18 ~ P22(리포트 쓰기 실패 — need TestR1iReportWriteFailureIsFailure)를 더함.
# r1i9(사람 회신 2026-12-17 21:58 질문 2 승인): 판마다 전용 go 빌드 캐시 <ROOT 의 부모>/.a233-mut-gocache/<트리 SHA 12자>-<시작 시각>-<pid>/ 를
#   쓰고 정상 종료 · 판 무효 · 예외 · Ctrl-C · SIGTERM · SIGHUP 모두에서 지움. 죽은 판(pid 가 mutate.py 가 아님)의 찌꺼기는 다음 판이 지움.
#   디스크 여유의 gocache 칸은 그 캐시가 놓이는 드라이브를 잼. SIGKILL · 호스트 OOM 은 못 덮음(다음 판이 지움).
# 실행: python3 -I <this> <워크트리 루트> [--dry] [--min-free-gb N(20 이상 — 올리는 쪽만)] [--disk-selfcheck] [변이 id ...]
#   (실호출 0 — 시험은 지어낸 입력 · 저장소 파일만 씀)
import hashlib, os, re, shutil, signal, subprocess, sys, tempfile, time

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
DISK_SELFCHECK = "--disk-selfcheck" in sys.argv
_args = [a for a in sys.argv[2:] if a not in ("--dry", "--disk-selfcheck")]
# 디스크 문턱(사람 회신 2026-12-17): 긴 판(변이 20개 이상)은 여유 20 GB 미만이면 시작하지 않음. --min-free-gb 는 시험용으로 올리는 쪽만 받음.
DISK_LONG_RUN = 20
DISK_MIN_GB = 20.0
DISK_FLOOR_GB = 2.0  # 도는 중 바닥 — Manager 가 고른 수(r1i8 브리프 B5): 가득 찼다가 풀리면 끝 대조군이 못 보므로 최솟값으로 판을 버림
if "--min-free-gb" in _args:
    i = _args.index("--min-free-gb")
    try:
        DISK_MIN_GB = float(_args[i + 1])
    except (IndexError, ValueError):
        sys.exit("사용법: --min-free-gb N (숫자)")
    if not DISK_MIN_GB >= 20.0:
        sys.exit(f"사용법: --min-free-gb {_args[i + 1]} — 20 미만으로 낮출 수 없음(올리는 쪽만)")
    del _args[i : i + 2]
sys.argv = [HARN, ROOT] + _args
ns = {"__name__": "r1i_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1i-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1i-mut-"
PKG = ns["PKG"]


def digest():
    # 원본 패키지 무변이 확인 — 하위 폴더(testdata/ · rules/)까지.
    h = hashlib.sha256()
    for dp, dns, fns in sorted(os.walk(PKG)):
        dns.sort()
        for n in sorted(fns):
            fp = os.path.join(dp, n)
            h.update(os.path.relpath(fp, PKG).encode()); h.update(open(fp, "rb").read())
    return h.hexdigest()


ns["digest"] = digest

VG, ST, RC, VF, SO = "verify_gate.go", "state.go", "run_cmd.go", "verify.go", "supply_official.go"
RCMD, RT = "report_cmd.go", "report_test.go"
GD, RG, AD, RP, RV4, RR = "regime_index_guard.go", "regime.go", "account_day.go", "report.go", "report_v4.go", "report_r1i.go"
REASONS = "TestR1iVerifyReasonsAndList"
CAP = "TestR1iDiffListCap"
REFUSE = "TestR1iRunRefusesBeforeOpening"
NOCHANGE = "TestR1iRunAndVerifyChangeNothing"
LEDGER = "TestR1iRunWritesFromVerifiedLedger"
EMPTY = "TestR1iRunEmptyStatePasses"
E2E = "TestRunCommandEndToEnd"
VEMPTY = "TestVerifyEmptyStateIsAnError"
GUARD = "TestR1iRegimeIndexGuard"
ONELIST = "TestR1iUnjudgedCodesOneList"
BUYS = "TestR1iIndexDefectBlocksBuys"
RLINE = "TestR1iIndexDefectReportLine"
GOLD = "TestReportGoldenAndDeterministic"
REJ = "TestR1iChainRejects"
CALLS = "TestR1iChainListAndCalls"
FAILS = "TestR1iChainCallFailures"
HOLE = "TestR1iChainHoleIsIndexBarMissingOnRun"
STALEF = "TestR1iChainRegimeBarStaleNowFires"
BACK = "TestR1iChainBackfillsDayWithoutIndexBar"
CAPRUN = "TestR1iChainCapBeforeRunMissingDays"
RECOMP = "TestR1iRecomputeFailureEdition"
RC_VERIFY = "\tvs, _, err := verifyState(state, &stamp)\n\tif err != nil {"
RSINGLE = "TestR1iReportDrawSingleProductionCall"
RSHAPE = "TestR1iReportVerifyCannotBeDisabled"
RHELPER = "TestR1iReportHelperSameDrawFunction"
RNODISK = "TestR1iReportDrawReadsNoDisk"
RREFUSE = "TestR1iReportRefusesTamperedState"
RNOREREAD = "TestR1iReportNoRereadAfterVerify"
RDRAWERR = "TestR1iDrawKeepsReadErrors"
OVERLAP = "TestR1iIndexDefectOverlapCountsBothSides"
P_VERIFY = "\tif _, _, err := judgeState(s, nil); err != nil {\n\t\treturn fmt.Errorf(\"a233: report refused — %w\", err)\n\t}\n"
P_TRACE = "\ttrace(\"verified\", state)\n"
P_DRAW = "\tout, err := drawReport(s, asOf)\n\tif err != nil {\n\t\treturn err\n\t}\n"
P_HELPER = "func Report(root, asOf string) (string, error) {\n\treturn drawReport(readState(root), asOf)\n}\n"
P_UPTO = ("\n// r1iUpTo 는 변이 전용: 기준일까지 단계만 남긴 값.\nfunc r1iUpTo(s heldState, asOf string) heldState {\n\to := heldState{root: s.root, markets: map[Market]heldMarket{}}\n"
          "\tfor m, hm := range s.markets {\n\t\tvar st []heldStage\n\t\tfor _, x := range hm.stages {\n\t\t\tif x.ref.day <= asOf {\n\t\t\t\tst = append(st, x)\n\t\t\t}\n\t\t}\n"
          "\t\to.markets[m] = heldMarket{stages: st, err: hm.err}\n\t}\n\treturn o\n}\n")
P_MISS = "\t\t\tmiss := g.Code == ReasonIndexBarMissing || g.IndexBarMissing != \"\"\n"
P_BAD = "\t\t\tbad := g.Code == ReasonIndexBarMalformed || g.IndexBarMalformed != \"\"\n"

STALE_BLOCK = ("\tif stale >= regimeStaleTradingDays {\n\t\tr.Regime, r.Reason, r.Code = RegimeDefense, ReasonRegimeBarStale, ReasonRegimeBarStale\n\t\treturn r, nil\n\t}\n")
GUARD_BLOCK = ("\t// 지수 봉 가드(외부 리뷰 지적 1) — 기존 두 판정 뒤. 결함 봉 · 구멍이 있으면 그날 국면 판정 불가(매수 금지).\n"
               "\tif bad, gap := indexBarDefects(avail[n-ma200Days:], tradingDays); len(bad) > 0 || len(gap) > 0 {\n"
               "\t\tcode := ReasonIndexBarMissing\n\t\tif len(bad) > 0 {\n\t\t\tcode = ReasonIndexBarMalformed\n\t\t}\n"
               "\t\tr.Regime, r.Reason, r.Code = RegimeDefense, code, code\n"
               "\t\tr.IndexBarMalformed, r.IndexBarMissing = strings.Join(bad, \" \"), strings.Join(gap, \" \")\n\t\treturn r, nil\n\t}\n")
RUN_VERIFY = "\tvs, _, err := verifyState(root, &stamp)\n\tif err != nil {\n\t\treturn fmt.Errorf(\"a233: run refused — %w\", err)\n\t}\n"
OLD_UNJ = "r.Code == ReasonMA200Unavailable || r.Code == ReasonRegimeBarStale"

# (id, [(파일, 옛, 새)...], need, 설명) — 옛 글자는 사본에서 정확히 한 번 맞아야 함.
M = [
    # ---- 2부: 검증 진입 조건
    ("G01", [(RC, RC_VERIFY, RC_VERIFY.replace("if err != nil", "if false && err != nil"))], [REFUSE],
     "runCommand 가 검증을 건너뜀(클라이언트를 연 뒤 Run 이 거절 — 열기 · 호출 0 단언)"),
    ("G02", [(ST, RUN_VERIFY, RUN_VERIFY.replace("if err != nil", "if false && err != nil"))], [NOCHANGE],
     "Run 이 검증 거절을 무시(직접 Run — 트리 불변 · state_mismatch 단언)"),
    ("G03", [(ST, "\tprev := vs[m].ledger\n", "\tprev := NewLedger()\n\tif len(refs) > 0 {\n\t\tif prev, err = readLedger(refs[len(refs)-1]); err != nil {\n\t\t\treturn err\n\t\t}\n\t}\n")], [LEDGER],
     "Run 이 검증한 원장 대신 파일을 다시 읽음(검증 뒤 바뀐 파일로 이어 씀)"),
    ("G04", [(VG, "\tfor _, m := range []Market{MarketKR, MarketUS} {\n\t\thm := s.markets[m]", "\tfor _, m := range []Market{MarketKR} {\n\t\thm := s.markets[m]")], [REASONS],
     "검증이 KR 만 봄(r1i6: 판정 judgeState 의 시장 돌기로 옮김)"),
    ("G05", [(VG, "\tfor i := 1; i < len(stateFiles); i++ {\n\t\tif !bytes.Equal(got[i], stored[i]) {\n\t\t\tfirst = i",
              "\tfor i := 2; i < len(stateFiles); i++ {\n\t\tif !bytes.Equal(got[i], stored[i]) {\n\t\t\tfirst = i")], [REASONS],
     "검증이 signals.json 을 안 봄"),
    ("G06", [(VG, "if !json.Valid(stored[i]) {", "if false && !json.Valid(stored[i]) {")], [REASONS],
     "저장본 JSON 아님 가르기 삭제(state_unreadable → state_mismatch)"),
    ("G07", [(ST, RUN_VERIFY, "\tvs, nz, err := verifyState(root, &stamp)\n\tif err == nil && nz == 0 {\n\t\terr = fmt.Errorf(\"empty\")\n\t}\n\tif err != nil {\n\t\treturn fmt.Errorf(\"a233: run refused — %w\", err)\n\t}\n")], [EMPTY],
     "Run 이 단계 0 을 거부"),
    ("G08", [(RC, RC_VERIFY, "\tvs, nz, err := verifyState(state, &stamp)\n\tif err != nil || nz == 0 {")], [E2E],
     "runCommand 가 단계 0 을 거부(빈 상태에서 시작하는 run 전체가 막힘)"),
    ("G09", [(VG, "file, strings.TrimPrefix(path, \".\"), stored, got)", "file, strings.TrimPrefix(path, \".\"), got, stored)")], [REASONS],
     "불일치 목록의 저장값 · 다시 계산한 값 맞바꿈"),
    ("G10", [(VG, "if i == stateDiffMax {", "if i == stateDiffMax+1 {")], [CAP], "목록 상한 경계 +1"),
    ("G11", [(VG, "const stateDiffMax = 20", "const stateDiffMax = 19")], [CAP], "목록 상한 20 → 19"),
    ("G12", [(VG, "stateUnreadable   = \"state_unreadable\"", "stateUnreadable   = \"state_unread\"")], [REASONS], "사유 글자 state_unreadable 바꿈"),
    ("G13", [(VG, "stateMismatch     = \"state_mismatch\"", "stateMismatch     = \"state_mismatched\"")], [REASONS], "사유 글자 state_mismatch 바꿈"),
    ("G14", [(VG, "stateOtherEdition = \"state_other_edition\"", "stateOtherEdition = \"state_other\"")], [REFUSE], "사유 글자 state_other_edition 바꿈"),
    ("G15", [(VG, "\twasText := \"없음(판 기록 전 옛 기록)\"\n", "\tif in.Rules == nil {\n\t\treturn \"\", false\n\t}\n\twasText := \"없음(판 기록 전 옛 기록)\"\n")], [REFUSE, RECOMP], "판 없는 옛 기록을 다른 판으로 안 봄"),
    ("G16", [(VG, "if t, other := otherEditionTail(root, stored[0], cur); other {", "if t, other := otherEditionTail(root, stored[0], cur); false && other {")], [REFUSE], "run 에서도 (갈린 단계에) state_other_edition 을 안 냄"),
    ("G17", [(VG, "filepath.Base(clean)+\"-rules-\"+cur.Edition", "filepath.Base(clean)+\"-new\"")], [REFUSE], "제안 경로에서 판 글자 뺌"),
    ("G18", [(VG, "wasText = was.Edition + \" (sha256 \" + was.SHA256 + \")\"", "wasText = was.Edition")], [REFUSE], "그 단계 판의 sha256 을 안 적음"),
    ("G19", [(VF, "\tif n == 0 {\n\t\treturn 0, errors.New", "\tif false {\n\t\treturn 0, errors.New")], [VEMPTY], "verify 가 단계 0 을 통과시킴"),
    ("G20", [(VG, "\tif len(rows) == 0 {\n\t\tb.WriteString(\"\\n  - (JSON 값은 같고", "\tif false {\n\t\tb.WriteString(\"\\n  - (JSON 값은 같고")], [CAP], "빈 목록 표기 삭제"),
    # ---- 1부: 지수 봉 가드 · 판정 불가 목록 · 리포트 줄
    ("R01", [(RG, "len(bad) > 0 || len(gap) > 0 {", "false && (len(bad) > 0 || len(gap) > 0) {")], [GUARD, BUYS], "가드 삭제"),
    ("R02", [(RG, "len(bad) > 0 || len(gap) > 0 {", "len(bad) > 0 {")], [GUARD, BUYS], "구멍 판정 삭제(malformed 만)"),
    ("R03", [(RG, "len(bad) > 0 || len(gap) > 0 {", "len(gap) > 0 {")], [GUARD, BUYS], "malformed 판정 삭제(구멍만)"),
    ("R04", [(RG, "\t\tif len(bad) > 0 {\n\t\t\tcode = ReasonIndexBarMalformed", "\t\tif len(gap) == 0 {\n\t\t\tcode = ReasonIndexBarMalformed")], [GUARD], "둘 다일 때 missing 이 이김"),
    ("R05", [(GD, "ReasonIndexBarMissing   = \"index_bar_missing\"", "ReasonIndexBarMissing   = \"index_bar_gap\"")], [GUARD], "사유 글자 index_bar_missing 바꿈"),
    ("R06", [(GD, "ReasonIndexBarMalformed = \"index_bar_malformed\"", "ReasonIndexBarMalformed = \"index_bar_bad\"")], [GUARD], "사유 글자 index_bar_malformed 바꿈"),
    ("R07", [(GD, "h.Cmp(l) < 0", "h.Cmp(l) <= 0")], [GUARD], "고가 < 저가 → <=(고가 = 저가를 결함으로)"),
    ("R08", [(GD, "if errH != nil || errL != nil || h.Cmp(l) < 0 {", "if errL != nil || errH == nil && h.Cmp(l) < 0 {")], [GUARD], "고가 해석 실패를 결함으로 안 봄"),
    ("R09", [(GD, "if errH != nil || errL != nil || h.Cmp(l) < 0 {", "if errH != nil || errL == nil && h.Cmp(l) < 0 {")], [GUARD], "저가 해석 실패를 결함으로 안 봄"),
    ("R10", [(GD, "first, last := win[0].date, win[len(win)-1].date", "first, last := win[1].date, win[len(win)-1].date")], [GUARD], "구멍 구간 아래 경계 한 봉 안으로(가장 오래된 봉 바로 뒤 구멍 놓침)"),
    ("R11", [(GD, "first, last := win[0].date, win[len(win)-1].date", "first, last := win[0].date, win[len(win)-2].date")], [GUARD], "구멍 구간 위 경계 한 봉 안으로(마지막 봉 바로 앞 구멍 놓침)"),
    ("R12", [(GD, "if d > first && d < last && !have[d] {", "if d < last && !have[d] {")], [GUARD], "아래 경계 삭제(창 밖 날을 구멍으로)"),
    ("R13", [(GD, "if d > first && d < last && !have[d] {", "if d > first && !have[d] {")], [GUARD], "위 경계 삭제(마지막 봉 뒤를 구멍으로 — 낡음과 겹침)"),
    # R12 · R13 첫 꼴은 first · last 가 안 쓰여 BUILD-FAIL(2026-12-17 첫 판) — 변수를 쓰는 채로 경계만 빼는 꼴로 다시.
    ("R12b", [(GD, "if d > first && d < last && !have[d] {", "if (first != \"\" || true) && d < last && !have[d] {")], [GUARD], "아래 경계 삭제(창 밖 날을 구멍으로) — 빌드되는 꼴"),
    ("R13b", [(GD, "if d > first && d < last && !have[d] {", "if d > first && (last != \"\" || true) && !have[d] {")], [GUARD], "위 경계 삭제(마지막 봉 뒤를 구멍으로) — 빌드되는 꼴"),
    ("R14", [(RG, "indexBarDefects(avail[n-ma200Days:], tradingDays)", "indexBarDefects(avail, tradingDays)")], [GUARD], "창을 200봉이 아닌 전 기록으로"),
    ("R15", [(RG, STALE_BLOCK + GUARD_BLOCK, GUARD_BLOCK + STALE_BLOCK)], [GUARD], "새 판정을 낡음 판정 앞으로"),
    ("R16", [(GD, "ReasonRegimeBarStale, ReasonIndexBarMissing, ReasonIndexBarMalformed}", "ReasonRegimeBarStale, ReasonIndexBarMalformed}")], [ONELIST, BUYS], "판정 불가 목록에서 index_bar_missing 뺌"),
    ("R17", [(GD, "ReasonRegimeBarStale, ReasonIndexBarMissing, ReasonIndexBarMalformed}", "ReasonRegimeBarStale, ReasonIndexBarMissing}")], [ONELIST, BUYS], "판정 불가 목록에서 index_bar_malformed 뺌"),
    ("R18", [(AD, "c.unjudged = regimeUnjudged(r.Code)", "c.unjudged = " + OLD_UNJ)], [ONELIST, BUYS], "newDayCtx 가 목록 대신 옛 두 글자"),
    ("R19", [(RP, "if regimeUnjudged(l.acc.Ledger.Progress[m].Regime.Code) {", "if c := l.acc.Ledger.Progress[m].Regime.Code; c == ReasonMA200Unavailable || c == ReasonRegimeBarStale {")], [RLINE],
     "리포트 머리 판정 불가 일수가 목록 대신 옛 두 글자"),
    ("R20", [(RV4, "if c := l.acc.Ledger.Progress[m].Regime.Code; regimeUnjudged(c) {", "if c := l.acc.Ledger.Progress[m].Regime.Code; c == ReasonMA200Unavailable || c == ReasonRegimeBarStale {")], [RLINE],
     "연속 경고가 목록 대신 옛 두 글자"),
    ("R21", [(RR, P_BAD, "\t\t\tbad := false\n")], [RLINE], "리포트 줄이 malformed 를 안 셈(r1i6: 6번의 새 셈으로 옮김)"),
    ("R22", [(RP, "\tr.indexBarDefectLine(line, perMarket) // 지수 봉 결손 일수(r1i 지적 1) — 0 이어도 냄\n", "")], [RLINE, GOLD], "리포트 줄 호출 삭제"),
    ("R23", [(RR, "if len(days[c]) > 0 {", "if len(days[c]) > 1 {")], [RLINE], "날짜 하나뿐이면 날짜를 안 적음"),
    # ---- r1i 이어 하기: ⑤ 직전 영업일 사슬(chainDays)
    ("C01", [(SO, "\t\tout = append(out, p)\n", "\t\tif cur != s.day {\n\t\t\tout = append(out, p)\n\t\t}\n")], [BACK], "사슬 첫 걸음(P1)을 목록에 안 넣음"),
    ("C01b", [(SO, "\t\t\treturn []string{p}, nil\n", "\t\t\treturn nil, nil\n")], [HOLE, STALEF], "단계 없음 · L >= D 에서 P1 을 안 돌려줌"),
    ("C02", [(SO, "\t\tif p < last {\n", "\t\tif false && p < last {\n")], [REJ], "P_k < L(건너뜀)을 허용"),
    ("C03", [(SO, "if len(out) > maxFillDays {", "if len(out) > maxFillDays+1 {")], [REJ, CAPRUN], "걸음 상한 +1"),
    ("C04", [(SO, "if len(out) > maxFillDays {", "if len(out) > maxFillDays-1 {")], [CALLS], "걸음 상한 -1"),
    ("C05", [(SO, "if !officialValidDate(p) || p >= cur {", "if !officialValidDate(p) || p > cur {")], [REJ], "직전 영업일이 그날과 같으면 통과"),
    ("C05b", [(SO, "if !officialValidDate(p) || p >= cur {", "if !officialValidDate(p) {")], [REJ], "직전 영업일이 그날 이후여도 통과"),
    ("C05c", [(SO, "if !officialValidDate(p) || p >= cur {", "if p >= cur {")], [REJ], "직전 영업일 날짜 검사 삭제"),
    ("C06", [(SO, "\t\tif res.Status != officialStatusOK {\n\t\t\treturn nil, undecidable(", "\t\tif res.Status != officialStatusOK {\n\t\t\treturn out, nil\n\t\t\treturn nil, undecidable(")], [REJ], "사슬 위 지난 날 달력 실패를 삼키고 거기까지로 끝냄"),
    ("C07", [(SO, "\t\tres, err := s.a.Calendar(s.ctx, string(s.m), p)\n\t\tif err != nil {\n\t\t\treturn nil, err", "\t\tres, err := s.a.Calendar(s.ctx, string(s.m), p)\n\t\tif err != nil {\n\t\t\treturn out, nil")], [FAILS], "사슬 위 달력 호출 오류(취소)를 삼킴"),
    ("C08", [(SO, "\t\tif s.a.AuthStopped() {\n\t\t\treturn nil, errors.New", "\t\tif false && s.a.AuthStopped() {\n\t\t\treturn nil, errors.New")], [FAILS], "사슬 위 인증 걸쇠를 안 봄"),
    ("C09", [(SO, "\t\tif sd == nil {\n\t\t\treturn nil, undecidable(\"사슬 위", "\t\tif false && sd == nil {\n\t\t\treturn nil, undecidable(\"사슬 위")], [FAILS], "사슬 위 창 분 경계 검사 삭제"),
    # ---- 거래일 목록 합집합 · 검증 결과 넘김
    ("U01", [(SO, "for _, d := range prev.days {", "for _, d := range prev.days[:0] {")], [CALLS, HOLE], "마지막 단계 저장 목록을 안 합침"),
    ("U02", [(SO, "for _, d := range chain {", "for _, d := range chain[:0] {")], [BACK, STALEF], "사슬의 날을 목록에 안 넣음"),
    ("U03", [(SO, "for _, d := range chain {", "for _, d := range chain[:0] {"), (SO, "for _, d := range prev.days {", "for _, d := range prev.days[:0] {")], [BACK, HOLE, CALLS], "지수 봉 날짜만(옛 동작)"),
    ("V01", [(RC, "day, vs[m])", "day, verifiedMarket{refs: vs[m].refs})")], [HOLE], "run 이 저장 목록을 공급자에 안 넘김"),
    ("V02", [(RC, "day, vs[m])", "day, verifiedMarket{days: vs[m].days})")], [CAPRUN], "run 이 쓴 단계(L)를 공급자에 안 넘김(사슬이 P1 만)"),
    ("V03", [(VG, "prev, lastIn = next, stored[0]", "prev, lastIn = next, []byte(nil)")], [HOLE], "검증이 마지막 단계 목록을 안 돌려줌"),
    ("L01", [(SO, "const tradingDaysUndecidable = \"trading_days_undecidable\"", "const tradingDaysUndecidable = \"trading_days_unknown\"")], [REJ, CAPRUN], "사유 글자 trading_days_undecidable 바꿈"),
    # ---- (3) 다시 계산 실패 분류
    ("K01", [(VG, "if tail, other := otherEditionTail(root, stored[0], cur); other {", "if tail, other := otherEditionTail(root, stored[0], cur); false && other {")], [RECOMP], "다시 계산 실패를 늘 state_unreadable 로(옛 동작)"),
    ("K02", [(VG, "\t\tif *was == *cur {\n\t\t\treturn \"\", false", "\t\tif false {\n\t\t\treturn \"\", false")], [RECOMP, REFUSE], "같은 판도 다른 판으로"),
    ("K04", [(VG, "(in.Rules != nil && checkRulesStamp(in.Rules, \"\", \"\", \"\") != nil)", "false")], [RECOMP], "판 모양 틀림을 다른 판으로"),
    ("K05", [(VG, "fmt.Errorf(\"%s: %s %s: 다시 계산 실패: %w%s\", stateOtherEdition", "fmt.Errorf(\"%s: %s %s: %w%s\", stateOtherEdition")], [RECOMP], "다른 판 분류에서 「다시 계산 실패」 를 뺌"),
]
M += [
    # ---- r1i6: report 진입 조건(사람 조건 넷) · 6번 겹친 날
    ("P01", [(RCMD, P_VERIFY, "")], [RREFUSE, RSHAPE], "report 가 검증을 건너뜀"),
    # P01 첫 꼴은 fmt 가 안 쓰여 BUILD-FAIL(2026-12-17 r1i6 판) — fmt 를 쓰는 채로 검증만 빼는 꼴로 다시.
    ("P01b", [(RCMD, P_VERIFY, "\t_ = fmt.Errorf\n")], [RREFUSE, RSHAPE], "report 가 검증을 건너뜀 — 빌드되는 꼴"),
    ("P02", [(RCMD, "; err != nil {\n\t\treturn fmt.Errorf(\"a233: report refused", "; false && err != nil {\n\t\treturn fmt.Errorf(\"a233: report refused")], [RREFUSE, RSHAPE], "검증 오류를 무시하고 그림"),
    ("P03", [(RCMD, P_VERIFY, ""), (RCMD, P_DRAW, P_DRAW + P_VERIFY)], [RREFUSE, RSHAPE], "그린 뒤에 검증(쓰기 전 거부는 남음)"),
    ("P04", [(RCMD, P_TRACE, P_TRACE + "\ts = readState(state)\n")], [RNOREREAD, RSHAPE], "검증 뒤 디스크를 다시 읽어 그림"),
    ("P05", [(RCMD, "\t\treturn fmt.Errorf(\"a233: report refused — %w\", err)\n", "\t\tif out, derr := drawReport(s, asOf); derr == nil {\n\t\t\t_, _ = io.WriteString(stdout, out)\n\t\t}\n\t\treturn fmt.Errorf(\"a233: report refused — %w\", err)\n")],
     [RREFUSE], "거부하면서 stdout 에 씀"),
    ("P06", [(RCMD, "judgeState(s, nil)", "judgeState(r1iUpTo(s, asOf), nil)"), (RCMD, "\treturn err\n}\n", "\treturn err\n}\n" + P_UPTO)], [RREFUSE, RSHAPE], "기준일까지만 검증"),
    ("P07", [(RCMD, "\treturn err\n}\n", "\treturn err\n}\n\n// reportSide 는 변이 전용 옆문.\nfunc reportSide(s heldState) string {\n\tout, _ := drawReport(s, \"\")\n\treturn out\n}\n")], [RSINGLE], "둘째 생산 호출(옆문)"),
    ("P08", [(RCMD, "import (\n\t\"fmt\"\n\t\"io\"\n)", "import (\n\t\"fmt\"\n\t\"io\"\n\t\"os\"\n)"),
             (RCMD, "; err != nil {\n\t\treturn fmt.Errorf(\"a233: report refused", "; err != nil && os.Getenv(\"A233_SKIP_VERIFY\") == \"\" {\n\t\treturn fmt.Errorf(\"a233: report refused")], [RSHAPE], "환경변수로 검증을 끔"),
    ("P09", [(RT, P_HELPER, "func Report(root, asOf string) (string, error) {\n\treturn drawReportCopy(readState(root), asOf)\n}\n\n// drawReportCopy 는 변이 전용 — 시험만 부르는 다른 그리기 함수.\nfunc drawReportCopy(s heldState, asOf string) (string, error) {\n\treturn drawReport(s, asOf)\n}\n")],
     [RHELPER], "시험 진입점이 다른 그리기 함수를 부름(조건 4)"),
    ("P10", [(RP, "\t\t\tfiles := st.files\n", "\t\t\tfiles, err := readStage(ref)\n\t\t\tif err != nil {\n\t\t\t\treturn \"\", err\n\t\t\t}\n")], [RNODISK, RNOREREAD], "그리기 안에서 readStage 를 되살림"),
    ("P11", [(RR, P_MISS, "\t\t\tmiss := g.Code == ReasonIndexBarMissing\n"), (RR, P_BAD, "\t\t\tbad := g.Code == ReasonIndexBarMalformed\n")], [OVERLAP], "6번: 겹친 날을 코드로만 셈(옛 셈)"),
    ("P12", [(RR, "\t\tif overlap > 0 {", "\t\tif overlap >= 0 {")], [OVERLAP, RLINE], "6번: 겹친 날 0 에도 꼬리를 붙임"),
    ("P13", [(RP, "\t\thm := s.markets[m]\n\t\tif hm.err != nil {\n\t\t\treturn \"\", hm.err", "\t\thm := s.markets[m]\n\t\tif false && hm.err != nil {\n\t\t\treturn \"\", hm.err")], [RDRAWERR], "그리기가 시장 목록 실패를 무시"),
    ("P14", [(RP, "\t\t\tif st.err != nil {\n\t\t\t\treturn \"\", fmt.Errorf(\"report:", "\t\t\tif false && st.err != nil {\n\t\t\t\treturn \"\", fmt.Errorf(\"report:")], [RDRAWERR], "그리기가 단계 읽기 실패를 무시"),
    ("P15", [(RP, "\t\t\tref := st.ref\n\t\t\tif ref.day > asOf {\n\t\t\t\tbreak\n\t\t\t}\n\t\t\tif st.err != nil {", "\t\t\tref := st.ref\n\t\t\tif st.err != nil {\n\t\t\t\treturn \"\", st.err\n\t\t\t}\n\t\t\tif ref.day > asOf {\n\t\t\t\tbreak\n\t\t\t}\n\t\t\tif st.err != nil {")], [RDRAWERR], "그리기가 기준일 뒤 단계의 읽기 실패도 봄"),
    ("P16", [(VG, "\t\thm := heldMarket{err: err}\n", "\t\thm := heldMarket{}\n\t\t_ = err\n")], [RDRAWERR], "읽기가 시장 목록 실패를 버림(판정 · 그리기 둘 다 못 봄)"),
    ("P17", [(RCMD, "\"a233: report refused — %w\"", "\"a233: report — %w\"")], [RREFUSE], "거부 머리 글자 바꿈"),
]
# ---- r1i8: 리포트 쓰기 실패(사람 회신 2026-12-17 Q6 → 1번) — need 는 전부 쓰기 실패 시험 하나.
RWRITE = "TestR1iReportWriteFailureIsFailure"
P_WRITE = "\t_, err = io.WriteString(stdout, out)\n\treturn err\n"
M += [
    ("P18", [(RCMD, P_WRITE, "\t_, _ = io.WriteString(stdout, out)\n\treturn nil\n")], [RWRITE], "쓰기 오류를 버림(Q6 와 같은 뜻)"),
    # errors 를 들이지 않고 fmt 로 — import 를 안 바꿔 빌드되는 꼴 하나로 둠.
    ("P19", [(RCMD, P_WRITE, "\tif _, err = io.WriteString(stdout, out); err != nil {\n\t\treturn fmt.Errorf(\"report failed\")\n\t}\n\treturn nil\n")], [RWRITE], "쓰기 오류를 뜻 없는 다른 오류로(무엇이 실패했는지 사라짐)"),
    ("P20", [(RCMD, P_WRITE, "\tif _, err = io.WriteString(stdout, out); err != nil {\n\t\t_, err = io.WriteString(stdout, out)\n\t}\n\treturn err\n")], [RWRITE], "쓰기에 실패하면 다시 한 번 씀"),
    ("P21", [(RCMD, P_WRITE, "\tn, err := io.WriteString(stdout, out)\n\tif n > 0 {\n\t\treturn nil\n\t}\n\treturn err\n")], [RWRITE], "한 바이트라도 썼으면 성공으로 봄"),
    ("P22", [("cli.go", "\t\terr = reportCommand(state, asOf, stdout)\n", "\t\tif rerr := reportCommand(state, asOf, stdout); rerr != nil {\n\t\t\tfmt.Fprintln(stderr, \"a233-lane-paper-compare:\", rerr)\n\t\t\treturn 0\n\t\t}\n")],
     [RWRITE], "cli 가 report 오류를 stderr 에 쓰되 rc 0"),
]
M = [(mid, ops, need, desc) for mid, ops, need, desc in M]


def ops_check(base, ops):
    for f, old, new in ops:
        n = open(os.path.join(base, f), encoding="utf-8").read().count(old)
        if n != 1 or old == new:
            return f"{f} matches {n}: {old[:60]!r}"
    return None


def apply(m):
    mid, ops, _, _ = m
    base = ns["MUT"]
    bad = ops_check(base, ops)
    if bad:
        return f"{mid} {bad}"
    for f, old, new in ops:
        p = os.path.join(base, f)
        s = open(p, encoding="utf-8").read()
        open(p, "w", encoding="utf-8").write(s.replace(old, new))
    return None


# 판 전용 go 빌드 캐시 자리(저장소 밖 — 워크트리들의 부모 폴더). 이름 = <트리 SHA 12자>-<시작 시각>-<pid>.
GC_BASE = os.path.join(os.path.dirname(ROOT), ".a233-mut-gocache")
GC_NAME = re.compile(r"^[0-9a-f]{12,40}-\d{8}T\d{6}-(\d+)$")


def gc_alive(pid):
    # 「살아 있는 판」 = /proc/<pid>/cmdline 이 있고 mutate.py 가 들어 있음(구현자 · Manager 하네스 모두 그 파일 이름).
    try:
        return b"mutate.py" in open(f"/proc/{pid}/cmdline", "rb").read()
    except OSError:
        return False


def gc_stale_verdict(name, alive):
    # 찌꺼기 판정만(자기 점검이 따로 부름): 이름 · 살아 있음 판정 함수 → remove(죽은 판) / keep(살아 있는 판) / skip(모양이 다름).
    m = GC_NAME.match(name)
    if not m:
        return "skip"
    return "keep" if alive(int(m.group(1))) else "remove"


def rm_note(p, what):
    # 지우기 — 없으면 None, 실패는 삼키지 않고 찍을 한 줄을 돌려줌(찍기는 부른 쪽이 지우기를 다 마친 뒤에).
    try:
        shutil.rmtree(p)
    except FileNotFoundError:
        pass
    except OSError as e:
        return f"CLEANUP-FAILED {what} {p}: {e}"
    return None


def say(lines):
    # 정리 끝의 찍기 — stdout 이 끊겼으면(세션 종료로 읽는 쪽이 사라짐 · 2026-12-17 23:24 실측) stderr 로, 그것도 끊겼으면 버림.
    for l in lines:
        for f in (sys.stdout, sys.stderr):
            try:
                print(l, file=f, flush=True)
                break
            except OSError:
                continue


def dir_gb(p):
    n = 0
    for dp, _, fns in os.walk(p):
        for f in fns:
            try:
                n += os.lstat(os.path.join(dp, f)).st_blocks * 512
            except OSError:
                pass
    return round(n / 1e9, 2)


def disk_free():
    # 세 자리의 여유(GB, 소수 한 자리): 판 전용 go 빌드 캐시가 놓이는 드라이브 · 임시 폴더 · 워크트리 루트 — 어느 하나가 차면 빌드 실패가 「CAUGHT」 로 읽힐 수 있음.
    out = {}
    for k, p in (("gocache", GC_BASE if os.path.isdir(GC_BASE) else os.path.dirname(GC_BASE)), ("tmp", tempfile.gettempdir()), ("root", ROOT)):
        st = os.statvfs(p)
        out[k] = round(st.f_bavail * st.f_frsize / 1e9, 1)
    return out


def disk_fmt(f):
    return " ".join(f"{k}={v}" for k, v in f.items())


def disk_refuse(n, free, min_gb):
    # 문턱 판정만(자기 점검이 따로 부름): 고른 변이 수 · 세 수치 → 거절 문구(막지 않으면 None).
    if n >= DISK_LONG_RUN and min(free.values()) < min_gb:
        return (f"disk below {min_gb} GB for a run of {n} mutations ({disk_fmt(free)}) — "
                "`go clean -cache` 로 비운 뒤(도는 빌드 · 변이 없음 확인) 다시 재고 시작")
    return None


def disk_selfcheck():
    # 표: (고른 수, gocache, tmp, root, 문턱) → 거절 여부. 바닥 판정(2 GB)도 같이.
    rows = [(19, 100.0, 100.0, 100.0, 100000.0, False), (20, 100.0, 100.0, 100.0, 100000.0, True),
            (0, 1.0, 1.0, 1.0, 20.0, False), (19, 1.0, 1.0, 1.0, 20.0, False), (20, 20.0, 20.0, 20.0, 20.0, False),
            (20, 19.9, 25.0, 25.0, 20.0, True), (20, 25.0, 19.9, 25.0, 20.0, True), (20, 25.0, 25.0, 19.9, 20.0, True),
            (86, 25.0, 25.0, 25.0, 20.0, False), (86, 25.0, 25.0, 25.0, 30.0, True)]
    bad = 0
    print("n | gocache | tmp | root | min_gb | 거절 | 기대")
    for n, g, t, r, mg, want in rows:
        got = disk_refuse(n, {"gocache": g, "tmp": t, "root": r}, mg) is not None
        bad += got != want
        print(f"{n} | {g} | {t} | {r} | {mg} | {got} | {want}{'' if got == want else '  ← 어긋남'}")
    for lo, want in ((1.9, True), (2.0, False), (0.0, True)):
        got = lo < DISK_FLOOR_GB
        bad += got != want
        print(f"바닥: 최솟값 {lo} < {DISK_FLOOR_GB} → 무효 {got} | 기대 {want}{'' if got == want else '  ← 어긋남'}")
    # 캐시 찌꺼기 판정 — 지어낸 살아 있음(pid 111 만 살아 있음)으로 세 갈래, 그리고 실제 gc_alive 를 세 pid 로.
    fake = lambda pid: pid == 111
    for name, want in (("0123456789ab-20261217T220000-111", "keep"), ("0123456789ab-20261217T220000-222", "remove"),
                       ("junk", "skip"), ("0123456789ab-20261217T220000-x1", "skip"), ("0123456789ab-20261217-222", "skip"),
                       ("a233-r1i-cache", "skip")):
        got = gc_stale_verdict(name, fake)
        bad += got != want
        print(f"캐시 찌꺼기: {name} → {got} | 기대 {want}{'' if got == want else '  ← 어긋남'}")
    pid_max = int(open("/proc/sys/kernel/pid_max").read())
    for pid, want in ((os.getpid(), True), (1, False), (pid_max, False)):  # 자기(mutate.py) · init · 있을 수 없는 pid
        got = gc_alive(pid)
        bad += got != want
        print(f"살아 있음: pid {pid} → {got} | 기대 {want}{'' if got == want else '  ← 어긋남'}")
    print("disk-selfcheck 어긋남", bad)
    sys.exit(1 if bad else 0)


def main():
    only = set(sys.argv[2:])
    n_sel = sum(1 for m in M if not only or m[0] in only)
    d_start = disk_free()
    print(f"DISK start {disk_fmt(d_start)}", flush=True)
    refuse = disk_refuse(n_sel, d_start, DISK_MIN_GB)
    if refuse:
        sys.exit(refuse)  # 사본 · 대조군 전에 끝냄 — 하네스는 캐시를 스스로 지우지 않음(다른 세션 빌드를 깰 수 있음)
    d_min = dict(d_start)

    def disk_mark():
        # 여유는 변이와 변이 사이에서만 잼 — go test 도중 찼다가 풀린 것은 못 봄(사람이 받아들인 한계, 2026-12-17 21:58). 판 시작 · 끝 여유를 남기는 것은 유지.
        now = disk_free()
        for k, v in now.items():
            d_min[k] = min(d_min[k], v)
        return now

    def disk_tail(now):
        return f" | DISK start {disk_fmt(d_start)} · min {disk_fmt(d_min)} · now {disk_fmt(now)}"

    stale = [d for d in os.listdir(os.path.join(ROOT, "tools")) if d.startswith(ns["STALE_PREFIX"])]
    if stale:
        sys.exit(f"stale mutation copies under tools/: {stale} — remove them first")
    # 죽은 판의 캐시 찌꺼기만 지움 — 살아 있는 판(다른 워크트리의 판 포함)의 캐시를 지우면 그 판의 빌드가 깨져 거짓 판정이 남.
    for name in sorted(os.listdir(GC_BASE)) if os.path.isdir(GC_BASE) else []:
        v = gc_stale_verdict(name, gc_alive)
        if v == "remove":
            print(rm_note(os.path.join(GC_BASE, name), "GOCACHE-STALE") or f"GOCACHE-STALE removed {name}", flush=True)
        elif v == "skip":
            print(f"GOCACHE-STALE skipped {name}", flush=True)

    def on_signal(signum, _frame):
        # SIGTERM · SIGHUP 을 SystemExit 로 바꿔 finally(캐시 · 사본 정리)가 돌게 함. 도는 go test 는 subprocess.run 이 죽임.
        raise SystemExit(f"signal {signal.Signals(signum).name} — 판 중단(정리 뒤 끝냄)")

    signal.signal(signal.SIGTERM, on_signal)
    signal.signal(signal.SIGHUP, on_signal)
    sha = subprocess.run(["git", "-C", ROOT, "rev-parse", "--short=12", "HEAD"], capture_output=True, text=True, check=True).stdout.strip()
    gc = os.path.join(GC_BASE, f"{sha}-{time.strftime('%Y%m%dT%H%M%S')}-{os.getpid()}")
    try:
        os.makedirs(gc)
        os.environ["GOCACHE"] = gc  # 공용 하네스 run() 은 env 를 안 넘겨 이 환경을 물려줌(systemd-run --scope · rtk proxy 도 물려줌 — 아래에서 확인)
        child = subprocess.run(ns["MEMCAP"] + ["rtk", "proxy", "go", "env", "GOCACHE"], capture_output=True, text=True).stdout.strip()
        print(f"GOCACHE {gc} (자식 go env GOCACHE={child})", flush=True)
        if child != gc:
            sys.exit("자식 go 가 전용 캐시를 안 씀 — stop")
        start = digest()
        print(f"SOURCE sha256 {start}", flush=True)
        ns["fresh"]()
        v, d = ns["run"]()
        print(f"CONTROL (무변이) {v} {d}", flush=True)
        if v != "SURVIVED":
            sys.exit("control not GREEN — stop" + disk_tail(disk_mark()))
        tally = {}
        done = 0
        for m in M:
            if only and m[0] not in only:
                continue
            ns["fresh"]()
            bad = apply(m)
            if bad:
                v, d = "NOT_APPLIED", [bad]
            else:
                v, d = ns["run"]()
                if v == "CAUGHT":
                    if any(x.startswith("PANIC") for x in d):
                        v = "CAUGHT-PANIC"
                    elif not set(m[2]) <= set(d):
                        v = "CAUGHT-OTHER"
            tally[v] = tally.get(v, 0) + 1
            print(f"{m[0]} {v} | {m[3]} | need {', '.join(m[2])} | 잡은 시험: {', '.join(x for x in d if '/' not in x) if d else '-'}", flush=True)
            done += 1
            now = disk_mark()
            if done % 10 == 0:
                print(f"DISK after-{done} {disk_fmt(now)}", flush=True)
        ns["fresh"]()
        v, d = ns["run"]()
        print(f"CONTROL-END (무변이) {v} {d}", flush=True)
        now = disk_mark()
        print(f"DISK end {disk_fmt(now)}", flush=True)
        print(f"DISK min {disk_fmt(d_min)}", flush=True)
        if v != "SURVIVED":
            sys.exit("end control not GREEN — results invalid" + disk_tail(now))
        if min(d_min.values()) < DISK_FLOOR_GB:
            sys.exit(f"disk fell below {DISK_FLOOR_GB} GB during the run — results invalid" + disk_tail(now))
        end = digest()
        print(f"SOURCE sha256 {end} {'unchanged' if end == start else 'CHANGED — results invalid'}", flush=True)
        if end != start:
            sys.exit("source package changed during the run")
        print("합계", " · ".join(f"{k} {v}" for k, v in sorted(tally.items())))
    finally:
        for s in (signal.SIGTERM, signal.SIGHUP, signal.SIGINT):
            signal.signal(s, signal.SIG_IGN)  # 정리 도중 신호로 정리가 끊기지 않게
        # 지우기를 모두 끝낸 뒤에 찍음 — 찍기가 끊긴 stdout 에서 BrokenPipeError 를 내도 캐시가 남지 않게(r1i9 실측: 찍기가 먼저면 남음).
        size = dir_gb(gc) if os.path.isdir(gc) else None
        notes = [rm_note(ns["MUT"], "copy"), rm_note(gc, "GOCACHE")]
        say(([f"GOCACHE size={size}"] if size is not None else []) + [n for n in notes if n])


if DISK_SELFCHECK:
    disk_selfcheck()
if DRY:
    bad = 0
    for m in M:
        b = ops_check(PKG, m[1])
        if b:
            bad += 1
            print("ANCHOR", m[0], b)
    print("dry: r1i 변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
main()
