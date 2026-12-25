package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// report.go 는 리포트임(design D9, tasks 3.9). 상태 디렉터리(days/)만 읽고 외부 호출 · 시계 읽기를 하지 않음 — 백테스트 결과는 읽지 않음.
// 출력은 결정적임: 맵은 정렬한 키로만 돌고, 금액 · 비율은 big.Rat 으로 계산해 고정 자릿수 문자열로 냄(float · 로캘 없음).
// 순서: 제목 → (4~8주면 「예비」) → 한계 머리말 → 본문 표 → 판정. 판정 문구는 고정 문장뿐이고 우열 단정 단어가 섞이면 출력하지 않고 오류.

// 리포트 고정 문구(사람 결정 · design 문장 그대로). 시험이 같은 상수를 씀.
const (
	reportBodyMarker    = "## 계좌"
	reportLimitSource   = "v4 수동 계좌와 출처·종목 선택이 다름 — 공식 Open API·OpenDART·EDGAR 입력으로 규칙을 다시 계산한 종이 계좌임"
	reportLimitONEQ     = "나스닥 종합 대신 ONEQ 일봉 사용"
	reportLimitGapProxy = "미국 갭 조건은 지수가 아니라 ETF 체결 봉으로 근사한 것이라 KOSPI 지수 분봉을 쓰는 한국보다 느슨한 프록시다 — 프록시 종목은 날짜별로 아래 「US 갭 프록시」 표에 적음(ONEQ 에서 QQQ 로 바꿈) · QQQ 와 ONEQ 의 갭 크기 차이 미실측 · ONEQ 빈 분의 원인 미확인"
	reportLimitSP500    = "US 후보군은 「S&P 500 근사(시총 상위 500)」 — 실제 S&P 500 은 위원회가 유동성·수익성·업종 대표성으로 고르고, 이 근사는 NYSE·NASDAQ 보통주 시총 상위만 본다"
	reportLimitNotEval  = "NOT_EVALUATED: 레인 A 항목 6 의 자사주, 「반증 조건」 매도(사람 판단) — 가격 규칙만 집행함"
	reportLimitNXT      = "KR 일봉은 NXT 포함 — 이평선·52주 고가·주봉 조건과 거래량 기반 항목이 이 일봉을 씀"
	reportDominated     = "결과가 노출 상한에 지배됐을 수 있음"
	reportDelayedStop   = "분봉 결손 구간의 손절은 잡지 못한다"
	reportDividendBias  = "배당 미반영은 고배당 레인 B 에 불리한 편향"
	reportDividendBasis = "배당은 세전 · 현금 적립 · 재투자 없음(D10-7)"
	reportNoRecord      = "이 기간 기록 없음"
	reportForm4Note     = "Form 4 클러스터 플래그는 기록만이고 어느 레인의 매수 판정에도 쓰지 않음"
	// ATR 규칙 기록 코드의 사람 말(사람 결정 D10 79 — 기록은 짧은 코드, 리포트가 문구로 바꿈).
	reportATRMissing       = "ATR 결측 — 손절선 미정"              // not_held atr_unavailable · atr_zero(0 도 결측 — 같은 줄, V5d)
	reportHigh52BelowEntry = "52주 고가가 진입가 아래 — 2 ATR 기준 적용" // 진입 체결 사유 high52_below_entry
	reportAvgLowered       = "평단 변동으로 단계 하향"                // 분할 매도 사유 꼬리 avg_lowered
	// reportOpenDelayedLaneB 는 「개장 지연」 줄 끝의 까닭임(Manager 결정 2026-12-15): 레인 B 지정가(LimitFill)는 지연 개장일에도 개장 뒤 봉에서
	// 그대로 재므로 B 계좌에 open_delayed 보류가 생길 수 없음 — B 칸을 0 으로 내면 「B 는 영향 없음」 으로 읽혀 칸을 빼고 까닭을 적음.
	reportOpenDelayedLaneB = "(레인 B 지정가 주문은 지연 개장일에도 개장 뒤 봉에서 그대로 잼 — 이 줄에 세지 않음)"
	// reportFillNoDisc 는 체결 단계 매매의 표시임(D10 71 — 체결 단계는 공시를 쓰지 않음. KR 체결 회차가 여는 캐시 전용 세션은
	// 빠진 지난 신호 단계를 메울 때만 쓰고 실호출 0 — D10 72).
	reportFillNoDisc = "공시 없이 집행"
	// reportLimitUSDividendSample 은 D10 51 「배당 증거 개념 9 개 목록 승인 — AAPL 1곳 표본에서 고른 것이라는 한계를 리포트 한계 머리말에 적는다」의 문장임.
	reportLimitUSDividendSample = "US 배당 증거 개념 9 개 목록은 AAPL 1곳 표본에서 고른 것 — 다른 회사의 배당 개념 이름이 다르면 결측으로 남음(D10 51)"
	// reportNoAutoJudge 는 출처 없는 세 신호가 판정식에 없다는 경고임(사람 결정 D10 82 — 실응답 표본 전에는 판정식에 넣지 않음, 리포트 머리 첫 줄).
	reportNoAutoJudge = "관리종목 · 상장폐지 / 횡령 · 배임 / 재무제표 재작성 — 자동 판정 없음(표본 전)"
	// reasonTargetFull 은 목표 1/2 의 내림 수량이 0 이라 보유 전량을 판 익절의 사유임(V3 account.go 가 쓰는 값 — D10 83 2).
	reasonTargetFull = "target_full:" + TradeReasonHalfUnavailable
)

// 판정 일정(사람 결정 2026-12-07, design D9): 8주 1차 판정, 청산 10건 미만이면 2주 연장 최대 두 번(10 · 12주), 4주부터 「예비」.
var judgeWeeks = []int{8, 10, 12}

const (
	judgeMinCloses = 10
	prelimWeeks    = 4
)

// 중립 국면 날 경고 — 관측일 중 비율이 over_num ÷ over_den(30%) 「초과」 면 경고(정수 비교 over_den·n > over_num·obs). 사람 표 행 40, R1m 이 뽑음.
const (
	reportNeutralWarnOverNum = 3  // 경고 비율의 분자
	reportNeutralWarnOverDen = 10 // 경고 비율의 분모
)

// reportTargetDeepHigh52Ratio 는 레인 A 익절 절의 「매입 시 52주 고가 대비 -40% 이하」 묶음 비율임(매입가 ≤ 52주 고가 × 이 값 — 사람 표 행 42, R1m 이 뽑음).
var reportTargetDeepHigh52Ratio = ratio("0.6")

// 신호 단위 사후 수익률의 두 시점(주 — 달력 7일 × 주, 45행 밖 · R1m2-B 가 뽑음 · D10 120). 배열 모양 · 순서는 리포트 열 순서 그대로.
const (
	reportSignalReturnsFirstWeeks  = 4 // 첫 시점 — 4주(달력 28일) 뒤 종가
	reportSignalReturnsSecondWeeks = 8 // 둘째 시점 — 8주(달력 56일) 뒤 종가
)

// forbiddenSuperiority 는 우열 단정 단어임 — 리포트 전체에 하나라도 있으면 출력하지 않음(spec 「어느 시점에도 … 내서는 안 된다」).
var forbiddenSuperiority = []string{"낫다", "나은", "우월", "우세", "열등", "열세", "앞선다", "앞섰", "뒤처", "이겼", "이긴", "승리", "패배", "더 좋", "더 나쁘", "최고", "최악"}

var reportAccounts = []string{AccountA, AccountB, AccountBNoAvg}

var regimeLabel = map[string]string{RegimeOffense: "공격", RegimeNeutral: "중립", RegimeDefense: "방어"}

// reportRegimeUnjudged 는 국면 판정 불가 날의 리포트 이름임(국면 쏠림 줄 · 국면별 성과 표 — 저장된 국면 값 「방어」 와 따로 셈, 리뷰 C4).
const reportRegimeUnjudged = "판정 불가"

// loaded 는 읽은 단계 하나임.
type loaded struct {
	ref  stageRef
	in   StageInput
	sigs []CandidateSignal
	acc  StageAccounts
}

// reporter 는 리포트 한 번의 읽은 상태와 첫 오류임(숫자 해석 실패를 한 곳에 모음).
type reporter struct {
	st    map[Market][]loaded
	asOf  string
	start string
	last  string // 상태가 있는 시장들의 마지막 단계 날 중 가장 이른 날 — 판정 주수는 여기까지만 셈(상태 없는 기간 · 뒤처진 시장의 빈 기간을 관측으로 치지 않음)
	err   error
}

func (r *reporter) fail(err error) {
	if r.err == nil {
		r.err = err
	}
}

// num 은 상태의 10진 문자열을 읽음(실패하면 0 을 돌려주고 첫 오류를 남겨 리포트 전체를 실패시킴).
func (r *reporter) num(field, v string) *big.Rat {
	x, err := parseSigned(field, v)
	if err != nil {
		r.fail(err)
		return new(big.Rat)
	}
	return x
}

// drawReport 는 한 번 읽은 상태(readState)에서 asOf(포함)까지 쓴 단계로 리포트를 만듦 — 디스크를 읽지 않음(사람 조건 1).
// 생산에서 부르는 자리는 report 명령(reportCommand — 검증을 지난 뒤) 하나뿐, 시험은 시험 진입점 Report 로 직접 부름(조건 2 · 4,
// r1i_report_gate_test.go 가 구조로 고정). 읽기 실패는 지금까지와 같은 자리 · 문구로 멈춤(기준일 뒤 단계의 실패는 보지 않음).
func drawReport(s heldState, asOf string) (string, error) {
	if err := checkDay(asOf); err != nil {
		return "", err
	}
	r := &reporter{st: map[Market][]loaded{}, asOf: asOf}
	for _, m := range []Market{MarketKR, MarketUS} {
		hm := s.markets[m]
		if hm.err != nil {
			return "", hm.err
		}
		for _, st := range hm.stages {
			ref := st.ref
			if ref.day > asOf {
				break
			}
			if st.err != nil {
				return "", fmt.Errorf("report: %s %s: %w", m, ref.day, st.err)
			}
			files := st.files
			var l loaded
			l.ref = ref
			for i, v := range []any{&l.in, &l.sigs, &l.acc} {
				if err := json.Unmarshal(files[i], v); err != nil {
					return "", fmt.Errorf("report: %s %s %s/%s: %w", m, ref.day, ref.stage, stateFiles[i], err)
				}
			}
			// 종목 분봉은 리포트가 쓰지 않음(갭 프록시는 Cal · Index · IndexSymbol 만) — 단계마다 들고 있지 않게 버림.
			if l.in.Fills != nil {
				l.in.Fills.Stocks = nil
			}
			r.st[m] = append(r.st[m], l)
			if r.start == "" || ref.day < r.start {
				r.start = ref.day
			}
		}
		// 뒤처진 시장이 있으면 그 시장의 마지막 날까지만 판정 — 나중에 그 시장 빈 날이 메워져 판정 시점의 N 이 바뀌지 않게(D9).
		if ls := r.st[m]; len(ls) > 0 && (r.last == "" || ls[len(ls)-1].ref.day < r.last) {
			r.last = ls[len(ls)-1].ref.day
		}
	}
	if r.start == "" {
		return "", errors.New("report: 기준일까지 쓴 상태 단계가 없음")
	}
	// 판정 주수는 마지막으로 쓴 상태 날까지만 셈 — 기준일이 더 늦어도 상태 없는 기간을 표본으로 치지 않음(실행이 멎은 동안 8주 · 12주 판정이 나지 않게).
	prelim, verdict, err := judgment(r.start, r.last, r.closesUpTo)
	if err != nil {
		return "", err
	}
	// 규칙 판 줄(D10 111 (ㄹ) · 「정정」) — 기준일까지 읽은 단계 전부(두 시장)의 기록된 판만 셈(지금 코드의 판은 만들지 않음). 제목 바로 아래 한 줄이라 리포트의 다른 줄은 그대로임.
	var stamps []*RulesStamp
	for _, m := range []Market{MarketKR, MarketUS} {
		for _, l := range r.st[m] {
			// 리포트는 computeStage 를 거치지 않으므로 판 모양을 여기서 따로 봄 — 손으로 고친 판 글자가 리포트 줄을 쪼개지 못하게.
			if err := checkRulesStamp(l.in.Rules, m, l.ref.day, l.ref.stage); err != nil {
				return "", fmt.Errorf("report: %w", err)
			}
			stamps = append(stamps, l.in.Rules)
		}
	}
	rulesLine := rulesReportLine(stamps)
	var b strings.Builder
	b.WriteString(r.windowEndFirstLines()) // 창 끝 물음이 「답하지 않음」 인 시장만 — 맨 첫 줄(r1j, 그 밖이면 빈 글자)
	weeks, _ := daysBetween(r.start, r.last)
	fmt.Fprintf(&b, "# a233 레인 A · B · B-noavg 종이 계좌 비교 — 기준일 %s (관측 시작 %s, 마지막 상태 %s — 두 시장 중 이른 쪽, %d주)\n%s\n\n", asOf, r.start, r.last, weeks/7, rulesLine)
	if prelim {
		b.WriteString("**예비** — 관측 4주 이상 8주 미만, 판정 시점 전\n\n")
	}
	r.head(&b)
	b.WriteString("\n" + reportBodyMarker + "\n\n")
	r.body(&b)
	b.WriteString("\n## 판정(D9 일정)\n\n")
	for _, l := range verdict {
		b.WriteString("- " + l + "\n")
	}
	if r.err != nil {
		return "", fmt.Errorf("report: %w", r.err)
	}
	out := b.String()
	for _, w := range forbiddenSuperiority {
		if strings.Contains(out, w) {
			return "", fmt.Errorf("report: 출력에 우열 단정 단어 %q 가 있음 — 내지 않음", w)
		}
	}
	return out, nil
}

