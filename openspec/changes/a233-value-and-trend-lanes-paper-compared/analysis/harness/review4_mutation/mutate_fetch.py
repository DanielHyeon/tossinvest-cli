#!/usr/bin/env python3
"""백테스트 일봉 받기 묶음(tasks 3.13 뒤 절반 — design D10 148)의 변이 목록.

쓰는 법: python3 -I mutate_fetch.py <분리 워크트리 루트> <기대 HEAD sha> [id ...]

틀(대조군 앞뒤 · 원복 sha256 대조 · 판정)은 옆 파일 mutate.py 의 것을 그대로 쓰고 목록만 바꾼다(-I 라 경로로 직접 싣는다).
F01 ~ F39 는 시험을 쓰기 전에 정한 목록이다(D10 148 「변이 목록」 — 문 14 · 재시도 9 · 체크포인트 6 · 입력 5 · 명령 5, 순서 그대로).
한 항목이 여러 자리면 a · b … 로 나눴다. F40 부터는 구현 뒤에 더했다. 앵커는 모두 구현 뒤에 적었다.
need 가 빈 항목은 어느 시험이 잡는지 미리 정하지 않은 것이다(판정이 「측정 — 잡힘」 으로 찍힌다).
첫 판(eebf0dbd2, 85개)에서 14개가 살아남았다: F07 · F45a · F45b · F46 · F47 · F48 · F49 · F52 · F53 · F55b · F57 · F60 · F61 · F62.
그 열넷은 시험을 더해 닫았고(F45 는 생산 코드도 고침) need 에 그 시험 이름을 적었다 — 재실행은 이 열넷만 id 로 준다.
"""
import importlib.util
import os

_spec = importlib.util.spec_from_file_location("r4", os.path.join(os.path.dirname(os.path.abspath(__file__)), "mutate.py"))
r4 = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(r4)

# 변이마다 도구 시험 전체(약 4분)를 돌리면 80여 개에 다섯 시간이 넘는다. 변이 · 대조군 모두 받기 시험과 받기 자리를 고정한 시험만 돌린다.
# 시험 전체는 같은 HEAD 에서 따로 돌렸다(커밋 메시지). 좁힌 탓에 「다른 시험도 같이 깨졌는가」 는 이 판의 출력에 안 나온다.
RUN = ("^(TestFetch|TestBacktestReachOffline|TestBacktestReportHead|TestOfficialOpenReachedOnlyThroughRecorder"
       "|TestOfficialCallCapComesFromMaxCallsFlag|TestR1iReportVerifyCannotBeDisabled)")
_sh = r4.sh


def _narrow_sh(root, cmd, timeout=1200):
    if cmd[:4] == ["go", "test", "-count=1", "-json"]:
        cmd = cmd[:4] + ["-run", RUN] + cmd[4:]
    return _sh(root, cmd, timeout)


r4.sh = _narrow_sh

GATE, RUNF, CMD = "backtest_fetch_gate.go", "backtest_fetch.go", "backtest_fetch_cmd.go"
# 한도 헤더 읽기(fetchReadLimits)는 전송 계측과 같이 쓰려고 받기 파일 밖으로 옮겼다(D10 149 — 본문 그대로). F08a ~ F09 의 대상 파일만 바뀐다.
LIMF = "ratelimit_header.go"

T_CAP = ["TestFetchGateDailyCap"]
T_FIRST = ["TestFetchGateWritesCallBeforeSending"]
T_401 = ["TestFetchGate401StopsEverything"]
T_TOKEN = ["TestFetchGateTokenFailureStops"]
T_LIMITS = ["TestFetchReadLimits"]
T_KNOWN = ["TestFetchPacingKnownLimit"]
T_UNKNOWN = ["TestFetchPacingUnknownLimit"]
T_429 = ["TestFetchRetry429KnownLimit"]
T_LADDER = ["TestFetchRetryLadder"]
T_FAIL = ["TestFetchFailuresSkipAndStop"]
T_RESUME = ["TestFetchResumeSkipsLedgerPages"]
T_BOUNDS = ["TestFetchPageBounds"]
T_SUM = ["TestFetchCheckpointIntegrity"]
T_INPUTS = ["TestFetchBuildsInputsForBacktest"]
T_PLAN = ["TestFetchPlanFromUniverse"]
T_CMD = ["TestFetchCommandGuards"]
T_TORN = ["TestFetchLedgerTornTail"]
T_BAD = ["TestFetchPlanRejectsBadPlans"]
T_REACH = ["TestFetchReachIsSeparate"]

MARSH = "\tline, err := json.Marshal(fetchCall{At: now.In(kst).Format(time.RFC3339), Market: string(g.market), RunID: g.runID, Endpoint: name})\n"
WRITE = "\tif err == nil {\n\t\t_, err = g.calls.Write(append(line, '\\n'))\n\t}\n\tif err == nil {\n\t\terr = g.calls.Sync()\n\t}\n"
LEDGER = "\tif err != nil {\n\t\tg.stop = fetchStopLedger\n\t\treturn refuse(g.stop)\n\t}\n"
SEND = "\tg.used++\n\tg.sent++\n\tg.last = fetchSeen{}\n\tresp, err := g.next.RoundTrip(req)\n\tg.lastAt = g.now()\n"
# 보낸 뒤에 적음: 순서만 바꿈(못 적으면 멈추는 것은 그대로 — 다만 이미 보낸 뒤).
SEND_FIRST = (SEND + MARSH.replace("line, err :=", "line, werr :=")
              + WRITE.replace("err", "werr") + LEDGER.replace("err != nil", "werr != nil"))

LADDER_END = ("\t\t\tif rung == len(fetchBackoff) {\n\t\t\t\tif got.code == http.StatusForbidden {\n\t\t\t\t\treturn nil, \"\", fetchStop403, nil\n\t\t\t\t}\n"
              "\t\t\t\treturn nil, \"\", fetchStop429, nil\n\t\t\t}\n\t\t\twait = fetchBackoff[rung]\n")
STORE = ("\t\tpath := r.pagePath(name, p)\n\t\terr = os.MkdirAll(filepath.Dir(path), 0o700)\n\t\tif err == nil {\n\t\t\terr = fetchWriteFile(path, body)\n\t\t}\n"
         "\t\tif err != nil {\n\t\t\treturn \"\", \"\", fmt.Errorf(\"a233: backtest-fetch: 쪽 저장 실패: %w\", err)\n\t\t}\n")
PAGELINE = ("\t\tif err := r.line(fetchLine{Kind: \"page\", Symbol: name, Page: p, SHA256: fetchSum(body), Bars: len(pg.bars), Terminal: pg.terminal}); err != nil {\n"
            "\t\t\treturn \"\", \"\", err\n\t\t}\n")
MISSING = "\t\tin.Missing = append(in.Missing, BacktestMissing{Symbol: sym, From: first, To: to, Reason: why})\n"
ROOT = "\troot := vals[\"--root\"]\n\tif root == \"\" {\n"
SHAPE = "reviewed function shape changed: " + r4.TOOL + "backtest_fetch_gate.go|fetchGate|RoundTrip"


def paced(sig):
    """fetchPaced 의 한 메서드에서 간격 대기를 지움(앵커는 메서드 머리 + 대기 줄)."""
    old = sig + " {\n\tif err := p.g.wait(ctx); err != nil {\n"
    return old, sig + " {\n\tif err := error(nil); err != nil {\n"


P_CANDLES = paced("func (p fetchPaced) Candles(ctx context.Context, symbol, interval string, count int, before string, adjusted bool) (domain.Chart, error)")
P_INDEX = paced("func (p fetchPaced) MarketIndicatorCandles(ctx context.Context, symbol, interval string, count int, before string) (domain.MarketIndicatorCandles, error)")
P_LISTED = paced("func (p fetchPaced) ListedStocks(ctx context.Context, q official.ListedStocksQuery) ([]official.ListedStock, error)")
P_DETAILS = paced("func (p fetchPaced) StockDetails(ctx context.Context, symbols []string) ([]official.StockDetail, error)")
P_PRICES = paced("func (p fetchPaced) Prices(ctx context.Context, symbols []string) ([]domain.Quote, error)")