// --- 판정 ---------------------------------------------------------------------

func daysBetween(from, to string) (int, error) {
	a, err := time.Parse("2006-01-02", from)
	if err != nil {
		return 0, err
	}
	b, err := time.Parse("2006-01-02", to)
	if err != nil {
		return 0, err
	}
	return int(b.Sub(a).Hours()) / 24, nil
}

// judgment 는 관측 시작 start 부터 asOf 까지의 판정 문구를 냄. closesUpTo(cutoff) 는 그날까지 계좌별(A · B · B-noavg) 청산 거래 수.
// 판정이 난 시점(또는 12주 판정 불가)의 N 을 그 뒤에도 그대로 인용함 — 판정 시점 cutoff 로만 셈.
func judgment(start, asOf string, closesUpTo func(cutoff string) ([3]int, error)) (bool, []string, error) {
	days, err := daysBetween(start, asOf)
	if err != nil {
		return false, nil, err
	}
	if days < 0 {
		return false, nil, fmt.Errorf("a233: as-of %s is before the observation start %s", asOf, start)
	}
	weeks := days / 7
	if weeks < judgeWeeks[0] {
		return weeks >= prelimWeeks, []string{fmt.Sprintf("관측 %d주 — 판정 시점(%d주) 전이라 표만 냄", weeks, judgeWeeks[0])}, nil
	}
	s, _ := time.Parse("2006-01-02", start)
	var short [3]int
	for i, w := range judgeWeeks {
		if weeks < w {
			break
		}
		c, err := closesUpTo(s.AddDate(0, 0, 7*w).Format("2006-01-02"))
		if err != nil {
			return false, nil, err
		}
		enough := true
		for _, n := range c {
			if n < judgeMinCloses {
				enough = false
			}
		}
		var lines []string
		switch {
		case enough:
			for k, id := range reportAccounts {
				lines = append(lines, fmt.Sprintf("%s: 표본 %d주, 청산 거래 %d건, 방향성 판단이며 우열 단정 아님", id, w, c[k]))
			}
			return false, lines, nil
		case i == len(judgeWeeks)-1:
			lines = append(lines, fmt.Sprintf("판정 불가(청산 거래 부족) — %d주 시점에서 닫음", w))
			for k, id := range reportAccounts {
				lines = append(lines, fmt.Sprintf("%s: 청산 거래 %d건", id, c[k]))
			}
			return false, lines, nil
		}
		short = c
	}
	var lines []string
	for k, id := range reportAccounts {
		if short[k] < judgeMinCloses {
			lines = append(lines, fmt.Sprintf("%s: 판정 보류(청산 %d건 < %d) — 2주 연장", id, short[k], judgeMinCloses))
		}
	}
	return false, lines, nil
}

// isClose 는 청산 거래(포지션이 0주가 된 매도 1건)인지임 — 분할 매도의 중간 단계는 아님(design D9).
func isClose(t Trade) (bool, error) {
	if t.Side != SideSell {
		return false, nil
	}
	q, err := parseDecimal("position qty", t.PositionQty)
	if err != nil {
		return false, err
	}
	return q.Sign() == 0, nil
}

// closesUpTo 는 cutoff(포함)까지 계좌별 청산 거래 수(두 시장 합산)임.
func (r *reporter) closesUpTo(cutoff string) ([3]int, error) {
	var out [3]int
	for _, m := range []Market{MarketKR, MarketUS} {
		for _, l := range r.st[m] {
			if l.ref.day > cutoff {
				continue
			}
			for k, id := range reportAccounts {
				for _, t := range l.acc.Trades[id] {
					c, err := isClose(t)
					if err != nil {
						return out, err
					}
					if c {
						out[k]++
					}
				}
			}
		}
	}
	return out, nil
}

// --- 수 표기 -------------------------------------------------------------------

// fmtSigned 는 x 를 소수 digits 자리로 반올림(0 에서 먼 쪽, half-up)한 문자열임.
func fmtSigned(x *big.Rat, digits int) string {
	unit := new(big.Rat).SetFrac(big.NewInt(1), new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(digits)), nil))
	if x.Sign() < 0 {
		r := roundTo(new(big.Rat).Neg(x), unit)
		if r.Sign() == 0 {
			return r.FloatString(digits)
		}
		return "-" + r.FloatString(digits)
	}
	return roundTo(x, unit).FloatString(digits)
}

func pct(x *big.Rat) string { return fmtSigned(mul(x, ratio("100")), 2) + "%" }

func money(m Market, x *big.Rat) string { return groupThousands(fmtSigned(x, moneyDigits[m])) }

// groupThousands 는 10진 문자열 정수부에 세 자리마다 쉼표를 넣음(review §35 — 표기만 바꿈, 값 · 소수 자릿수 · 부호는 그대로).
func groupThousands(s string) string {
	sign, digits := "", s
	if strings.HasPrefix(s, "-") {
		sign, digits = "-", s[1:]
	}
	whole, frac, hasFrac := strings.Cut(digits, ".")
	var g strings.Builder
	for i := 0; i < len(whole); i++ {
		// 오른쪽 끝에서 센 자리 수가 3 의 배수인 자리 앞에 쉼표 — 맨 앞에는 넣지 않음.
		if i > 0 && (len(whole)-i)%3 == 0 {
			g.WriteByte(',')
		}
		g.WriteByte(whole[i])
	}
	if hasFrac {
		return sign + g.String() + "." + frac
	}
	return sign + g.String()
}

// rat 은 상태의 유리수 문자열(RatString — 「7/20」 · 「-1/20」 · 「0」)을 읽음(실패하면 0 을 돌려주고 첫 오류를 남겨 리포트 전체를 실패시킴).
func (r *reporter) rat(field, v string) *big.Rat {
	x, ok := new(big.Rat).SetString(v)
	// 생산자는 RatString 만 씀 — 되돌려 같은 글자가 아니면(0x · 8진 · 지수 · 약분 안 된 분수 등) 손대거나 깨진 상태라 받지 않음.
	if !ok || x.RatString() != v {
		r.fail(fmt.Errorf("a233: report: bad %s %q", field, v))
		return new(big.Rat)
	}
	return x
}

// marketList 는 시장마다 「KR 2(a, b)」 · 「KR 0」 으로 적음 — 상태가 하나도 없는 시장은 0 이 아니라 「기록 없음」.
// n 은 건수(계좌·종목·일), names 는 괄호 안에 적을 이름(중복 제거 여부는 호출자가 정함).
// laneB 면 US 는 세지 않고 「레인 B 는 KR 전용」 — 관측한 0 이 아니라 해당 없음이라 0 으로 적지 않음(계좌 표와 같은 문구).
func (r *reporter) marketList(laneB bool, f func(m Market) (n int, names []string)) string {
	var parts []string
	for _, m := range []Market{MarketKR, MarketUS} {
		if laneB && m == MarketUS {
			parts = append(parts, string(m)+" — (레인 B 는 KR 전용)")
			continue
		}
		if len(r.st[m]) == 0 {
			parts = append(parts, string(m)+" "+reportNoRecord)
			continue
		}
		n, names := f(m)
		if n == 0 {
			parts = append(parts, string(m)+" 0")
			continue
		}
		parts = append(parts, fmt.Sprintf("%s %d(%s)", m, n, strings.Join(names, ", ")))
	}
	return strings.Join(parts, " · ")
}

// --- 상태에서 뽑기 ---------------------------------------------------------------

func (r *reporter) stages(m Market, stage string) []loaded {
	var out []loaded
	for _, l := range r.st[m] {
		if l.ref.stage == stage {
			out = append(out, l)
		}
	}
	return out
}

// seriesFor 는 보유 종목 평가용 일봉임 — 해석 실패는 리포트 전체 실패(단계 계산이 보유 종목 봉을 이미 검증했으므로 여기서 깨지면 상태 이상).
func (r *reporter) seriesFor(m Market, l loaded, sym string) []dayBar {
	s, err := seriesAt(m, l, sym)
	if err != nil {
		r.fail(fmt.Errorf("%s %s daily %s: %w", m, l.ref.day, sym, err))
		return nil
	}
	return s
}

// seriesAt 은 단계 입력의 종목 일봉 중 그 단계의 평가 기준까지(체결 단계는 D 미만 — D 봉이 아직 안 닫힘, 신호 단계는 D 이하)를 돌려줌.
// 기준 밖 봉은 해석 전에 버림(fillMarks 와 같은 순서) — 덜 닫힌 D 봉의 결함이 리포트를 깨지 않게.
func seriesAt(m Market, l loaded, sym string) ([]dayBar, error) {
	bars, ok := l.in.Day.Daily[sym]
	if !ok {
		return nil, nil
	}
	keep := bars[:0:0]
	for _, b := range bars {
		d, err := dailyDate(markets[m], b.Timestamp)
		if err != nil {
			return nil, err
		}
		if d < l.ref.day || (d == l.ref.day && l.ref.stage == stageSignals) {
			keep = append(keep, b)
		}
	}
	return parseSeries(m, keep)
}

// equity 는 단계 l 의 원장으로 본 계좌 id 의 시장 m 총자산과 종목별 평가액임(평가 가격 = 그 단계 기준 마지막 일봉 종가).
func (r *reporter) equity(m Market, l loaded, id string) (*big.Rat, map[string]*big.Rat) {
	vals := map[string]*big.Rat{}
	for _, a := range l.acc.Ledger.Accounts {
		if a.ID != id {
			continue
		}
		eq := r.num("cash", a.Cash[m])
		for _, p := range a.Positions {
			if p.Market != m {
				continue
			}
			s := r.seriesFor(m, l, p.Symbol)
			if len(s) == 0 {
				r.fail(fmt.Errorf("%s %s: held %s has no daily bar to value it", m, l.ref.day, p.Symbol))
				continue
			}
			v := mul(r.num("qty", p.Qty), s[len(s)-1].close)
			vals[p.Symbol] = v
			eq = add(eq, v)
		}
		return eq, vals
	}
	r.fail(fmt.Errorf("%s %s: no account %s", m, l.ref.day, id))
	return new(big.Rat), vals
}

// newBuy 는 새 포지션을 연 매수인지임(체결 뒤 보유 수량 = 매수 수량).
func (r *reporter) newBuy(t Trade) bool {
	return t.Side == SideBuy && r.num("qty", t.Qty).Cmp(r.num("position qty", t.PositionQty)) == 0
}

// contributions 는 계좌 id 의 시장 m 종목별 기여 = 매도 금액 − 수수료 − 매수 금액 − 수수료 + 배당 + 기준 시점 평가액임.
func (r *reporter) contributions(m Market, id string) map[string]*big.Rat {
	out := map[string]*big.Rat{}
	addTo := func(sym string, x *big.Rat) {
		if c, ok := out[sym]; ok {
			out[sym] = add(c, x)
		} else {
			out[sym] = x
		}
	}
	ls := r.st[m]
	for _, l := range ls {
		for _, t := range l.acc.Trades[id] {
			amt, fee := r.num("amount", t.Amount), r.num("fee", t.Fee)
			if t.Side == SideBuy {
				addTo(t.Symbol, new(big.Rat).Neg(add(amt, fee)))
			} else {
				addTo(t.Symbol, sub(amt, fee))
			}
		}
		for _, e := range l.acc.Events {
			if e.Account == id && e.Kind == EventDividend {
				addTo(e.Symbol, r.num("dividend", e.Detail))
			}
		}
	}
	if len(ls) > 0 {
		_, vals := r.equity(m, ls[len(ls)-1], id)
		for sym, v := range vals {
			addTo(sym, v)
		}
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// --- 한계 머리말 -------------------------------------------------------------------

// minuteInvalidDropped 는 minute_invalid 사건 detail(fillDay 가 쓰는 「dropped=N first=HH:MM」)의 N 을 읽음.
// 첫 낱말이 dropped= 꼴이 아니거나 N 이 양의 정수가 아니면 false — 리포트가 0 이 아니라 「셈 불가」로 세게 함.
func minuteInvalidDropped(detail string) (int, bool) {
	f := strings.Fields(detail)
	if len(f) == 0 {
		return 0, false
	}
	v, ok := strings.CutPrefix(f[0], "dropped=")
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(v)
	return n, err == nil && n > 0
}

func (r *reporter) head(b *strings.Builder) {
	b.WriteString("## 한계 — 먼저 읽을 것\n\n")
	line := func(f string, a ...any) { fmt.Fprintf(b, "- "+f+"\n", a...) }
	// perMarket 는 시장별 값을 붙임 — 상태가 하나도 없는 시장은 0 이 아니라 「기록 없음」.
	perMarket := func(f func(m Market) string) string {
		g := func(m Market) string {
			if len(r.st[m]) == 0 {
				return reportNoRecord
			}
			return f(m)
		}
		return "KR " + g(MarketKR) + " · US " + g(MarketUS)
	}
	line("%s", reportNoAutoJudge)
	line("%s", reportLS1Revert)
	r.auditUnconfirmedLine(line)
	r.unjudgedStreakLine(line)
	line("%s", reportLimitSource)
	line("표본 기간: %s", perMarket(func(m Market) string {
		ls, sig := r.st[m], r.stages(m, stageSignals)
		if len(ls) == 0 {
			return reportNoRecord
		}
		return fmt.Sprintf("%s ~ %s (관측 %d일)", ls[0].ref.day, ls[len(ls)-1].ref.day, len(sig))
	}))
	line("국면 쏠림(신호 단계 국면 일수): %s", perMarket(func(m Market) string {
		// 판정 불가 날도 국면 값은 방어로 저장되지만(상한만 방어 — 감축 0 · 매수 0) 실제 방어와 효과가 달라 따로 셈(리뷰 C4).
		n := map[string]int{}
		for _, l := range r.stages(m, stageSignals) {
			g := l.acc.Ledger.Progress[m].Regime
			if regimeUnjudged(g.Code) {
				n[reportRegimeUnjudged]++
				continue
			}
			n[g.Regime]++
		}
		return fmt.Sprintf("공격 %d일 · 중립 %d일 · 방어 %d일 · %s %d일", n[RegimeOffense], n[RegimeNeutral], n[RegimeDefense], reportRegimeUnjudged, n[reportRegimeUnjudged])
	}))
	line("%s", reportLimitONEQ)
	line("%s", reportLimitGapProxy)
	line("%s", reportLimitSP500)
	line("%s", reportLimitNotEval)
	line("%s", reportLimitNXT)
	line("%s", reportLimitUSDividendSample)
	r.fillStageLine(line)
	line("종가 출처: %s · US %s", dailyCloseSource[MarketKR], dailyCloseSource[MarketUS])
	for _, m := range []Market{MarketKR, MarketUS} {
		sig := r.stages(m, stageSignals)
		n := 0
		for _, l := range sig {
			if l.acc.Ledger.Progress[m].Regime.Code == CodeBelow20Above200 {
				n++
			}
		}
		obs := len(sig)
		if len(r.st[m]) == 0 {
			line("%s 판정일: %s %s", ReasonBelow20Above200, m, reportNoRecord)
			continue
		}
		// 30% 「초과」만 경고 — 정수 비교 10n > 3·obs(부동소수 없음). 30% 이하면 일수만.
		if obs > 0 && reportNeutralWarnOverDen*n > reportNeutralWarnOverNum*obs {
			line("%s 판정일: %s %d일 / 관측 %d일 (%s%%) — **%s**", ReasonBelow20Above200, m, n, obs, quo(big.NewRat(int64(100*n), 1), big.NewRat(int64(obs), 1)).FloatString(1), reportDominated)
		} else {
			line("%s 판정일: %s %d일 / 관측 %d일", ReasonBelow20Above200, m, n, obs)
		}
	}
	line("1분봉 결측 일수(분봉 조회 실패 사유가 하나라도 있는 날): %s", perMarket(func(m Market) string {
		days := map[string]bool{}
		for _, l := range r.st[m] {
			for _, e := range l.acc.Events {
				if strings.Contains(e.Reason, ReasonMinuteUnavailable) {
					days[l.ref.day] = true
				}
			}
		}
		return fmt.Sprintf("%d일", len(days))
	}))
	line("달력 미수신으로 가격 판정 불가: %s", perMarket(func(m Market) string {
		n := 0
		for _, l := range r.stages(m, StageFills) {
			if l.in.Fills != nil && l.in.Fills.Cal == nil {
				n++
			}
		}
		return fmt.Sprintf("%d일", n)
	}))
	line("청산 판정 불가(exit_unavailable — 분봉 미수신 · 개장 분 미도달 등): %s", perMarket(func(m Market) string {
		days, syms := map[string]bool{}, map[string]bool{}
		for _, l := range r.st[m] {
			for _, e := range l.acc.Events {
				if e.Kind == EventExitUnavailable {
					days[l.ref.day], syms[e.Symbol] = true, true
				}
			}
		}
		list := "없음"
		if len(syms) > 0 {
			list = strings.Join(sortedKeys(syms), ", ")
		}
		return fmt.Sprintf("%d일 · 종목 %s", len(days), list)
	}))
	// 결함 봉은 사건 수가 아니라 dropped 값으로 셈 — 세 계좌가 같은 종목 · 같은 날 봉을 각자 적으므로 시장 · 날 · 종목마다 한 번만 더함
	// (외부 리뷰 1번 「가」, D10 125). 못 읽는 detail(옛 기록 · 빈 값)은 0 으로 삼키지 않고 「셈 불가」로 따로 셈.
	delayed, bars, unread, noValid := map[Market]int{}, map[Market]int{}, map[Market]int{}, map[Market]int{}
	defectSyms := map[Market]map[string]bool{MarketKR: {}, MarketUS: {}}
	seen := map[[3]string]bool{}
	for _, m := range []Market{MarketKR, MarketUS} {
		for _, l := range r.st[m] {
			for _, id := range reportAccounts {
				for _, t := range l.acc.Trades[id] {
					if t.Reason == TradeReasonDelayedStop {
						delayed[m]++
					}
				}
			}
			for _, e := range l.acc.Events {
				switch {
				case e.Kind == EventExitUnavailable && e.Reason == ReasonBarMalformedNoValidBar:
					noValid[m]++
				case e.Kind == EventMinuteInvalid:
					defectSyms[m][e.Symbol] = true
					n, ok := minuteInvalidDropped(e.Detail)
					if !ok {
						unread[m]++
						continue
					}
					k := [3]string{string(m), l.ref.day, e.Symbol}
					if seen[k] {
						continue
					}
					seen[k] = true
					bars[m] += n
				}
			}
		}
	}
	line("지연 손절 %d건 (%s) — stop_delayed(기록 코드 delayed_stop) — %s · 결함 봉(bar_malformed — 기록 코드 minute_invalid, 시장 · 날 · 종목마다 한 번): %s"+
		" · 결함 봉 뒤 그날 유효 봉 없이 끝난 보유(bar_malformed_no_valid_bar): %s", delayed[MarketKR]+delayed[MarketUS],
		perMarket(func(m Market) string { return strconv.Itoa(delayed[m]) }), reportDelayedStop,
		perMarket(func(m Market) string {
			list := "없음"
			if len(defectSyms[m]) > 0 {
				list = strings.Join(sortedKeys(defectSyms[m]), ", ")
			}
			s := fmt.Sprintf("봉 %d · 종목 %s", bars[m], list)
			if unread[m] > 0 {
				s += fmt.Sprintf(" · 셈 불가 %d건", unread[m])
			}
			return s
		}),
		perMarket(func(m Market) string { return fmt.Sprintf("계좌·종목·날 %d건", noValid[m]) }))
	r.dailyInvalidLine(line, perMarket)
	r.atrRuleLines(line)
	r.v3ReasonLines(line)
	unjudged := func(m Market) string {
		n := 0
		for _, l := range r.stages(m, stageSignals) {
			if regimeUnjudged(l.acc.Ledger.Progress[m].Regime.Code) {
				n++
			}
		}
		return fmt.Sprintf("%d일", n)
	}
	// unwritten 는 마지막 신호 단계 뒤 기준일까지의 거래일 수임. 거래일 목록은 상태 입력에만 있으므로, 마지막 입력의 목록이 기준일까지
	// 닿지 않으면 세지 않고 「셀 수 없음」과 달력 공백 일수를 적음(목록 끝에서 멈춘 0 을 「빠진 날 없음」으로 읽히지 않게).
	unwritten := func(m Market) string {
		sig := r.stages(m, stageSignals)
		if len(sig) == 0 {
			return reportNoRecord
		}
		last := sig[len(sig)-1]
		td := r.st[m][len(r.st[m])-1].in.Day.TradingDays
		if len(td) == 0 || td[len(td)-1] < r.asOf {
			gap, err := daysBetween(last.ref.day, r.asOf)
			if err != nil {
				r.fail(err)
			}
			return fmt.Sprintf("셀 수 없음(입력 거래일 목록이 기준일까지 안 닿음 — 마지막 신호 %s 뒤 달력 %d일)", last.ref.day, gap)
		}
		n := 0
		for _, d := range td {
			if d > last.ref.day && d <= r.asOf {
				n++
			}
		}
		return fmt.Sprintf("%d일", n)
	}
	line("확정 못 해 새로 사지 않은 날: 국면 판정 불가(데이터 결손) %s · 상태 없는 거래일 %s (하드 오류 · 미실행 — 원장 미전진, 신규 매수 0)",
		perMarket(unjudged), perMarket(unwritten))
	// V4 알림 둘(D10 105 (가)(나)) — 기록이 있을 때만 줄이 생김.
	r.regimeUnjudgedStreakLine(line)
	r.indexBarDefectLine(line, perMarket) // 지수 봉 결손 일수(r1i 지적 1) — 0 이어도 냄
	r.indexWindowLine(line, perMarket)    // 창 확인 · 구멍 수 판정 불가 일수(r1j) — 0 이어도 냄
	r.gapLine(line, perMarket)            // 구멍 k · 등급 · 이유(r1j)
	r.holdExcessLine(line)                // 보유 초과 · 매도 안 함(r1j) — 0 이어도 냄
	r.capExcessLine(line)
	r.carriedReduceLine(line) // 넘어온 정정 매도(D10 108 3번) — 기록이 있을 때만
	line("묵은 평가 가격(그날 일봉 없이 이전 종가로 평가한 보유 종목): %s", perMarket(func(m Market) string {
		syms, pairs := map[string]bool{}, 0
		for _, l := range r.stages(m, stageSignals) {
			for _, a := range l.acc.Ledger.Accounts {
				for _, p := range a.Positions {
					if p.Market != m {
						continue
					}
					if s := r.seriesFor(m, l, p.Symbol); len(s) > 0 && s[len(s)-1].date < l.ref.day {
						syms[p.Symbol] = true
						pairs++
					}
				}
			}
		}
		return fmt.Sprintf("종목 %d · 계좌·종목·날 %d건", len(syms), pairs)
	}))
	line("진입 보류(entry_minute_missing): %s", perMarket(func(m Market) string {
		n := map[string]int{}
		for _, l := range r.st[m] {
			for _, e := range l.acc.Events {
				if e.Kind == EventHeld && e.Reason == ReasonEntryMinuteMissing {
					n[e.Account]++
				}
			}
		}
		return fmt.Sprintf("A %d · B %d · B-noavg %d", n[AccountA], n[AccountB], n[AccountBNoAvg])
	}))
	// 개장 지연(외부 리뷰 3번, 사람 회신 2026-12-15): 「데이터 없음」 보류와 가르려고 따로 셈 — 0건이어도 냄.
	// 레인 A 칸만 냄(Manager 결정 2026-12-15 — B 칸은 구조상 늘 0 이라 「B 는 영향 없음」 으로 읽힘), 까닭은 줄 끝 reportOpenDelayedLaneB.
	line("개장 지연(open_delayed): %s", perMarket(func(m Market) string {
		n := map[string]int{}
		for _, l := range r.st[m] {
			for _, e := range l.acc.Events {
				if e.Kind == EventHeld && e.Reason == ReasonOpenDelayed {
					n[e.Account]++
				}
			}
		}
		return fmt.Sprintf("A %d", n[AccountA])
	})+" "+reportOpenDelayedLaneB)
	// 눌림 · 회복 겹침(외부 리뷰 2번, 사람 회신 2026-12-15 「가」): 회복으로 기록한 판단이 실제로 얼마나 자주 걸리는지 — 레인 A 신호(후보 · 일), 0건이어도 냄.
	line("레인 A 진입 눌림 · 회복이 같은 날 겹친 신호(회복으로 기록함 — 손절 뒤 재진입 허용): %s", perMarket(func(m Market) string {
		n := 0
		for _, l := range r.stages(m, stageSignals) {
			for _, s := range l.sigs {
				if s.Lane == "A" && s.EntryBoth {
					n++
				}
			}
		}
		return fmt.Sprintf("%d건", n)
	}))
	line("%s", reportDividendBasis)
	r.dividendLine(line)
	r.recordedSymbols(line, "발행주식수 결측", "(시가총액 순위에서 뺌 — 0 으로 계산하지 않음)", func(in StageInput) []string { return in.SharesMissing })
	r.recordedSymbols(line, "주식수 「대체」", "(유통주식수 없음 → 발행주식수)", func(in StageInput) []string { return in.SharesSubstituted })
	r.universeLines(line)
	r.laneAScoreLine(line)
	r.formatErrorLine(line)
	r.disclosureGapLines(line)
	r.otherRecordGapLines(line)
	r.cvbdCountLine(line)
	r.dpsBasisLine(line)
	r.usInputNotesLines(line)
	r.usLogicNotesLine(line)
	r.usEarningsReasonLine(line)
	r.notApplicableLine(line)
	line("지수 일봉 시작일 · 200일선 첫 계산일: %s", perMarket(func(m Market) string {
		sig := r.stages(m, stageSignals)
		if len(sig) == 0 {
			return reportNoRecord
		}
		l := sig[len(sig)-1]
		mi := markets[m]
		var keep []DailyBar
		for _, bar := range l.in.Day.IndexDaily {
			d, err := dailyDate(mi, bar.Timestamp)
			if err != nil {
				r.fail(err)
				return ""
			}
			if d <= l.ref.day {
				keep = append(keep, bar)
			}
		}
		h, err := DailyHistory(m, keep)
		if err != nil {
			return "지수 일봉 없음"
		}
		first := h.FirstMA200Date
		if first == "" {
			first = "아직 없음(200봉 미만)"
		}
		return h.OldestDate + " / " + first
	}))
	r.earningsLine(line)
}

// dailyInvalidLine 은 결함 일봉(외부 리뷰 셋째 묶음 지적 3 「가」, 사람 회신 2026-12-17 3번 — 회신 낱말 daily_bar_malformed, 기록 코드 daily_invalid)을
// 시장 · 날 · 종목마다 한 번 세고 종목을 나열함(0 이면 0 과 「없음」). 원천은 신호 단계 이벤트 signal_unavailable · 사유 daily_invalid 뿐 —
// 읽기는 종목의 첫 결함에서 멈추므로 봉 수가 아니고, 보유 · 대기 종목의 결함 일봉은 단계 오류(원장 미기록)라 이 수에 들어오지 않음.
func (r *reporter) dailyInvalidLine(line func(string, ...any), perMarket func(func(Market) string) string) {
	// 사유 글자는 account_day.go 의 기록 자리(SignalPhase · dayCtx.seriesAt)와 같은 리터럴 — 거기는 가격 사유 census(TestLaneBPriceReasonsCensus)가
	// return 리터럴을 세므로 상수로 바꾸지 않음. 두 글자가 갈리면 TestR1hReportDailyInvalidFromSignalPhase(실제 신호 단계 기록 → 이 줄)가 깨짐.
	line("결함 일봉(daily_bar_malformed — 기록 코드 daily_invalid, 종목 · 날 단위 — 읽기는 첫 결함에서 멈추므로 봉 수가 아님): %s"+
		" — 보유 · 대기 종목의 결함 일봉은 단계를 멈추므로(실행 오류) 이 수에 없음", perMarket(func(m Market) string {
		seen, syms := map[[2]string]bool{}, map[string]bool{}
		for _, l := range r.st[m] {
			for _, e := range l.acc.Events {
				if e.Kind == EventSignalUnavailable && e.Reason == "daily_invalid" {
					seen[[2]string{l.ref.day, e.Symbol}], syms[e.Symbol] = true, true
				}
			}
		}
		list := "없음"
		if len(syms) > 0 {
			list = strings.Join(sortedKeys(syms), ", ")
		}
		return fmt.Sprintf("종목·날 %d · 종목 %s", len(seen), list)
	}))
}

// dividendLine 은 배당 미반영 종목 수(시장 · 종목 중복 제거, 계좌별)와 편향 문구임. 기간 중 배당 입력이 한 번도 없으면(null) 「기록 없음」.
func (r *reporter) dividendLine(line func(string, ...any)) {
	recorded := false
	all, per := map[string]bool{}, map[string]map[string]bool{}
	for _, m := range []Market{MarketKR, MarketUS} {
		for _, l := range r.st[m] {
			if l.in.Day.Dividends != nil {
				recorded = true
			}
			for _, e := range l.acc.Events {
				if e.Kind == EventDividendUnreflected {
					key := string(m) + ":" + e.Symbol
					all[key] = true
					if per[e.Account] == nil {
						per[e.Account] = map[string]bool{}
					}
					per[e.Account][key] = true
				}
			}
		}
	}
	if !recorded && len(all) == 0 {
		line("배당 미반영: %s — %s", reportNoRecord, reportDividendBias)
		return
	}
	line("배당 미반영 %d 종목 (A %d · B %d · B-noavg %d) — %s", len(all), len(per[AccountA]), len(per[AccountB]), len(per[AccountBNoAvg]), reportDividendBias)
}

// recordedSymbols 는 공급 기록(종목 목록)의 기간 합집합 수를 적음 — 한 번도 기록이 없으면(null) 「기록 없음」, 빈 목록이면 0.
func (r *reporter) recordedSymbols(line func(string, ...any), label, note string, get func(StageInput) []string) {
	recorded, syms := false, map[string]bool{}
	for _, m := range []Market{MarketKR, MarketUS} {
		for _, l := range r.st[m] {
			if list := get(l.in); list != nil {
				recorded = true
				for _, s := range list {
					syms[string(m)+":"+s] = true
				}
			}
		}
	}
	if !recorded {
		line("%s: %s", label, reportNoRecord)
		return
	}
	line("%s %d 종목 %s", label, len(syms), note)
}

// universeLines 는 후보군 순위 근거(사람 문장 그대로, design D10 68)와 후보군 조회 시각이 단계 날짜(시장 현지)보다 뒤인 단계 수(D12 —
// 지난 날을 메우면 순위가 실행 시점 목록 · 현재가로 매겨짐)임. 후보군 기록이 한 번도 없으면 두 줄 다 적지 않음(공급자 없는 상태의 리포트 그대로).
func (r *reporter) universeLines(line func(string, ...any)) {
	recorded, late := false, 0
	for _, m := range []Market{MarketKR, MarketUS} {
		for _, l := range r.st[m] {
			u := l.in.Universe
			if u == nil {
				continue
			}
			recorded = true
			at, err := time.Parse(time.RFC3339, u.FetchedAt)
			if err != nil {
				r.fail(fmt.Errorf("a233: report: %s %s universe fetched_at: %w", m, l.ref.name(), err))
				return
			}
			if at.In(markets[m].loc).Format("2006-01-02") > l.ref.day {
				late++
			}
		}
	}
	if !recorded {
		return
	}
	line("후보군 %s", universeBasis)
	line("후보군 조회 시각이 단계 날짜보다 뒤인 단계 %d건", late)
}

// laneAScoreLine 은 레인 A 공시 채점 기록(lane_a_scores)의 기간 합임(종목 · 일 건수): 평가(항목 2 · 3 · 4 · 6 · 업종 다 채움) · 결측과 사유별 건수.
// 가격 선판정에서 떨어진 후보는 공시를 받지 않아 여기 없음(그 사유는 신호 기록의 가격 사유). 어느 시장에도 기록이 없으면 줄을 내지 않음.
func (r *reporter) laneAScoreLine(line func(string, ...any)) {
	parts, seen := []string{}, false
	for _, m := range []Market{MarketKR, MarketUS} {
		recorded, ok, miss := false, 0, map[string]int{}
		for _, l := range r.stages(m, stageSignals) {
			if l.in.LaneAScores == nil {
				continue
			}
			recorded = true
			for _, s := range l.in.LaneAScores {
				if len(s.Missing) == 0 {
					ok++
				}
				for _, why := range s.Missing {
					miss[why]++
				}
			}
		}
		if !recorded {
			parts = append(parts, string(m)+" "+reportNoRecord)
			continue
		}
		seen = true
		n := 0
		for _, l := range r.stages(m, stageSignals) {
			n += len(l.in.LaneAScores)
		}
		whys := make([]string, 0, len(miss))
		for why := range miss {
			whys = append(whys, why)
		}
		sort.Strings(whys)
		for i, why := range whys {
			whys[i] = fmt.Sprintf("%s %d", why, miss[why])
		}
		p := fmt.Sprintf("%s 평가 %d · 결측 %d", m, ok, n-ok)
		if len(whys) > 0 {
			p += "(" + strings.Join(whys, ", ") + ")"
		}
		parts = append(parts, p)
	}
	if seen {
		line("레인 A 공시 채점(가격 통과 후보, 종목 · 일 건수): %s", strings.Join(parts, " · "))
	}
}

// finRecorded 는 기간 중 재무 필터 결과가 한 번이라도 공급됐는지임(null 만이면 「기록 없음」).
func (r *reporter) finRecorded() bool {
	for _, l := range r.st[MarketKR] {
		if l.in.FinResults != nil {
			return true
		}
	}
	return false
}

func (r *reporter) notApplicableLine(line func(string, ...any)) {
	if !r.finRecorded() {
		line("재무 필터 「적용 불가」 통과: %s", reportNoRecord)
		return
	}
	var rows []string
	seen := map[string]bool{}
	for _, l := range r.st[MarketKR] {
		for _, f := range l.in.FinResults {
			for _, c := range f.NotApplicable {
				row := fmt.Sprintf("%s · %s · 업종 %s", f.Symbol, c, f.Section)
				if !seen[row] {
					seen[row] = true
					rows = append(rows, row)
				}
			}
		}
	}
	sort.Strings(rows)
	if len(rows) == 0 {
		line("재무 필터 「적용 불가」 통과: 없음(0 종목)")
		return
	}
	line("재무 필터 「적용 불가」 통과: %s (항목별 기여 분석에서 그 종목의 그 항목은 뺌)", strings.Join(rows, ", "))
}

func (r *reporter) earningsLine(line func(string, ...any)) {
	recorded, errs := false, map[string]bool{}
	for _, l := range r.st[MarketUS] {
		if l.in.Earnings != nil {
			recorded = true
		}
		for _, e := range l.in.Earnings {
			if e.EstimateError != nil && *e.EstimateError {
				errs[e.Symbol+" "+e.Quarter] = true
			}
		}
	}
	notHeld := 0
	for _, l := range r.stages(MarketUS, stageSignals) {
		for _, s := range l.sigs {
			if s.Lane == "A" && s.Reason == EarnNotHeldWindow {
				notHeld++
			}
		}
	}
	est := reportNoRecord
	if recorded {
		est = fmt.Sprintf("%d건", len(errs))
	}
	line("US 실적 구간: 추정 오류 %s · 미보유 사유: 실적 추정 구간 %d건", est, notHeld)
}

// --- 본문 -------------------------------------------------------------------------

func (r *reporter) body(b *strings.Builder) {
	// 계좌별 총자산 · 수익률 · 청산 거래 수.
	evals := []string{}
	for _, m := range []Market{MarketKR, MarketUS} {
		if ls := r.st[m]; len(ls) > 0 {
			l := ls[len(ls)-1]
			evals = append(evals, fmt.Sprintf("%s %s %s 단계 원장", m, l.ref.day, l.ref.stage))
		} else {
			evals = append(evals, string(m)+" "+reportNoRecord)
		}
	}
	fmt.Fprintf(b, "평가 기준: %s (보유 수량 × 그 단계 기준 마지막 일봉 종가, 원화 · 달러 따로 — 환전 없음)\n\n", strings.Join(evals, " · "))
	b.WriteString("| 계좌 | KRW 총자산 | KRW 수익률 | USD 총자산 | USD 수익률 | 청산 거래 |\n|---|---|---|---|---|---|\n")
	closes, err := r.closesUpTo(r.asOf)
	if err != nil {
		r.fail(err)
	}
	for k, id := range reportAccounts {
		cells := []string{id}
		for _, m := range []Market{MarketKR, MarketUS} {
			ls := r.st[m]
			switch {
			case len(ls) == 0:
				cells = append(cells, reportNoRecord, "—")
			case m == MarketUS && id != AccountA:
				cells = append(cells, "— (레인 B 는 KR 전용)", "—")
			default:
				eq, _ := r.equity(m, ls[len(ls)-1], id)
				seed := ratio(seedCash[m])
				cells = append(cells, money(m, eq), pct(quo(sub(eq, seed), seed)))
			}
		}
		cells = append(cells, fmt.Sprintf("%d", closes[k]))
		b.WriteString("| " + strings.Join(cells, " | ") + " |\n")
	}

	b.WriteString("\n## 종목별 기여(실현 + 평가, 수수료 · 세금 · 배당 포함)\n\n| 계좌 | 시장 | 종목 | 기여 |\n|---|---|---|---|\n")
	for _, id := range reportAccounts {
		for _, m := range []Market{MarketKR, MarketUS} {
			c := r.contributions(m, id)
			for _, sym := range sortedKeys(c) {
				fmt.Fprintf(b, "| %s | %s | %s | %s |\n", id, m, sym, money(m, c[sym]))
			}
		}
	}

	r.divergence(b)
	r.regimePerformance(b)

	b.WriteString("\n## B − B-noavg (KR)\n\n")
	if ls := r.st[MarketKR]; len(ls) > 0 {
		eb, _ := r.equity(MarketKR, ls[len(ls)-1], AccountB)
		en, _ := r.equity(MarketKR, ls[len(ls)-1], AccountBNoAvg)
		seed := ratio(seedCash[MarketKR])
		fmt.Fprintf(b, "- 총자산 차이 %s원 · 수익률 차이 %s%%p\n", money(MarketKR, sub(eb, en)), fmtSigned(mul(quo(sub(eb, en), seed), ratio("100")), 2))
	} else {
		b.WriteString("- " + reportNoRecord + "\n")
	}

	r.signalReturns(b)
	r.laneATakeProfit(b)
	r.usGap(b)
	r.form4(b)
	r.filterContribution(b)
	r.upsideNonPositive(b)
	r.laneALogicSection(b) // 레인 A 논리 손절(L1 — report_l1.go). 레인 B 두 절(논리 손절 기록 · 보유 중 비적정)은 「판정」 절 바로 앞 그대로
	r.logicStopRecords(b)
	r.heldNonclean(b)
}

// laneBRecorded 는 KR 신호 단계에 레인 B 공시 조립 기록이 한 번이라도 있었는지임. 기록 필드는 omitempty 라 빈 목록과 없음이 상태에서
// 같은 모양 — 둘 다 「이 기간 기록 없음」 으로 적음(없는 것을 「없음(0)」 으로 단정하지 않음).
func (r *reporter) laneBRecorded() bool {
	for _, l := range r.stages(MarketKR, stageSignals) {
		if l.in.LaneBRecords != nil {
			return true
		}
	}
	return false
}

// upsideNonPositive 는 보유 종목의 다시 계산한 상승여력이 0 이하인 날 · 종목 · 값 목록임(사람 결정 D10 82 (사) — 추정 하향은 자동화 안 함,
// 사유로만 기록: 정리 사유가 아니고 주문 없음). 보유 표지가 없는 기록(신규 후보)은 목록 대상이 아님 — 후보가 섞이면 목록이 틀림(review §37 w10).
// 값 0 도 「0 이하」 라 나열함. 표지가 빈 보유 기록 중 정밀식 상승여력을 못 낸 것은 「없음」 에 섞지 않고 따로 셈(적대 리뷰 — 결측이 0 으로 보이지 않게).
func (r *reporter) upsideNonPositive(b *strings.Builder) {
	b.WriteString("\n## 상승여력 0 이하 보유(레인 B, KR — 추정 하향: 자동화 안 함, 사유로만 기록 · 정리 사유 아님 · 주문 없음)\n\n")
	var rows, unknown []string
	for _, l := range r.stages(MarketKR, stageSignals) {
		for _, rec := range l.in.LaneBRecords {
			if !rec.Held {
				continue
			}
			if rec.UpsideNonPositive == "" {
				// 표지가 빈 보유 기록은 둘 중 하나: 정밀식이 섰고 0 초과(목록 대상 아님) · 정밀식을 못 냄(0 이하인지 모름 — 「없음」 에 섞으면 결측이 0 으로 보임).
				if len(rec.Valuation) == 0 || rec.Valuation[0].ValuationModel != ValModelPrecise || rec.Valuation[0].Status != ValStatusOK {
					unknown = append(unknown, l.ref.day+" "+rec.Symbol)
				}
				continue
			}
			v := r.rat("upside_nonpositive", rec.UpsideNonPositive)
			if v.Sign() > 0 {
				// 표지 값이 양수면 상태 결함 — 「0 이하」 목록에 양수를 적지 않고 리포트를 실패시킴.
				r.fail(fmt.Errorf("a233: report: %s %s upside_nonpositive %q is positive", l.ref.day, rec.Symbol, rec.UpsideNonPositive))
			}
			rows = append(rows, fmt.Sprintf("%s %s %s(%s)", l.ref.day, rec.Symbol, pct(v), rec.UpsideNonPositive))
		}
	}
	if !r.laneBRecorded() {
		b.WriteString("- " + reportNoRecord + "\n")
		return
	}
	if len(rows) == 0 {
		rows = []string{"없음"}
	}
	for _, row := range rows {
		b.WriteString("- " + row + "\n")
	}
	fmt.Fprintf(b, "- 상승여력 못 냄(보유 — 정밀식 적정가 없음, 0 이하인지 모름): %d건%s\n", len(unknown), subItems(unknown))
}

// logicStopRecords 는 레인 B 논리 손절 기록을 사유 · 판정 불가 · 사유 없음으로 갈라 적음(종목 · 일). 전환사채 사유에는 비율(권면총액 ÷ 자본총계)과
// 근거 접수번호를 함께 적음(사람 결정 D10 82 「나눈 값을 사유에 함께 남길 것」). 판정 불가(logic_stop 없음)와 사유 없음("")은 섞지 않음 —
// 판정 불가는 신규 매수 · 물타기를 막고(D10 66 ④), 사유 없음은 막지 않음. 비율 · 접수번호가 빈 기록은 지어내지 않고 「기록 없음」.
func (r *reporter) logicStopRecords(b *strings.Builder) {
	b.WriteString("\n## 논리 손절 기록(레인 B, KR — 종목 · 일)\n\n")
	if !r.laneBRecorded() {
		b.WriteString("- " + reportNoRecord + "\n")
		return
	}
	var cbs, others, unknown []string
	none := 0
	filing := func(id string) string {
		if id == "" {
			return "접수번호 기록 없음"
		}
		return "접수번호 " + id
	}
	for _, l := range r.stages(MarketKR, stageSignals) {
		for _, rec := range l.in.LaneBRecords {
			who := l.ref.day + " " + rec.Symbol + " 후보"
			if rec.Held {
				who = l.ref.day + " " + rec.Symbol + " 보유"
			}
			switch {
			case rec.LogicStop == nil:
				unknown = append(unknown, who)
			case *rec.LogicStop == "":
				none++
			case *rec.LogicStop == LogicStopConvertibleBond:
				ratio := "비율 기록 없음"
				if rec.LogicStopRatio != "" {
					v := r.rat("logic_stop_ratio", rec.LogicStopRatio)
					if v.Cmp(logicStopCBRatioMin) < 0 {
						// 사유 비율이 문턱(30%) 아래면 상태 결함 — 「≥ 30%」 머리 아래에 적지 않고 리포트를 실패시킴.
						r.fail(fmt.Errorf("a233: report: %s %s logic_stop_ratio %q is below the threshold", l.ref.day, rec.Symbol, rec.LogicStopRatio))
					}
					ratio = "비율 " + pct(v) + "(" + rec.LogicStopRatio + ")"
				}
				cbs = append(cbs, who+" · "+ratio+" · "+filing(rec.LogicStopFiling))
			default:
				others = append(others, who+" · "+*rec.LogicStop+" · "+filing(rec.LogicStopFiling))
			}
		}
	}
	// 기록은 종목 · 일마다 하나라 기간이 길면 많아짐 — 한 줄에 이어 붙이지 않고 머리 줄(건수) 아래 한 줄씩(review §35 와 같은 까닭).
	fmt.Fprintf(b, "- 전환사채(발행액 ÷ 자기자본 ≥ 30%%): %d건%s\n", len(cbs), subItems(cbs))
	fmt.Fprintf(b, "- 그 밖 사유: %d건%s\n", len(others), subItems(others))
	fmt.Fprintf(b, "- 판정 불가(logic_stop 없음 — 신규 매수 · 물타기 중단, 보유 유지): %d건%s\n", len(unknown), subItems(unknown))
	fmt.Fprintf(b, "- 사유 없음: %d건\n", none)
}

// divergence 는 같은 종목을 한 레인만 산 경우와 다른 레인의 마지막 신호 사유임(KR — 레인 B 는 KR 전용).
func (r *reporter) divergence(b *strings.Builder) {
	b.WriteString("\n## 레인 간 갈린 지점(KR — 한 레인만 새로 산 종목)\n\n")
	// 계좌 → 새로 산 종목 → 첫 매수 때 상대 레인의 신호 사유. 사유는 그 매수 주문을 낸 신호 단계(바로 앞 신호 단계)의 것 —
	// 기간 마지막 신호로 덮으면 갈린 시점의 규칙이 가려짐(filterContribution 과 같은 기준).
	bought := map[string]map[string]string{AccountA: {}, AccountB: {}}
	other := map[string]string{AccountA: AccountB, AccountB: AccountA}
	var orderWhy map[string]string
	for _, l := range r.st[MarketKR] {
		for _, id := range []string{AccountA, AccountB} {
			for _, t := range l.acc.Trades[id] {
				if _, seen := bought[id][t.Symbol]; seen || !r.newBuy(t) {
					continue
				}
				why, ok := orderWhy[other[id]+":"+t.Symbol]
				if !ok {
					why = "후보 아님"
				}
				if l.ref.stage == StageFills {
					why += " · " + reportFillNoDisc
				}
				bought[id][t.Symbol] = why
			}
		}
		if l.ref.stage == stageSignals {
			orderWhy = map[string]string{}
			for _, s := range l.sigs {
				why := s.Reason
				if s.Pass {
					why = "통과"
				}
				orderWhy[s.Lane+":"+s.Symbol] = why
			}
		}
	}
	for _, pair := range [][2]string{{AccountA, AccountB}, {AccountB, AccountA}} {
		var rows []string
		for _, sym := range sortedKeys(bought[pair[0]]) {
			if _, both := bought[pair[1]][sym]; both {
				continue
			}
			rows = append(rows, fmt.Sprintf("%s(%s 신호: %s)", sym, pair[1], bought[pair[0]][sym]))
		}
		list := "없음"
		if len(rows) > 0 {
			list = strings.Join(rows, ", ")
		}
		fmt.Fprintf(b, "- %s 만 산 종목: %s\n", pair[0], list)
	}
}

// regimePerformance 는 날마다(신호 단계) 계좌 총자산 변화를 그날 체결 상한을 정한 국면(전날 신호 국면)별로 합산함.
func (r *reporter) regimePerformance(b *strings.Builder) {
	b.WriteString("\n## 국면별 성과(그날 상한을 정한 전날 신호 국면별 총자산 변화 합)\n\n| 시장 | 국면 | 일수 | A | B | B-noavg |\n|---|---|---|---|---|---|\n")
	for _, m := range []Market{MarketKR, MarketUS} {
		type acc struct {
			days int
			sum  [3]*big.Rat
		}
		by := map[string]*acc{}
		prevEq := [3]*big.Rat{}
		for k := range prevEq {
			prevEq[k] = ratio(seedCash[m])
		}
		prevRegime := "첫날(직전 신호 없음)"
		for _, l := range r.stages(m, stageSignals) {
			a := by[prevRegime]
			if a == nil {
				a = &acc{sum: [3]*big.Rat{new(big.Rat), new(big.Rat), new(big.Rat)}}
				by[prevRegime] = a
			}
			a.days++
			for k, id := range reportAccounts {
				eq, _ := r.equity(m, l, id)
				a.sum[k] = add(a.sum[k], sub(eq, prevEq[k]))
				prevEq[k] = eq
			}
			g := l.acc.Ledger.Progress[m].Regime
			prevRegime = regimeLabel[g.Regime]
			switch {
			case regimeUnjudged(g.Code):
				prevRegime = reportRegimeUnjudged // 저장된 국면 값은 방어지만 방어 행에 섞지 않음(국면 쏠림 줄과 같은 가름 — 리뷰 C4)
			case prevRegime == "":
				prevRegime = "모름(" + g.Regime + ")"
			}
		}
		// US 의 B · B-noavg 칸은 금액이 아니라 해당 없음(원장은 B 계좌에도 US 현금을 두어 변화 0 이 관측값처럼 보임 — 리뷰 C9, 계좌 표와 같은 문구).
		cell := func(a *acc, k int) string {
			if m == MarketUS && reportAccounts[k] != AccountA {
				return "— (레인 B 는 KR 전용)"
			}
			return money(m, a.sum[k])
		}
		for _, name := range sortedKeys(by) {
			a := by[name]
			fmt.Fprintf(b, "| %s | %s | %d | %s | %s | %s |\n", m, name, a.days, cell(a, 0), cell(a, 1), cell(a, 2))
		}
	}
}

// signalReturnsHead 는 신호 단위 사후 수익률 절의 머리 줄과 표 머리임 — 두 시점(주)을 인자로 받아 글자를 만듦(사람 회신 D10 121 「두 report 키로 문구를 만들고」).
// 달력 일 = 7 × 주(signalReturns 계산 루프의 7*w 와 같은 식). 지금 값(4 · 8)이면 로트 C 전 고정 문구와 바이트 같음.
func signalReturnsHead(first, second int) string {
	return fmt.Sprintf("\n## 신호 단위 %d·%d주 수익(진입가 대비, 달력 %d·%d일 뒤 그날 이하 마지막 종가)\n\n| 계좌 | 시장 | 종목 | 진입일 | 진입가 | %d주 | %d주 |\n|---|---|---|---|---|---|---|\n",
		first, second, 7*first, 7*second, first, second)
}

// signalReturns 는 새 포지션 매수(신호 단위)의 진입가 대비 두 시점(reportSignalReturnsFirstWeeks · SecondWeeks 주 — 달력 7 × 주 일) 뒤 종가 수익임. 그날까지 상태가 없으면 「미도달」.
func (r *reporter) signalReturns(b *strings.Builder) {
	b.WriteString(signalReturnsHead(reportSignalReturnsFirstWeeks, reportSignalReturnsSecondWeeks))
	for _, id := range reportAccounts {
		for _, m := range []Market{MarketKR, MarketUS} {
			ls := r.st[m]
			for _, l := range ls {
				for _, t := range l.acc.Trades[id] {
					if !r.newBuy(t) {
						continue
					}
					cells := []string{id, string(m), t.Symbol, l.ref.day + fillLabel(l), t.Price}
					for _, w := range []int{reportSignalReturnsFirstWeeks, reportSignalReturnsSecondWeeks} {
						d, _ := time.Parse("2006-01-02", l.ref.day)
						target := d.AddDate(0, 0, 7*w).Format("2006-01-02")
						cells = append(cells, r.forwardReturn(m, t.Symbol, t.Price, target))
					}
					b.WriteString("| " + strings.Join(cells, " | ") + " |\n")
				}
			}
		}
	}
	b.WriteString("\n- 표시 없는 값은 최신 신호 단계의 봉 · 「(날짜 단계)」 는 최신 단계에 그 봉이 없어 더 이른 신호 단계(목표일 이후에 쓴 것)에서 찾은 봉\n")
}

func (r *reporter) forwardReturn(m Market, sym, price, target string) string {
	sig := r.stages(m, stageSignals)
	if len(sig) == 0 || sig[len(sig)-1].ref.day < target {
		return "미도달"
	}
	// 목표일 이후에 쓴 신호 단계의 일봉만 씀 — 그보다 이른 단계의 봉은 목표일 전에 끝나 묵은 종가를 수익으로 적게 됨.
	// 그 범위를 최신부터 거슬러, 단계마다 그 단계 거래일 목록에서 목표일 이하 마지막 거래일의 봉을 찾음 — 없으면(종목이 그 단계 입력에서 빠졌거나
	// 봉이 끊김) 더 이른 단계로 넘어감(외부 리뷰 셋째 지적 5, 사람 회신 2026-12-17 2번). 「봉 없음」 은 범위의 어느 단계에도 없을 때만.
	for i := len(sig) - 1; i >= 0 && sig[i].ref.day >= target; i-- {
		// 보유가 끝난 종목은 단계 계산이 봉 결함을 견디고 넘기므로(후보 무효 처리), 여기서도 리포트를 깨지 않고 칸에만 적음.
		// 결함 단계를 넘어 더 이른 단계의 값을 적지 않음(틀린 수를 내지 않는 쪽).
		s, err := seriesAt(m, sig[i], sym)
		if err != nil {
			return "봉 결함"
		}
		want := ""
		for _, d := range sig[i].in.Day.TradingDays {
			if d <= target {
				want = d
			}
		}
		var last *dayBar
		for j := range s {
			if s[j].date <= target {
				last = &s[j]
			}
		}
		if last == nil || last.date != want {
			continue
		}
		p := r.num("price", price)
		if p.Sign() == 0 {
			return "진입가 0"
		}
		v := pct(sub(quo(last.close, p), ratio("1")))
		if i != len(sig)-1 {
			v += " (" + sig[i].ref.day + " 단계)" // 최신 단계가 아닌 곳에서 찾은 봉 — 어느 단계인지 같이 적음
		}
		return v
	}
	return "봉 없음"
}

// laneATakeProfit 는 레인 A 목표가 1/2 익절의 평균 보유 거래일과, 매입 시 52주 고가 대비 -40% 이하였던 종목만 따로 같은 값을 냄.
func (r *reporter) laneATakeProfit(b *strings.Builder) {
	b.WriteString("\n## 레인 A 익절(목표가 1/2)\n\n")
	type open struct {
		day, high52 string
		price       *big.Rat
	}
	var all, deep []int
	full := 0 // 절반 내림이 0 이라 전량으로 판 목표 도달(D10 83 2) — 목표 도달로 세고 따로 표시
	for _, m := range []Market{MarketKR, MarketUS} {
		ls := r.st[m]
		if len(ls) == 0 {
			continue
		}
		days := ls[len(ls)-1].in.Day.TradingDays
		held := map[string]open{}
		var prev *Ledger
		for i := range ls {
			l := ls[i]
			for _, t := range l.acc.Trades[AccountA] {
				switch {
				case r.newBuy(t):
					h := ""
					if prev != nil {
						for _, a := range prev.Accounts {
							if a.ID != AccountA {
								continue
							}
							for _, o := range a.Orders {
								if o.Market == m && o.Symbol == t.Symbol && o.New {
									h = o.High52
								}
							}
						}
					}
					held[t.Symbol] = open{day: l.ref.day, high52: h, price: r.num("price", t.Price)}
				case t.Kind == TradeTakeProfit && (t.Reason == "target_half" || t.Reason == reasonTargetFull):
					o, ok := held[t.Symbol]
					if !ok {
						continue
					}
					if t.Reason == reasonTargetFull {
						full++
					}
					n := 0
					for _, d := range days {
						if d > o.day && d <= l.ref.day {
							n++
						}
					}
					all = append(all, n)
					if o.high52 != "" && o.price.Cmp(mul(r.num("high52", o.high52), reportTargetDeepHigh52Ratio)) <= 0 {
						deep = append(deep, n)
					}
				}
				if c, _ := isClose(t); c {
					delete(held, t.Symbol)
				}
			}
			if len(l.acc.Ledger.Accounts) > 0 {
				prev = &ls[i].acc.Ledger
			}
		}
	}
	// 표시용 수치(사용자 결정 2026-12-07) — 해당 건이 없으면 0 이 아니라 「—」.
	avg := func(xs []int) string {
		if len(xs) == 0 {
			return "—"
		}
		sum := 0
		for _, x := range xs {
			sum += x
		}
		return fmt.Sprintf("%d건 · 평균 보유 %s거래일", len(xs), big.NewRat(int64(sum), int64(len(xs))).FloatString(1))
	}
	fmt.Fprintf(b, "- 전체: %s · 그중 절반 불가로 전량 익절 %d건\n", avg(all), full)
	fmt.Fprintf(b, "- 매입 시 52주 고가 대비 -40%% 이하였던 종목: %s (목표가가 사실상 진입가 + 2 × 진입 ATR — 52주 고가가 멀어 min 의 2 ATR 쪽)\n", avg(deep))
	r.laneAOtherTakeProfit(b)
}

// reportGapSymbolBefore 는 IndexSymbol 이 빈 US 체결 단계의 프록시 이름임. 그 칸이 생기기 전 코드는 갭 분봉을 늘 ONEQ 로 받았음(D10 180).
// 지난 기록의 사실이라 고정 글자로 둠 — supplyIndex 의 지금 값에서 읽으면 프록시를 바꿀 때마다 옛 날짜의 이름이 같이 바뀜.
const reportGapSymbolBefore = "ONEQ"

// usGap 은 US 갭 프록시(ETF 실제 체결 봉)의 날마다 종목 · α · β 와 프록시마다의 기간 분포, 판정 불가 일수임 — 저장된 분봉 입력에서 다시 계산함.
// 프록시를 섞어 한 줄로 내지 않음(자주 끊기는 종목과 아닌 종목의 분포가 하나로 보임). 잰 날이 0 이면 「US 기록 없음」.
func (r *reporter) usGap(b *strings.Builder) {
	b.WriteString("\n## US 갭 프록시(첫 체결 오프셋 α · 마지막 체결 오프셋 β, 분)\n\n| 날짜 | 프록시 | α | β | 판정 |\n|---|---|---|---|---|\n")
	type proxyStat struct {
		alphas, betas         []int
		unavailable, measured int
	}
	stats := map[string]*proxyStat{}
	var order []string // 처음 나온 순서(맵 순회는 순서가 흔들림)
	for _, l := range r.stages(MarketUS, StageFills) {
		if l.in.Fills == nil {
			continue
		}
		symbol := l.in.Fills.IndexSymbol
		if symbol == "" {
			symbol = reportGapSymbolBefore
		}
		st := stats[symbol]
		if st == nil {
			st = &proxyStat{}
			stats[symbol] = st
			order = append(order, symbol)
		}
		st.measured++
		g, err := l.in.Fills.IndexGap()
		if err != nil {
			r.fail(fmt.Errorf("US %s gap: %w", l.ref.day, err))
			continue
		}
		show := func(p *int, into *[]int) string {
			if p == nil {
				return "—"
			}
			*into = append(*into, *p)
			return fmt.Sprintf("%d", *p)
		}
		verdict := g.Status
		if g.Status != StatusOK {
			st.unavailable++
			verdict = "판정 불가 — " + g.Reason
		}
		fmt.Fprintf(b, "| %s | %s | %s | %s | %s |\n", l.ref.day, symbol, show(g.AlphaMin, &st.alphas), show(g.BetaMin, &st.betas), verdict)
	}
	dist := func(xs []int) string {
		if len(xs) == 0 {
			return "값 없음"
		}
		s := slices.Clone(xs)
		sort.Ints(s)
		n := len(s)
		med := big.NewRat(int64(s[(n-1)/2]+s[n/2]), 2)
		return fmt.Sprintf("%d · %s · %d", s[0], med.FloatString(1), s[n-1])
	}
	// 잰 날(분봉 입력이 있는 US 체결 단계)이 0 이면 「판정 불가 0일」 이 아니라 기록 없음(외부 리뷰 셋째 지적 6, 사람 회신 2026-12-17 2번 —
	// 기록 없음 / 0건 / N건을 가름). Fills 가 없는 US 체결 단계는 위에서 건너뛰므로 잰 날에 안 들어감.
	b.WriteString("\n")
	if len(order) == 0 {
		b.WriteString("- US 기록 없음\n")
		return
	}
	for _, symbol := range order {
		st := stats[symbol]
		fmt.Fprintf(b, "- %s 분포(최소 · 중앙 · 최대): α %s / β %s · 판정 불가 %d일(잰 날 %d일)\n", symbol, dist(st.alphas), dist(st.betas), st.unavailable, st.measured)
	}
}

func (r *reporter) form4(b *strings.Builder) {
	b.WriteString("\n## Form 4 클러스터 플래그(US)\n\n- " + reportForm4Note + "\n")
	recorded := false
	rows := map[string]bool{}
	unavailable := 0
	for _, l := range r.st[MarketUS] {
		if l.in.Form4 != nil {
			recorded = true
		}
		for _, f := range l.in.Form4 {
			if f.Status == Form4StatusUnavailable {
				unavailable++
			}
			if f.Cluster != nil && *f.Cluster {
				rows[fmt.Sprintf("%s (창 %s ~ %s, 보고자 %d명)", f.Symbol, f.WindowStart, f.WindowEnd, len(f.Reporters))] = true
			}
		}
	}
	if recorded {
		// 대상 범위(D10 71 승인)와 확인 불가 건수 — 확인 불가를 0 건 플래그로 읽히지 않게.
		fmt.Fprintf(b, "- Form 4 기록 대상 = 가격 선판정을 통과한 US 레인 A 후보 · 확인 불가 %d건(종목 · 일)\n", unavailable)
	}
	switch {
	case !recorded:
		b.WriteString("- " + reportNoRecord + "\n")
	case len(rows) == 0:
		b.WriteString("- 플래그 0건\n")
	default:
		for _, row := range sortedKeys(rows) {
			b.WriteString("- " + row + "\n")
		}
	}
}

// laneBTrade 은 계좌 B(KR)의 매매(포지션) 하나임 — 새 매수(newBuy)가 열고 보유 수량이 0 이 되는 매도가 닫음.
type laneBTrade struct {
	symbol string
	fin    *FinResult // 그 새 매수를 낸 신호 단계(체결 단계 바로 앞 신호 단계)의 그 종목 재무 결과 — 없으면 nil
	sum    *big.Rat   // 기여 = 매도 금액 − 수수료 − 매수 금액 − 수수료 + 배당 + (끝에 열려 있으면) 끝 평가액
}

// laneBPositions 는 계좌 B 의 KR 매매를 단계 순서로 걸어 매매 단위로 가름(외부 리뷰 셋째 묶음 지적 4, 사람 회신 2026-12-17 2번 —
// 같은 종목 재매수 때 앞 매매 손익이 뒤 매수의 필터로 옮겨가지 않게). 새 매수 뒤 그 종목의 추가 매수 · 매도 · 배당은 열린 매매에,
// 끝 평가액은 끝에 열려 있는 매매에만 귀속함. 열린 매매가 없는 금액(상태 앞에서 연 보유 등)은 rest 로 — 매매 합 + rest = contributions(KR, B) 합.
func (r *reporter) laneBPositions() (out []*laneBTrade, rest *big.Rat) {
	rest = new(big.Rat)
	open := map[string]*laneBTrade{}
	addTo := func(sym string, x *big.Rat) {
		if p := open[sym]; p != nil {
			p.sum = add(p.sum, x)
		} else {
			rest = add(rest, x)
		}
	}
	var orderFin map[string]FinResult
	ls := r.st[MarketKR]
	for _, l := range ls {
		if l.ref.stage == stageSignals {
			orderFin = map[string]FinResult{}
			for _, f := range l.in.FinResults {
				orderFin[f.Symbol] = f
			}
		}
		// 배당은 체결 단계에서 그날 체결보다 먼저 적립되므로(FillPhase: applyDividends → fillDay) 같은 단계 안에서도 매매보다 먼저 귀속함.
		for _, e := range l.acc.Events {
			if e.Account == AccountB && e.Kind == EventDividend {
				addTo(e.Symbol, r.num("dividend", e.Detail))
			}
		}
		for _, t := range l.acc.Trades[AccountB] {
			if r.newBuy(t) {
				p := &laneBTrade{symbol: t.Symbol, sum: new(big.Rat)}
				// 매수 시점의 필터 결과로 셈: 체결 단계의 새 매수는 바로 앞 신호 단계(그 주문을 낸 단계)의 결과에만 묶음 — 뒤에 바뀐 결과로 공을 옮기지 않음.
				if f, ok := orderFin[t.Symbol]; ok && l.ref.stage != stageSignals {
					p.fin = &f
				}
				open[t.Symbol] = p
				out = append(out, p)
			}
			amt, fee := r.num("amount", t.Amount), r.num("fee", t.Fee)
			if t.Side == SideBuy {
				addTo(t.Symbol, new(big.Rat).Neg(add(amt, fee)))
			} else {
				addTo(t.Symbol, sub(amt, fee))
			}
			if closed, err := isClose(t); err != nil {
				r.fail(fmt.Errorf("KR %s B %s: %w", l.ref.day, t.Symbol, err))
			} else if closed {
				delete(open, t.Symbol)
			}
		}
	}
	if len(ls) > 0 {
		_, vals := r.equity(MarketKR, ls[len(ls)-1], AccountB)
		for _, sym := range sortedKeys(vals) {
			addTo(sym, vals[sym])
		}
	}
	return out, rest
}

// filterContribution 은 레인 B(계좌 B)의 매매(새 매수 → 보유 0) 기여를 재무 필터 항목별로 합산함 — 그 매매를 연 매수의 필터 결과에서
// 그 항목이 통과(pass)인 매매만 넣고, 「적용 불가」로 통과한 매매는 그 항목에서 빼고 종목을 적음(D6 · D9 — 필터를 못 건 매매의 결과를 그 항목의 공으로 세지 않음).
// 필터 결과가 없는 새 매수는 어느 항목에도 넣지 않고 따로 한 줄(0 이면 0 · 없음).
func (r *reporter) filterContribution(b *strings.Builder) {
	b.WriteString("\n## 재무 필터 항목별 기여(레인 B, 적용 불가 제외)\n\n")
	if !r.finRecorded() {
		b.WriteString("- " + reportNoRecord + "\n")
		return
	}
	b.WriteString("- 기여는 매매 단위(새 매수 → 보유 0 — 매수 · 매도 · 배당과 끝 평가를 그 매매에 귀속), 그 매수를 낸 신호 단계의 필터 결과에만 셈\n")
	pos, _ := r.laneBPositions()
	type row struct {
		n, excluded int
		syms, exSym map[string]bool
		sum         *big.Rat
	}
	rows := map[string]*row{}
	noFin, noFinSym := 0, map[string]bool{}
	for _, p := range pos {
		if p.fin == nil {
			noFin++
			noFinSym[p.symbol] = true
			continue
		}
		for _, c := range p.fin.Checks {
			rw := rows[c.Check]
			if rw == nil {
				rw = &row{sum: new(big.Rat), syms: map[string]bool{}, exSym: map[string]bool{}}
				rows[c.Check] = rw
			}
			switch {
			// 적용 불가는 검사 상태 하나로만 판정 — FinResult.NotApplicable 은 FinEvaluate 가 이 상태에서 만든 파생 목록(finfilter.go)이라 둘을 OR 하면 판정이 둘이 됨.
			case c.Status == FinStatusNotApplicable:
				rw.excluded++
				rw.exSym[p.symbol] = true
			case c.Status == FinStatusPass:
				rw.n++
				rw.syms[p.symbol] = true
				rw.sum = add(rw.sum, p.sum)
			}
		}
	}
	names := func(m map[string]bool) string {
		if len(m) == 0 {
			return "없음"
		}
		return strings.Join(sortedKeys(m), ", ")
	}
	if len(rows) == 0 {
		b.WriteString("- 필터 결과가 있는 레인 B 매매 없음\n")
	}
	for _, name := range sortedKeys(rows) {
		rw := rows[name]
		fmt.Fprintf(b, "- %s: 통과 매매 %d(종목 %d) · B 기여 합 %s · 적용 불가로 뺀 매매 %d(종목 %s) (매수는 체결 단계 — %s)\n",
			name, rw.n, len(rw.syms), money(MarketKR, rw.sum), rw.excluded, names(rw.exSym), reportFillNoDisc)
	}
	fmt.Fprintf(b, "- 필터 결과 없는 새 매수(그 매수를 낸 신호 단계에 그 종목 재무 결과 없음 — 어느 항목에도 넣지 않음): 매매 %d · 종목 %s\n", noFin, names(noFinSym))
}

// fillLabel 은 체결 단계 매매에 다는 표시임 — 상태 필드가 아니라 단계 종류에서 나옴(체결 단계는 공시를 부르지 않음, D10 71).
func fillLabel(l loaded) string {
	if l.ref.stage == StageFills {
		return " (" + reportFillNoDisc + ")"
	}
	return ""
}

// fillStageLine 은 체결 단계 수(두 시장 합)와 그 단계가 공시 없이 가격만 쓴다는 문장임(D10 71).
func (r *reporter) fillStageLine(line func(string, ...any)) {
	n := len(r.stages(MarketKR, StageFills)) + len(r.stages(MarketUS, StageFills))
	line("체결 단계 %d회: %s(가격만 씀 — 공시 판정은 그 주문을 낸 신호 단계의 것)", n, reportFillNoDisc)
}

// laneAScoresOf 는 시장 m 신호 단계들의 레인 A 공시 기록임(기록이 한 번도 없으면 recorded=false — 「기록 없음」).
func (r *reporter) laneAScoresOf(m Market) (scores []LaneAScore, recorded bool) {
	for _, l := range r.stages(m, stageSignals) {
		if l.in.LaneAScores != nil {
			recorded = true
			scores = append(scores, l.in.LaneAScores...)
		}
	}
	return scores, recorded
}

// formatErrorLine 은 시장별 공시 응답 형식 오류 건수임(D10 71): 문서 건수(형식 결측 사유 수)와 종목 · 일 건수(그런 사유가 하나라도 있는 기록 수).
func (r *reporter) formatErrorLine(line func(string, ...any)) {
	var parts []string
	for _, m := range []Market{MarketKR, MarketUS} {
		scores, recorded := r.laneAScoresOf(m)
		if !recorded {
			parts = append(parts, string(m)+" "+reportNoRecord)
			continue
		}
		docs, rows := 0, 0
		for _, s := range scores {
			n := 0
			for _, why := range s.Missing {
				if discFormatMiss(why) {
					n++
				}
			}
			docs += n
			if n > 0 {
				rows++
			}
		}
		parts = append(parts, fmt.Sprintf("%s 문서 %d · 종목·일 %d", m, docs, rows))
	}
	line("공시 응답 형식 오류(응답 형식 오류 — 문서 건수 · 종목·일 건수): %s", strings.Join(parts, " · "))
}

// disclosureGapLines 는 사람 결정 D10 72 의 두 줄임(시장별, 신호 단계 기록 기준):
//   - 공시 원문 없음(메우기): 그날 원문이 없어 결측이 난 종목 · 일 건수(<문서>_backfill_no_original 사유가 하나라도 있는 기록 수).
//   - 공시 갱신 못 함(한도): 종목 · 일 건수와 단계 날짜별 종목 전부(「그날 갱신을 못 한 종목이 있으면 리포트에 건수와 종목을 남깁니다」).
func (r *reporter) disclosureGapLines(line func(string, ...any)) {
	var bf, df []string
	for _, m := range []Market{MarketKR, MarketUS} {
		recorded, nb, nd := false, 0, 0
		var days []string
		for _, l := range r.stages(m, stageSignals) {
			if l.in.LaneAScores == nil {
				continue
			}
			recorded = true
			var syms []string
			for _, s := range l.in.LaneAScores {
				if slices.ContainsFunc(s.Missing, discBackfillMiss) {
					nb++
				}
				if slices.Contains(s.Missing, disclosureGapDeferred) {
					syms = append(syms, s.Symbol)
				}
			}
			if len(syms) > 0 {
				nd += len(syms)
				days = append(days, l.ref.day+": "+strings.Join(syms, " "))
			}
		}
		if !recorded {
			bf, df = append(bf, string(m)+" "+reportNoRecord), append(df, string(m)+" "+reportNoRecord)
			continue
		}
		bf = append(bf, fmt.Sprintf("%s %d", m, nb))
		d := fmt.Sprintf("%s %d", m, nd)
		if len(days) > 0 {
			d += "(" + strings.Join(days, "; ") + ")"
		}
		df = append(df, d)
	}
	line("공시 원문 없음(메우기 — 종목·일 건수): %s", strings.Join(bf, " · "))
	line("공시 갱신 못 함(한도 — 종목·일 건수와 종목): %s", strings.Join(df, " · "))
}

// gapRec 는 공시 기록 하나의 종목과 결측 사유임(otherRecordGapLines 가 두 기록 종류를 같은 식으로 세려고 씀).
type gapRec struct {
	sym  string
	miss []string
}

// otherRecordGapLines 는 레인 A 점수 기록 밖 두 기록 종류(레인 B 기록 · 레인 A 논리 손절 기록)의 공시 결측 건수임(리뷰 C5 — 위 세 줄
// formatErrorLine · disclosureGapLines 는 레인 A 점수 기록만 세어 보유 종목의 「갱신 못 함」 이 빠졌음, D10 71 · 72). 기록 종류마다 한 줄:
// 형식 오류(문서 건수 · 종목·일) / 원문 없음(종목·일) / 갱신 못 함(종목·일과 날짜별 종목). 판정은 위 세 줄과 같은 도우미. 한 종목이 두 기록 종류에
// 다 있으면 줄마다 세므로 세 줄과 합치지 않음. 기록이 한 번도 없으면 「기록 없음」(0 으로 적지 않음), 레인 B 의 US 는 해당 없음.
func (r *reporter) otherRecordGapLines(line func(string, ...any)) {
	for _, f := range []struct {
		name  string
		laneB bool
		of    func(in StageInput) ([]gapRec, bool)
	}{
		{"레인 B 공시 기록", true, func(in StageInput) ([]gapRec, bool) {
			var out []gapRec
			for _, x := range in.LaneBRecords {
				out = append(out, gapRec{x.Symbol, x.Missing})
			}
			return out, in.LaneBRecords != nil
		}},
		{"레인 A 논리 손절 기록", false, func(in StageInput) ([]gapRec, bool) {
			var out []gapRec
			for _, x := range in.LaneALogic {
				out = append(out, gapRec{x.Symbol, x.Missing})
			}
			return out, in.LaneALogic != nil
		}},
	} {
		var parts []string
		for _, m := range []Market{MarketKR, MarketUS} {
			if f.laneB && m == MarketUS {
				parts = append(parts, string(m)+" — (레인 B 는 KR 전용)")
				continue
			}
			recorded, docs, rows, nb, nd := false, 0, 0, 0, 0
			var days []string
			for _, l := range r.stages(m, stageSignals) {
				recs, ok := f.of(l.in)
				if !ok {
					continue
				}
				recorded = true
				var syms []string
				for _, x := range recs {
					n := 0
					for _, why := range x.miss {
						if discFormatMiss(why) {
							n++
						}
					}
					docs += n
					if n > 0 {
						rows++
					}
					if slices.ContainsFunc(x.miss, discBackfillMiss) {
						nb++
					}
					if slices.Contains(x.miss, disclosureGapDeferred) {
						syms = append(syms, x.sym)
					}
				}
				if len(syms) > 0 {
					nd += len(syms)
					days = append(days, l.ref.day+": "+strings.Join(syms, " "))
				}
			}
			if !recorded {
				parts = append(parts, string(m)+" "+reportNoRecord)
				continue
			}
			d := fmt.Sprintf("%s 형식 오류 문서 %d · 종목·일 %d / 원문 없음 %d / 갱신 못 함 %d", m, docs, rows, nb, nd)
			if len(days) > 0 {
				d += "(" + strings.Join(days, "; ") + ")"
			}
			parts = append(parts, d)
		}
		line("%s의 결측(위 세 줄은 레인 A 점수 기록만 셈 — 종목·일 건수): %s", f.name, strings.Join(parts, " · "))
	}
}

// dpsBasisLine 은 시장별 주당 배당 근거 건수임(종목 · 일) — 지급 기준(cash_paid)은 선언 값이 아님을 표시(D10 56).
func (r *reporter) dpsBasisLine(line func(string, ...any)) {
	var parts []string
	for _, m := range []Market{MarketKR, MarketUS} {
		scores, recorded := r.laneAScoresOf(m)
		if !recorded {
			parts = append(parts, string(m)+" "+reportNoRecord)
			continue
		}
		n := map[string]int{}
		for _, s := range scores {
			n[s.DPSBasis]++
		}
		parts = append(parts, fmt.Sprintf("%s 공시 값 %d · 지급 기준 %d · 3년 무배당 %d", m, n[DPSBasisReported], n[DPSBasisCashPaid], n[DPSBasisNoDividend3y]))
	}
	line("주당 배당 근거(종목 · 일 건수): %s", strings.Join(parts, " · "))
}

// usEarningsReasonLine 은 US 실적 구간 판정 까닭별 건수임(가격 통과 후보, 종목 · 일). 기록이 없으면 줄 없음.
func (r *reporter) usEarningsReasonLine(line func(string, ...any)) {
	scores, recorded := r.laneAScoresOf(MarketUS)
	if !recorded {
		return
	}
	n := map[string]int{}
	for _, s := range scores {
		if s.USEarnings != "" {
			n[s.USEarnings]++
		}
	}
	var parts []string
	for _, k := range sortedKeys(n) {
		parts = append(parts, fmt.Sprintf("%s %d", k, n[k]))
	}
	if len(parts) == 0 {
		parts = []string{"0건"}
	}
	line("US 실적 구간 판정(가격 통과 후보, 종목 · 일 건수): %s", strings.Join(parts, ", "))
}

// atrRuleLines 는 ATR 규칙의 기록 코드 · 값 필드를 사람 말로 바꾼 머리 줄 셋임(사람 결정 D10 79 · 81 G6 — 기록은 짧은 코드, 리포트가 문장으로).
//   - 「ATR 결측 — 손절선 미정」: 신규 진입 주문을 안 낸 not_held atr_unavailable · atr_zero(0 도 결측 — 코드만 나누고 새 문구 없음, 회신 2026-12-10 16:40)
//     (물타기 금지 averaging_blocked 의 같은 코드는 세지 않음),
//     같은 줄 끝 「손절선 0 이하」: not_held stop_not_positive(신호 단계 주문 없음 · 체결 단계 그 주문만 안 삼).
//   - 「52주 고가가 진입가 아래 — 2 ATR 기준 적용」: 그 사유가 붙은 레인 A 진입 체결.
//     같은 줄 끝 「3 × ATR_eff 가 D 종가의 25% 초과」: not_held stop_too_wide(D10 83 6 — 진입 주문 없음).
//   - 손절 · 목표 · 분할 매도 체결마다 날짜 · 계좌 · 종목 · 규칙 값 문장(level)을 머리 줄 아래 한 줄씩(review §35 — 한 줄에 이어 붙이면 기간이 길 때 못 읽음),
//     물타기 뒤 단계에는 「평단 변동으로 단계 하향」.
func (r *reporter) atrRuleLines(line func(string, ...any)) {
	var miss, neg, wide, low, heads, exits []string
	for _, m := range []Market{MarketKR, MarketUS} {
		if len(r.st[m]) == 0 {
			nr := string(m) + " " + reportNoRecord
			miss, neg, wide, low, heads = append(miss, nr), append(neg, nr), append(wide, nr), append(low, nr), append(heads, nr)
			continue
		}
		var ms, ns, ws, ls []string
		n := 0
		for _, l := range r.st[m] {
			for _, e := range l.acc.Events {
				if e.Kind != EventNotHeld {
					continue
				}
				switch e.Reason {
				case ReasonATRUnavailable, ReasonATRZero:
					ms = append(ms, e.Account+" "+e.Symbol)
				case ReasonStopNotPositive: // 신호 단계(종가 기준) · 체결 단계(체결가 기준) 둘 다
					ns = append(ns, e.Account+" "+e.Symbol)
				case ReasonStopTooWide:
					ws = append(ws, e.Account+" "+e.Symbol)
				}
			}
			for _, id := range reportAccounts {
				for _, t := range l.acc.Trades[id] {
					if t.Side == SideBuy && t.Reason == TradeReasonHigh52BelowEntry {
						ls = append(ls, id+" "+t.Symbol)
					}
					if why := exitPhrase(t); why != "" {
						exits = append(exits, string(m)+" "+l.ref.day+" "+id+" "+t.Symbol+" "+why)
						n++
					}
				}
			}
		}
		count := func(xs []string) string {
			if len(xs) == 0 {
				return string(m) + " 0"
			}
			return fmt.Sprintf("%s %d(%s)", m, len(xs), strings.Join(xs, ", "))
		}
		miss, neg, wide, low = append(miss, count(ms)), append(neg, count(ns)), append(wide, count(ws)), append(low, count(ls))
		heads = append(heads, fmt.Sprintf("%s %d건", m, n))
	}
	line("%s(신규 진입 주문 없음 — 계좌·종목·일 건수와 종목): %s · 손절선 0 이하 %s · 3 × ATR_eff 가 D 종가의 25%% 초과(stop_too_wide) %s",
		reportATRMissing, strings.Join(miss, " · "), strings.Join(neg, " · "), strings.Join(wide, " · "))
	line("%s(레인 A 진입 체결 건수와 종목): %s", reportHigh52BelowEntry, strings.Join(low, " · "))
	line("손절 · 목표 · 분할 매도 체결(사유 — 규칙 값): %s%s", strings.Join(heads, " · "), subItems(exits))
}

// subItems 는 머리 줄 아래 들여 쓴 항목 줄들임(머리 줄의 줄바꿈은 line 이 붙임). 항목이 없으면 빈 문자열.
func subItems(xs []string) string {
	if len(xs) == 0 {
		return ""
	}
	return "\n  - " + strings.Join(xs, "\n  - ")
}

// v3ReasonLines 는 V3 가 원장에 남기는 새 사유의 머리 줄임(review §38): 60일선 이탈 절반의 내림이 0 이라 전량 판 시가 매도(D10 83 2),
// 사다리 소진(7단계 종료 — D10 83 4, held 사건), 물타기 안 한 사유별 건수(review §34 — ATR 결측 · 3차 소진 · 판정 불가 · 발동가 가드를 한 덩어리로 섞지 않음).
// 물타기 사유는 날마다 보유 종목마다 남으므로 괄호에는 계좌 · 종목을 한 번씩만 적고 건수는 사건 수로 셈. 모르는 사유는 「그 밖」 으로 따로 적음(조용히 빠지지 않게).
func (r *reporter) v3ReasonLines(line func(string, ...any)) {
	line("60일선 이탈 절반 축소 — 절반 불가로 전량 매도(계좌·종목·일 건수와 종목): %s", r.marketList(false, func(m Market) (int, []string) {
		var xs []string
		for _, l := range r.st[m] {
			for _, id := range reportAccounts {
				for _, t := range l.acc.Trades[id] {
					if t.Kind == TradeOpenSell && t.Reason == "ma60_break_volume:"+TradeReasonHalfUnavailable {
						xs = append(xs, l.ref.day+" "+id+" "+t.Symbol+" "+t.Qty+"주")
					}
				}
			}
		}
		return len(xs), xs
	}))
	line("사다리 소진(7단계 종료)(레인 B — 8단계 이상 가격, 더 팔지 않음 · 계좌·종목·일 건수와 종목): %s", r.marketList(true, func(m Market) (int, []string) {
		var xs []string
		for _, l := range r.st[m] {
			for _, e := range l.acc.Events {
				if e.Kind == EventHeld && e.Reason == ReasonLadderExhausted {
					xs = append(xs, l.ref.day+" "+e.Account+" "+e.Symbol)
				}
			}
		}
		return len(xs), xs
	}))
	// 물타기 사건의 열쇠: 3차 소진은 사건 종류, 물타기 금지는 그 사유 코드. atr_zero 는 「ATR 결측(atr_unavailable)」 줄에 함께 셈
	// (0 도 결측 — 코드만 나누고 새 문구 · 새 줄 없음, 회신 2026-12-10 16:40 1절).
	key := func(e Event) (string, bool) {
		switch e.Kind {
		case EventAveragingExhausted:
			return EventAveragingExhausted, true
		case EventAveragingBlocked:
			if e.Reason == ReasonATRZero {
				return ReasonATRUnavailable, true
			}
			return e.Reason, true
		}
		return "", false
	}
	known := []struct{ code, label string }{
		{ReasonAvgTriggerNotBelow, "발동가 ≥ 직전 매수가(trigger_not_below_last_buy)"},
		{ReasonATRUnavailable, "ATR 결측(atr_unavailable)"},
		{EventAveragingExhausted, "3차 소진(averaging_exhausted)"},
		{"logic_stop_unknown", "논리 손절 판정 불가(logic_stop_unknown)"},
	}
	isKnown, other := map[string]bool{}, map[string]bool{}
	for _, c := range known {
		isKnown[c.code] = true
	}
	for _, m := range []Market{MarketKR, MarketUS} {
		for _, l := range r.st[m] {
			for _, e := range l.acc.Events {
				if k, ok := key(e); ok && !isKnown[k] {
					other[k] = true
				}
			}
		}
	}
	for _, k := range sortedKeys(other) {
		label := "그 밖 " + k
		if k == "" {
			label = "그 밖 (빈 사유)"
		}
		known = append(known, struct{ code, label string }{k, label})
	}
	var rows []string
	for _, c := range known {
		rows = append(rows, c.label+": "+r.marketList(true, func(m Market) (int, []string) {
			n, seen := 0, map[string]bool{}
			var names []string
			for _, l := range r.st[m] {
				for _, e := range l.acc.Events {
					if k, ok := key(e); ok && k == c.code {
						n++
						if who := e.Account + " " + e.Symbol; !seen[who] {
							seen[who] = true
							names = append(names, who)
						}
					}
				}
			}
			return n, names
		}))
	}
	line("물타기 안 함(계좌·종목·일 건수와 계좌 · 종목, 사유별):%s", subItems(rows))
}

// exitPhrase 는 손절 · 익절 체결 하나의 사람 말 사유임(규칙 값 = 체결의 level). 그 밖 체결은 "".
// 모르는 익절 · 손절 사유는 빼지 않고 「그 밖」 으로 원문 글자와 함께 적음(review §39 (d) · D10 92 조건 4 — 조용히 빠지지 않게).
func exitPhrase(t Trade) string {
	switch {
	case t.Kind == TradeStop:
		s := "3 ATR 손절 — " + t.Level + " 이탈"
		switch t.Reason {
		case TradeReasonDelayedStop:
			s += " · 지연 손절"
		case "":
		default:
			s += " · 그 밖(" + reasonText(t.Reason) + ")"
		}
		return s
	case t.Kind == TradeTakeProfit && t.Reason == "target_half":
		return "목표가 1/2 익절 — " + t.Level + " 도달"
	case t.Kind == TradeTakeProfit && t.Reason == reasonTargetFull:
		if q, ok := new(big.Rat).SetString(t.Qty); ok && q.Cmp(big.NewRat(1, 1)) == 0 {
			// 사람 결정 D10 83 2 원문 「1주 포지션, 절반 불가로 전량 익절」. 값 비교임 — US 원장 표기 "1.0000" 도 1주, 읽기 실패는 1 로 안 침.
			return "목표가 전량 익절 — " + t.Level + " 도달 · 1주 포지션, 절반 불가로 전량 익절"
		}
		// 소수 주 등(사람 D10 88 「보유 전량(0.43주)」 · D10 92 조건 5 — 수량은 원장 표기 그대로, 「절반 내림 0」 사유를 함께).
		return "목표가 전량 익절 — " + t.Level + " 도달 · 보유 전량(" + t.Qty + "주) · 절반 내림 0 — 절반 불가로 전량 익절"
	case t.Kind == TradeTakeProfit:
		step, lowered, ok := stepReason(t.Reason)
		if !ok {
			return "그 밖 익절(" + reasonText(t.Reason) + ") — " + t.Level + " 도달"
		}
		s := "분할 매도 " + step + "단계 — " + t.Level + " 도달"
		if lowered {
			s += " · " + reportAvgLowered
		}
		return s
	}
	return ""
}