r4.M = [
    # ── 문(시험 전에 정한 14) ──
    ("F01", "tool", GATE, "\tif g.used >= fetchDailyCap {\n", "\tif false && g.used >= fetchDailyCap {\n", T_CAP, "하루 상한 검사 삭제"),
    ("F02", "tool", CMD, "\tg.used = fetchCountDay(callLines, g.day) // ", "\tg.used = 0 * fetchCountDay(callLines, g.day) // ", T_CAP, "기존 원장 줄을 안 셈"),
    ("F03", "tool", RUNF, "if err != nil || at.In(kst).Format(time.DateOnly) == day {", "if err != nil || at.In(kst).Format(time.DateOnly) != \"\" {", T_CAP, "다른 날짜 줄까지 셈"),
    ("F04", "tool", GATE, MARSH + WRITE + LEDGER + SEND, SEND_FIRST, T_FIRST, "호출 줄을 보낸 뒤에 적음"),
    ("F05", "tool", GATE, LEDGER, LEDGER.replace("if err != nil", "if false && err != nil"), T_FIRST, "원장 쓰기 실패에도 보냄"),
    ("F06", "tool", GATE, "\t\t\tg.stop = fetchStop401\n", "\t\t\t_ = fetchStop401\n", T_401, "401 걸쇠 삭제"),
    ("F07", "tool", GATE, "\t\t\tg.stop = fetchStopToken\n", "\t\t\t_ = fetchStopToken\n", T_TOKEN, "토큰 실패 걸쇠 삭제(문 쪽)"),
    ("F08a", "tool", LIMF, "\t\tif err != nil || n < 0 {\n\t\t\treturn fetchLimits{}\n\t\t}\n", "\t\tif err != nil || n < 0 {\n\t\t\tn = 1\n\t\t}\n", T_LIMITS, "헤더 하나 빠져도 「앎」(빠진 값을 1 로 침)"),
    ("F08b", "tool", LIMF, "\t\tif err != nil || n < 0 {\n", "\t\tif err != nil {\n", T_LIMITS, "음수 헤더 받음"),
    ("F08c", "tool", LIMF, "\tif v[0] < 1 {\n", "\tif v[0] < 0 {\n", T_LIMITS, "Limit 0 받음"),
    ("F09", "tool", LIMF, "\t\tn, err := strconv.Atoi(h.Get(name))\n", "\t\tf, err := strconv.ParseFloat(h.Get(name), 64)\n\t\tn := int(f)\n", T_LIMITS, "정수 아닌 헤더 받음"),
    ("F10", "tool", GATE, "\t\tbase = 2 * time.Second / time.Duration(g.minLimit)\n", "\t\tbase = 1 * time.Second / time.Duration(g.minLimit)\n", T_KNOWN, "간격을 1 ÷ Limit 로"),
    ("F11", "tool", GATE, "\tif l.remaining == 0 {\n", "\tif false && l.remaining == 0 {\n", T_KNOWN, "Remaining 0 에 안 쉼"),
    ("F12", "tool", GATE, "const fetchUnknownInterval = time.Second\n", "const fetchUnknownInterval = 0 * time.Second\n", T_UNKNOWN, "미상 간격 0"),
    ("F13", "tool", GATE, "\tif g.mode == fetchModeUnknown {\n\t\treturn\n\t}\n", "\tif !l.ok {\n\t\treturn\n\t}\n", T_UNKNOWN, "미상에서 앎으로 되돌아감"),
    ("F14", "tool", GATE, "\tif g.minLimit == 0 || l.limit < g.minLimit {\n", "\tif true || l.limit < g.minLimit {\n", T_KNOWN, "가장 작은 Limit 대신 마지막 Limit"),
    # ── 재시도(9) ──
    ("F15", "tool", RUNF, "\t\t\twait = got.lim.reset\n", "\t\t\twait = 0 * got.lim.reset\n", T_429, "Reset 만큼 안 쉼"),
    ("F16", "tool", RUNF, "\t\t\tif hits++; hits == fetch429Limit {\n", "\t\t\tif hits++; hits == fetch429Limit+1 {\n", T_429, "연속 429 를 세 번에서 안 멈춤(네 번째에 멈춤)"),
    ("F17", "tool", RUNF, "var fetchBackoff = []int{1, 2, 4, 8, 16, 32, 60}\n", "var fetchBackoff = []int{1, 2, 4, 8, 16, 32, 64}\n", T_LADDER, "사다리 값 변경(60 상한 삭제)"),
    ("F18", "tool", RUNF, LADDER_END, LADDER_END.replace("rung == len(fetchBackoff) {", "rung == len(fetchBackoff)+3 {").replace("fetchBackoff[rung]", "fetchBackoff[min(rung, len(fetchBackoff)-1)]"), T_LADDER, "사다리 끝에서 안 멈춤(세 번 더 감)"),
    ("F19", "tool", RUNF, "\t\t\t\t\treturn nil, \"\", fetchStop403, nil\n", "\t\t\t\t\treturn nil, \"\", fetchStop429, nil\n", T_LADDER, "403 멈춤을 stopped_429 로"),
    ("F20", "tool", RUNF, "\t\t\t\tr.g.slow *= 2 // ", "\t\t\t\tr.g.slow *= 1 // ", [], "회복 뒤 간격 두 배 삭제"),
    ("F21", "tool", RUNF, "\t\tcase got.code == http.StatusForbidden || got.code == http.StatusTooManyRequests:\n", "\t\tcase got.code == http.StatusForbidden || got.code == http.StatusTooManyRequests || got.code >= 500:\n", T_FAIL, "5xx 를 재시도"),
    ("F22", "tool", RUNF, "\t\tif streak++; streak == fetchFailStreak {\n", "\t\tif streak++; false && streak == fetchFailStreak {\n", T_FAIL, "연속 세 종목 실패에 안 멈춤"),
    ("F23", "tool", RUNF, "\tcase why != \"\":\n\t\treturn fetchStopIndex, nil // ", "\tcase false && why != \"\":\n\t\treturn fetchStopIndex, nil // ", T_FAIL, "지수 실패에 안 멈춤"),
    # ── 체크포인트(6) ──
    ("F24", "tool", RUNF, "\thave := r.stored(name)\n\tif r.complete(have) {\n", "\thave := r.stored(name)[:0]\n\tif r.complete(have) {\n", T_RESUME, "원장에 있는 쪽을 다시 요청"),
    ("F25", "tool", RUNF, "\t\tif err != nil || fetchSum(body) != l.SHA256 {\n", "\t\tif err != nil {\n", T_SUM, "해시 대조 삭제"),
    ("F26", "tool", RUNF, STORE + PAGELINE, PAGELINE.replace("if err := r.line", "if err = r.line") + STORE, [], "원장 줄을 파일보다 먼저 씀"),
    ("F27a", "tool", RUNF, "\t\tbefore, prevAt = pg.next, nextAt\n", "\t\tbefore, prevAt = \"\", nextAt\n", [], "다음 쪽 커서를 안 넘김(같은 실행)"),
    ("F27b", "tool", RUNF, "\t\tbefore, prevAt = have[n-1].page.next, have[n-1].nextAt\n", "\t\tbefore, prevAt = \"\", have[n-1].nextAt\n", T_RESUME, "다음 쪽 커서를 안 넘김(이어받기)"),
    ("F28a", "tool", RUNF, "\t\tif pg.terminal {\n\t\t\tbreak\n\t\t}\n\t\tbefore, prevAt = pg.next, nextAt\n", "\t\tif false && pg.terminal {\n\t\t\tbreak\n\t\t}\n\t\tbefore, prevAt = pg.next, nextAt\n", T_BOUNDS, "이력 끝 쪽 뒤에도 요청(같은 실행)"),
    ("F28b", "tool", RUNF, "\treturn n > 0 && (n == r.plan.Pages || pages[n-1].page.terminal)\n", "\treturn n > 0 && (n == r.plan.Pages)\n", T_BOUNDS, "이력 끝 쪽 뒤에도 요청(이력이 끝난 종목을 덜 받음으로 봄)"),
    ("F29", "tool", RUNF, "\tfor p := len(have) + 1; p <= r.plan.Pages; p++ {\n", "\tfor p := len(have) + 1; p <= r.plan.Pages+1; p++ {\n", T_BOUNDS, "쪽 수 상한 무시"),
    # ── 입력(5) ──
    ("F30", "tool", RUNF, "\t\tcase !r.complete(pages):\n", "\t\tcase false && !r.complete(pages):\n", [], "덜 받은 종목을 실음"),
    ("F31", "tool", RUNF, "\t\tif day < r.plan.AsOf {\n", "\t\tif day <= r.plan.AsOf {\n", [], "기준일 봉을 실음"),
    ("F32", "tool", RUNF, MISSING, "\t\t_, _, _ = first, to, why\n", [], "missing 에서 종목 누락"),
    ("F33", "tool", RUNF, "\tif err == nil && in.IndexDaily == nil {\n", "\tif err == nil && false {\n", [], "지수 없이 입력을 씀"),
    ("F34a", "tool", "backtest.go", "Fetch: in.Fetch, Accounts: stats", "Fetch: nil, Accounts: stats", T_INPUTS, "모드를 결과에 안 옮김"),
    ("F34b", "tool", "backtest_report.go", "\tif f := res.Fetch; f != nil {\n", "\tif f := res.Fetch; false && f != nil {\n", T_INPUTS, "모드를 표 머리에 안 옮김"),
    # ── 명령(5) ──
    ("F35", "tool", CMD, "syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)", "syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)", T_CMD, "잠금 없이 돎"),
    ("F36", "tool", RUNF, "\tif p.Market != m {\n", "\tif false && p.Market != m {\n", T_CMD, "계획의 시장 불일치 통과"),
    ("F37", "tool", CMD, "\tif !fetchSafeName(id) {\n", "\tif false && !fetchSafeName(id) {\n", T_CMD, "경로 조각이 든 실행 id 통과"),
    ("F38", "tool", CMD, ROOT, "\tif _, herr := defaultBacktestRoot(); herr != nil {\n\t\treturn fmt.Errorf(\"a233: backtest-fetch: %w\", herr)\n\t}\n" + ROOT, T_CMD, "--root 를 줘도 홈을 읽음"),
    ("F39a", "tool", "report_cmd.go", "\ts := readState(state)\n", "\ts := readState(state)\n\t_ = fetchPages\n", T_REACH, "report 가 받기 선언에 닿음"),
    ("F39b", "tool", "backtest_cmd.go", "func backtestCommand(vals map[string]string, out io.Writer) error {\n", "func backtestCommand(vals map[string]string, out io.Writer) error {\n\t_ = fetchPages\n", T_REACH, "backtest 명령이 받기 선언에 닿음"),
    ("F39c", "tool", "run_cmd.go", "\tusage := func(msg string) error { return fmt.Errorf(\"%w: %s\", errRunUsage, msg) }\n", "\tusage := func(msg string) error { return fmt.Errorf(\"%w: %s\", errRunUsage, msg) }\n\t_ = fetchPages\n", T_REACH, "run 이 받기 선언을 가리킴"),
    ("F39d", "tool", "backtest_report.go", "\tif f := res.Fetch; f != nil {\n", "\tif f := res.Fetch; f != nil && fetchPages != nil {\n", T_REACH, "표 만들기가 받기 선언을 가리킴"),
    # ── 구현 뒤에 더한 것 ──
    ("F40", "tool", RUNF, "\tif err == nil && keep < len(raw) {\n", "\tif false && keep < len(raw) {\n", T_TORN, "끊긴 끝줄 조각을 안 자름"),
    ("F41", "tool", RUNF, "if err != nil || at.In(kst).Format(time.DateOnly) == day {", "if err == nil && at.In(kst).Format(time.DateOnly) == day {", T_TORN, "읽히지 않는 호출 줄을 안 셈"),
    ("F42a", "tool", RUNF, "\tif err := p.check(); err != nil {\n", "\tif err := p.check(); false && err != nil {\n", T_BAD, "읽은 계획을 검사하지 않음"),
    ("F42b", "tool", RUNF, "!fetchSafeName(s) || s == fetchIndexDir || seen[s]", "s == fetchIndexDir || seen[s]", T_BAD, "계획의 종목 이름에 경로 조각 통과"),
    ("F42c", "tool", RUNF, "!fetchSafeName(s) || s == fetchIndexDir || seen[s]", "!fetchSafeName(s) || seen[s]", T_BAD, "계획의 종목 이름으로 지수 폴더 이름 통과"),
    ("F42d", "tool", RUNF, "!fetchSafeName(s) || s == fetchIndexDir || seen[s]", "!fetchSafeName(s) || s == fetchIndexDir", T_BAD, "계획에 같은 종목 둘 통과"),
    ("F42e", "tool", RUNF, "!officialValidDate(p.AsOf) || p.Pages < 1", "p.Pages < 1", T_BAD, "계획의 틀린 기준일 통과"),
    ("F42f", "tool", RUNF, "p.Pages < 1 || p.Pages > fetchPages[p.Market]", "p.Pages > fetchPages[p.Market]", T_BAD, "계획의 쪽 수 0 통과"),
    ("F42g", "tool", RUNF, "p.Pages < 1 || p.Pages > fetchPages[p.Market]", "p.Pages < 1", T_BAD, "계획의 쪽 수 초과 통과"),
    ("F42h", "tool", RUNF, "p.Pages > fetchPages[p.Market] || len(p.Symbols) == 0", "p.Pages > fetchPages[p.Market]", T_BAD, "종목 없는 계획 통과"),
    ("F42i", "tool", RUNF, "func fetchSafeName(s string) bool { return fetchNamePattern.MatchString(s) && s != \".\" && s != \"..\" }", "func fetchSafeName(s string) bool { return fetchNamePattern.MatchString(s) }", [], "이름 「.」 · 「..」 통과"),
    ("F43", "tool", RUNF, "\tif r.g.stop == \"\" && r.rec.tokenEnded() {\n", "\tif false && r.g.stop == \"\" && r.rec.tokenEnded() {\n", T_TOKEN, "토큰 없는 2xx 발급 뒤에 걸쇠를 안 검"),
    ("F44", "tool", RUNF, "newOfficialAdapter(r.r, fetchDailyCap).buildUniverse", "newOfficialAdapter(r.r, 0).buildUniverse", ["TestOfficialCallCapComesFromMaxCallsFlag"], "후보군 어댑터의 상한 인자를 바꿈"),
    # F45a · F45b: 첫 판(eebf0dbd2)에서는 한 조건식 `u.Status != universeStatusOK || plan.check() != nil` 의 두 항이었고 둘 다 살아남았다
    # (확인 불가 후보군은 종목이 늘 0 이라 계획 검사가 대신 막았고, 검사만 걸리는 입력은 시험에 없었다). 두 판정을 따로 세우고 fail 줄 사유로 갈랐다.
    ("F45a", "tool", RUNF, "\tif u.Status != universeStatusOK {\n\t\t// 확인 불가 사유", "\tif false && u.Status != universeStatusOK {\n\t\t// 확인 불가 사유", T_PLAN, "확인 불가 후보군을 계획 검사에만 맡김"),
    ("F45b", "tool", RUNF, "\tif plan.check() != nil {\n", "\tif false && plan.check() != nil {\n", T_PLAN, "짠 계획을 검사하지 않고 씀"),
    ("F46", "tool", RUNF, "; why != \"\" {\n\t\t// 지수 쪽끼리 어긋남", "; false && why != \"\" {\n\t\t// 지수 쪽끼리 어긋남", ["TestFetchIndexConflictStops"], "지수 쪽이 어긋나도 종목을 받음"),
    ("F47", "tool", RUNF, "\t\tcase len(bars) == 0:\n", "\t\tcase false && len(bars) == 0:\n", ["TestFetchNoBarsBeforeAsOf"], "기준일 앞 봉이 없는 종목을 실음"),
    ("F48", "tool", RUNF, "\t\tcase \"start\":\n\t\t\tclear(failed)\n", "\t\tcase \"start\":\n", ["TestFetchMissingReasonIsThisRuns"], "앞 실행의 실패 사유를 씀"),
    ("F49", "tool", RUNF, "\t\tif err = os.Remove(inputs); errors.Is(err, os.ErrNotExist) {\n", "\t\tif err = nil; errors.Is(err, os.ErrNotExist) {\n", ["TestFetchDropsInputsWithoutIndex"], "지수 미완인데 옛 입력을 남김"),
    ("F50a", "tool", GATE, *P_CANDLES, [], "종목 일봉 앞에서 간격을 안 지킴"),
    ("F50b", "tool", GATE, *P_INDEX, [], "지수 일봉 앞에서 간격을 안 지킴"),
    ("F50c", "tool", GATE, *P_LISTED, [], "종목 목록 앞에서 간격을 안 지킴"),
    ("F50d", "tool", GATE, *P_DETAILS, [], "종목 상세 앞에서 간격을 안 지킴"),
    ("F50e", "tool", GATE, *P_PRICES, [], "시세 앞에서 간격을 안 지킴"),
    ("F51", "tool", GATE, "\tif g.hold.After(until) {\n", "\tif false && g.hold.After(until) {\n", [], "막음 시각(Reset · 백오프)을 안 봄"),
    ("F52", "tool", GATE, "\t\tg.day, g.used = day, 0 // ", "\t\tg.day = day // ", ["TestFetchGateCountsPerDay"], "KST 자정을 넘겨도 호출 수를 0 으로 안 돌림"),
    ("F53", "tool", GATE, "\t\tif resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 200 && resp.StatusCode < 300 {\n", "\t\tif true {\n", ["TestFetchModeIgnoresErrorResponses"], "403 · 5xx 응답의 헤더로도 모드를 정함"),
    ("F54", "tool", GATE, "\tif g.stop != \"\" {\n\t\treturn refuse(g.stop)\n\t}\n", "\tif false && g.stop != \"\" {\n\t\treturn refuse(g.stop)\n\t}\n", [], "걸쇠가 걸려도 보냄"),
    ("F55a", "tool", RUNF, "\t\t\t\tf.Unfinished++ // ", "\t\t\t\tf.Unfinished += 0 // ", [], "가운데서 끊긴 실행을 안 셈"),
    ("F55b", "tool", RUNF, "\tif open {\n\t\tf.Unfinished++\n\t}\n", "\tif false && open {\n\t\tf.Unfinished++\n\t}\n", ["TestFetchSummary"], "마지막에 끊긴 실행을 안 셈"),
    ("F57", "tool", RUNF, "\t\t\tcase f.Mode != fetchModeUnknown:\n", "\t\t\tdefault:\n", ["TestFetchSummary"], "요약이 미상 뒤에 앎으로 되돌아감"),
    ("F58", "tool", RUNF, "\tif mode == \"\" || mode == r.mode && limit == r.limit {\n", "\tif mode == \"\" || mode == r.mode {\n", [], "더 작은 Limit 을 보고도 모드 줄을 안 적음"),
    ("F59", "tool", RUNF, "\tif pg.terminal {\n\t\treturn pg, time.Time{}, \"\"\n\t}\n", "", [], "이력 끝 쪽을 빈 쪽 오류로 봄"),
    ("F60", "tool", RUNF, "\tif !prevAt.IsZero() && !next.Before(prevAt) {\n", "\tif false && !next.Before(prevAt) {\n", ["TestFetchCursorMustAdvance"], "커서가 앞으로 가지 않아도 받음"),
    ("F61", "tool", RUNF, "\t\t\tlast[l.Page] = l // ", "\t\t\tif _, ok := last[l.Page]; !ok {\n\t\t\t\tlast[l.Page] = l\n\t\t\t} // ", ["TestFetchRefetchedPageUsesLatestLine"], "같은 쪽을 다시 받았을 때 옛 줄을 씀"),
    ("F62", "tool", RUNF, "\t\t\tif !seen || code < 200 || code >= 300 {\n", "\t\t\tif false && (!seen || code < 200 || code >= 300) {\n", ["TestFetchPageNeedsObservedBody"], "본문을 못 본 성공을 받음"),
    # ── census: 문의 본문은 a166 배선 census 가 모양으로 고정함 ──
    ("F70", "census", GATE, "\tif g.used >= fetchDailyCap {\n", "\tif g.used > fetchDailyCap {\n", SHAPE, "문의 본문을 바꾸면 census 가 막음"),
    ("F71", "census-pass", GATE, "\t// 보내기 전에 적음 — ", "\t// 보내기 전에 적음 -- ", "", "주석만 바꾸면 census 통과(음성 대조)"),
]

if __name__ == "__main__":
    r4.main()
