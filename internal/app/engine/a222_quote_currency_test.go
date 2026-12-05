package engine_test

// a222 — 청산 관측은 포지션 시장과 다른 알려진 통화(KRW · USD) 꼬리표에 오규모 방향 숫자가 붙은 시세로 판정하지 않음(design 「시험」 1~6).
//
// 실제 저널 · 실제 Guardian · 진짜 알림기(기록 전용) · a090 전용 로거 · 가짜 시세(a090Setup). 가격 · 수량은 전부 합성 값 — 실계좌 · 실 시세 호출 0.
// 원인 문자열 · 경고 이벤트 이름은 상수와 비교하지 않고 문자로 고정함(a102 — 상수끼리 비교하면 값이 바뀌어도 통과함).

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/app/engine"
	"github.com/JungHoonGhae/tossinvest-cli/internal/execgw"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/redact"
)

const (
	a222Cause     = "quote_currency_mismatch"
	a222WarnEvent = "exit.quote_currency_mismatch"
)

// a222Setup 은 a090 고정물(기록 전용 알림기 · a090 로거)에 추적 하한 토글과 눌림 기록 핸들을 더함.
func a222Setup(t *testing.T, on bool) *a090Fixture {
	t.Helper()
	open := a218OpenMarks(t)
	return a090Setup(t, func(o *engine.ExitObserverOptions) {
		o.TrailingFloor = on
		if on {
			o.GivebackMarks = open(o.Journal.Path())
		}
	})
}

// a222Quote 는 기호의 가격과 통화 꼬리표를 명시 맵으로 정함(D4 기본 규칙을 쓰지 않음 — 시험이 꼬리표를 직접 고름).
func a222Quote(f *a090Fixture, symbol string, price float64, currency string) {
	f.prices.last[symbol] = price
	if f.prices.currencies == nil {
		f.prices.currencies = map[string]string{}
	}
	f.prices.currencies[symbol] = currency
}

// a222Step 은 시세를 정하고 5 초 뒤 한 주기를 돌림.
func a222Step(f *a090Fixture, symbol string, price float64, currency string) engine.ExitCycle {
	f.t.Helper()
	a222Quote(f, symbol, price, currency)
	f.clk.Advance(5 * time.Second)
	return f.observe()
}

// a222Position 은 KR(005930) 또는 US(AAPL) 체결 매수 포지션을 만들고 exit 행을 주어진 진입가 · 손절 · 고점으로 엶.
func a222Position(f *a090Fixture, market, kind, entry, stop, highWater string) (journal.Position, string) {
	f.t.Helper()
	var p journal.Position
	symbol := "005930"
	if market == "us" {
		symbol = "AAPL"
		p = a219USEntry(f.exitHarness, symbol, "10", "100", "80", "100")
	} else {
		p = f.entry(symbol, "10", "70000", "68000", "70000")
	}
	a218Seed(f.t, f.exitHarness, p, kind, "", entry, stop, highWater)
	return p, symbol
}

// a222Warnings 는 a090 전용 로거에 남은 통화 꼬리표 경고 줄을 파싱해 돌려줌.
func a222Warnings(f *a090Fixture) []map[string]any {
	f.t.Helper()
	var out []map[string]any
	for _, raw := range strings.Split(strings.TrimSpace(f.logs.String()), "\n") {
		if raw == "" {
			continue
		}
		var line map[string]any
		if err := json.Unmarshal([]byte(raw), &line); err != nil {
			f.t.Fatalf("log line is not JSON: %q", raw)
		}
		if line["event"] == a222WarnEvent {
			out = append(out, line)
		}
	}
	return out
}

// a222AssertFiltered 는 그 주기에 포지션이 판정되지 않고 원인과 함께 미관측으로 기록됐는지 봄: 판정 0 · 발의 0 · exit 행 무변 ·
// 브로커 호출 1(spec 「브로커 호출을 더해서는 안 된다」, 시험 5c) · a090 시작 줄 원인 · 경고 0.
func a222AssertFiltered(t *testing.T, f *a090Fixture, p journal.Position, symbol string, price float64, tag string) {
	t.Helper()
	before, places, calls := f.state(p.ID), len(f.submit.places), f.prices.calls
	c := a222Step(f, symbol, price, tag)
	if c.Judged != 0 || c.Unobserved != 1 || c.Proposed != 0 || len(f.submit.places) != places {
		t.Fatalf("%v %q: cycle = %+v places %d→%d, want the quote unjudged and counted unobserved", price, tag, c, places, len(f.submit.places))
	}
	if after := f.state(p.ID); !reflect.DeepEqual(before, after) {
		t.Fatalf("%v %q: the exit state moved:\nbefore %+v\nafter  %+v", price, tag, before, after)
	}
	if f.prices.calls != calls+1 {
		t.Fatalf("%v %q: price reads %d→%d, want exactly one", price, tag, calls, f.prices.calls)
	}
	lines := f.lines()
	if len(lines) != 1 || lines[0]["position_id"] != redact.String(p.ID) || lines[0]["cause"] != a222Cause {
		t.Fatalf("%v %q: unobserved lines = %v, want one start line with cause %s", price, tag, lines, a222Cause)
	}
	if w := a222Warnings(f); len(w) != 0 {
		t.Fatalf("%v %q: a filtered quote warned: %v", price, tag, w)
	}
}

// 시험 1 — K1: KR 포지션에 USD 꼬리표 50.2 → 그 주기 판정 · 발의 · exit 행 변화 0, 원인 기록. 다음 KRW 정상 시세는 평소대로(보호선 아래면 손절).
func TestA222KRPositionDoesNotJudgeAUSDTaggedQuote(t *testing.T) {
	for _, kind := range []string{journal.ExitPolicyRatchet, journal.ExitPolicyLadder} {
		for _, next := range []struct {
			name  string
			price float64
			sells int
		}{{"then above the stop", 70400, 0}, {"then below the stop", 67000, 1}} {
			t.Run(kind+" "+next.name, func(t *testing.T) {
				f := a222Setup(t, false)
				p, symbol := a222Position(f, "kr", kind, "70000", "68000", "")
				if c := a222Step(f, symbol, 70500, "KRW"); c.Judged != 1 || c.Err != nil {
					t.Fatalf("first cycle = %+v", c)
				}
				a222AssertFiltered(t, f, p, symbol, 50.2, "USD")
				places := len(f.submit.places)
				if c := a222Step(f, symbol, next.price, "KRW"); c.Judged != 1 || c.Unobserved != 0 || len(f.submit.places)-places != next.sells {
					t.Fatalf("the next KRW cycle = %+v sells=%d, want judged with %d sell(s)", c, len(f.submit.places)-places, next.sells)
				}
			})
		}
	}
}

// 시험 2 · 3 · 5c — U1 · L4: US 포지션(LADDER · RATCHET, 토글 OFF · ON)에 KRW 꼬리표 140000 → 발의 · 고점 · 보호선 · 눌림 기록 변화 0.
// 그 뒤 정상 USD 시세의 결과가 엇갈린 시세 없는 대조군과 같음(거짓 매도 없음).
func TestA222USPositionDoesNotJudgeAKRWTaggedQuote(t *testing.T) {
	for _, on := range []bool{false, true} {
		for _, kind := range []string{journal.ExitPolicyRatchet, journal.ExitPolicyLadder} {
			name := kind + map[bool]string{false: " toggle off", true: " toggle on"}[on]
			t.Run(name, func(t *testing.T) {
				run := func(wrong bool) string {
					f := a222Setup(t, on)
					p, symbol := a222Position(f, "us", kind, "100", "80", "")
					if c := a222Step(f, symbol, 102, "USD"); c.Judged != 1 || c.Err != nil {
						t.Fatalf("first cycle = %+v", c)
					}
					marks := 0
					if on {
						marks = len(a218Marks(t, f.dbPath))
					}
					if wrong {
						a222AssertFiltered(t, f, p, symbol, 140000, "KRW")
						if on && len(a218Marks(t, f.dbPath)) != marks {
							t.Fatalf("a filtered quote wrote giveback marks")
						}
					} else if c := a222Step(f, symbol, 102, "USD"); c.Judged != 1 {
						t.Fatalf("control repeat cycle = %+v", c)
					}
					if c := a222Step(f, symbol, 103, "USD"); c.Judged != 1 || c.Err != nil {
						t.Fatalf("normal cycle after = %+v", c)
					}
					s := f.state(p.ID)
					if on {
						marks = len(a218Marks(t, f.dbPath))
					}
					return strings.Join([]string{s.HighWater, s.Baseline, string(s.RatchetLevel), s.TakenRatioTotal, s.PendingAction,
						strings.Repeat("|", s.ActiveRung+1), strings.Repeat("s", len(f.submit.places)), strings.Repeat("m", marks)}, " ")
				}
				if wrong, control := run(true), run(false); wrong != control {
					t.Fatalf("after the KRW-tagged quote the position differs from the control:\nwrong   %s\ncontrol %s", wrong, control)
				}
			})
		}
	}
}

// 시험 4 · 5f — 빈 꼬리표 · 모르는 꼬리표(EUR) · 대소문자 · 공백만 다른 맞는 꼬리표는 지금처럼 판정(보호선 아래면 같은 주기 손절), 경고 0.
// 모르는 꼬리표는 숫자 규모가 엇갈려도 거르지 않음(C2 · C3 는 범위 밖 — 손절을 끄지 않음).
func TestA222EmptyUnknownAndMatchingTagsAreJudgedAsBefore(t *testing.T) {
	for _, tc := range []struct {
		name, market, tag string
		price             float64
		sells             int // -1 = 묻지 않음
	}{
		{"KR empty", "kr", "", 67000, 1},
		{"KR EUR", "kr", "EUR", 67000, 1},
		{"KR spaced lowercase krw", "kr", " krw ", 67000, 1},
		{"KR empty mis-scaled", "kr", "", 50.2, 1},
		{"US empty", "us", "", 79, 1},
		{"US EUR", "us", "EUR", 79, 1},
		{"US lowercase usd", "us", "usd", 79, 1},
		{"US EUR mis-scaled", "us", "EUR", 140000, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := a222Setup(t, false)
			entry, stop := "70000", "68000"
			if tc.market == "us" {
				entry, stop = "100", "80"
			}
			p, symbol := a222Position(f, tc.market, journal.ExitPolicyRatchet, entry, stop, "")
			c := a222Step(f, symbol, tc.price, tc.tag)
			if c.Judged != 1 || c.Unobserved != 0 {
				t.Fatalf("cycle = %+v, want the quote judged", c)
			}
			if tc.sells >= 0 && len(f.submit.places) != tc.sells {
				t.Fatalf("sells = %d, want %d in the same cycle", len(f.submit.places), tc.sells)
			}
			if w := a222Warnings(f); len(w) != 0 {
				t.Fatalf("a quote whose tag does not contradict the market warned: %v", w)
			}
			_ = p
		})
	}
}

// 시험 5 — 엇갈림이 staleness 임계 이상 계속 → a090 critical 알림 1 · 진입 강화, 알림 payload 의 원인이 quote_currency_mismatch.
func TestA222PersistentMismatchRaisesTheUnobservedAlertWithItsCause(t *testing.T) {
	f := a222Setup(t, false)
	p, symbol := a222Position(f, "kr", journal.ExitPolicyRatchet, "70000", "68000", "")
	if c := a222Step(f, symbol, 70100, "KRW"); c.Judged != 1 {
		t.Fatalf("first cycle = %+v", c)
	}
	a222Quote(f, symbol, 50.2, "USD")
	f.cycles(11)
	if rows := f.outageRows(); len(rows) != 0 || f.mode() != journal.ModeNormal {
		t.Fatalf("at 55s: outage rows %d mode %s, want none and NORMAL", len(rows), f.mode())
	}
	c := f.cycles(1)
	rows := f.outageRows()
	if len(rows) != 1 {
		t.Fatalf("outage rows at 60s = %d, want 1", len(rows))
	}
	if fields := a090Payload(t, rows[0]); fields["position_id"] != p.ID || fields["cause"] != a222Cause {
		t.Fatalf("outage payload = %v, want position %s cause %s", fields, p.ID, a222Cause)
	}
	if !strings.Contains(rows[0].Body, a222Cause) {
		t.Fatalf("outage body does not name the cause: %q", rows[0].Body)
	}
	if f.mode() != journal.ModeEntryBlocked || !c.Escalated {
		t.Fatalf("mode = %s escalated=%v, want ENTRY_BLOCKED", f.mode(), c.Escalated)
	}
	if len(f.submit.places) != 0 {
		t.Fatalf("the mis-scaled quotes proposed %d sell(s)", len(f.submit.places))
	}
}

// 시험 5b · 5f — 꼬리표만 엇갈림(규모 맞음 · 경계 정확히 · 반대 방향 · 고점 기준)은 판정 계속(보호선 아래면 같은 주기 손절) · 경고 1.
// 경고 줄은 position_id(가림) · market · currency 만 — 가격 · 수량 없음.
func TestA222TagOnlyMismatchIsJudgedAndWarned(t *testing.T) {
	for _, tc := range []struct {
		name, market, entry, stop, high, tag string
		price                                float64
		sells                                int    // -1 = 묻지 않음
		rawMarket                            string // 비어 있지 않으면 저장된 positions.market 을 이 원문으로 바꿈
	}{
		{"US entry 100 KRW 90", "us", "100", "80", "", "KRW", 90, 0, ""},
		{"US entry 100 KRW 79 below the stop", "us", "100", "80", "", "KRW", 79, 1, ""},
		{"US exactly twenty times", "us", "100", "80", "", "KRW", 2000, -1, ""},
		{"US decimal exactly twenty times", "us", "0.0029", "0.002", "", "KRW", 0.0580, -1, ""},
		{"US gap down tagged KRW", "us", "10", "8", "", "KRW", 0.40, 1, ""},
		{"US within twenty times the high water", "us", "10", "8", "15", "KRW", 290, -1, ""},
		{"KR exactly one twentieth", "kr", "70000", "68000", "", "USD", 3500, 1, ""},
		{"KR decimal exactly one twentieth", "kr", "0.0015", "0.001", "", "USD", 0.000075, -1, ""},
		{"KR far above tagged USD", "kr", "1000", "900", "", "USD", 25000, -1, ""},
		// 꼬리표 · 시장 원문은 공백 · 대소문자가 섞여도 경고에는 정규형(KRW · us)으로 남음(구현 리뷰 P3-3).
		{"US raw tag and raw market", "us", "100", "80", "", " krw ", 90, 0, " US "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := a222Setup(t, false)
			p, symbol := a222Position(f, tc.market, journal.ExitPolicyRatchet, tc.entry, tc.stop, tc.high)
			if tc.rawMarket != "" {
				a090Exec(t, a090Raw(t, f.exitHarness), "UPDATE positions SET market = '"+tc.rawMarket+"' WHERE id = '"+p.ID+"'")
			}
			c := a222Step(f, symbol, tc.price, tc.tag)
			if c.Judged != 1 || c.Unobserved != 0 {
				t.Fatalf("cycle = %+v, want the tag-only mismatch judged", c)
			}
			if tc.sells >= 0 && len(f.submit.places) != tc.sells {
				t.Fatalf("sells = %d, want %d in the same cycle", len(f.submit.places), tc.sells)
			}
			w := a222Warnings(f)
			if len(w) != 1 {
				t.Fatalf("warnings = %v, want one", w)
			}
			wantTag := strings.ToUpper(strings.TrimSpace(tc.tag))
			if w[0]["position_id"] != redact.String(p.ID) || w[0]["market"] != tc.market || w[0]["currency"] != wantTag ||
				w[0]["severity"] != "normal" {
				t.Fatalf("warning = %v, want position %s market %s currency %s at normal grade", w[0], p.ID, tc.market, wantTag)
			}
			allowed := map[string]bool{"time": true, "level": true, "msg": true, "event": true, "subject": true, "severity": true,
				"position_id": true, "market": true, "currency": true}
			for key := range w[0] {
				if !allowed[key] {
					t.Fatalf("warning carries %q (%v); only the position, market and tag may be logged", key, w[0])
				}
			}
		})
	}
}

// 시험 5b(거름 쪽) · 5g — 경계를 막 넘은 오규모 방향은 거름. 고점 기준 위(고점 × 20 초과), 공백 · 소문자 꼬리표 정규화.
func TestA222JustPastTheBoundaryIsFiltered(t *testing.T) {
	for _, tc := range []struct {
		name, market, entry, stop, high, tag string
		price                                float64
	}{
		{"US just over twenty times", "us", "100", "80", "", "KRW", 2000.01},
		{"US just over twenty times the high water", "us", "10", "8", "15", "KRW", 300.01},
		{"US decimal just over twenty times", "us", "0.0029", "0.002", "", "KRW", 0.05800001},
		{"KR just under one twentieth", "kr", "70000", "68000", "", "USD", 3499.99},
		{"KR decimal just under one twentieth", "kr", "0.0015", "0.001", "", "USD", 0.00007499},
		{"KR spaced lowercase usd", "kr", "70000", "68000", "", " usd ", 50.2},
		{"US spaced lowercase krw", "us", "100", "80", "", " krw ", 140000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := a222Setup(t, false)
			p, symbol := a222Position(f, tc.market, journal.ExitPolicyRatchet, tc.entry, tc.stop, tc.high)
			a222AssertFiltered(t, f, p, symbol, tc.price, tc.tag)
		})
	}
}

// 시험 5d — 진입가를 판단할 수 없으면(유한 양수 평범한 십진이 아님) 꼬리표 · 규모가 엇갈려도 거르지 않음. 고점을 판단할 수 없으면 진입가만 기준.
func TestA222UndeterminableEntryIsNeverFiltered(t *testing.T) {
	for _, entry := range []string{"", "0", "-5", "abc", "Inf", "NaN", "0x10", "1e3"} {
		t.Run("entry "+entry, func(t *testing.T) {
			f := a222Setup(t, false)
			p, symbol := a222Position(f, "kr", journal.ExitPolicyRatchet, "70000", "68000", "")
			a090Exec(t, a090Raw(t, f.exitHarness), "UPDATE exit_states SET entry_price = '"+entry+"' WHERE position_id = '"+p.ID+"'")
			c := a222Step(f, symbol, 0.5, "USD")
			if c.Judged != 1 || c.Unobserved != 0 {
				t.Fatalf("cycle = %+v, want the quote to reach the judgement", c)
			}
			for _, line := range f.lines() {
				if line["cause"] == a222Cause {
					t.Fatalf("an undeterminable entry was filtered: %v", line)
				}
			}
		})
	}
}

func TestA222UndeterminableHighWaterFallsBackToTheEntry(t *testing.T) {
	f := a222Setup(t, false)
	p, symbol := a222Position(f, "us", journal.ExitPolicyRatchet, "10", "8", "")
	a090Exec(t, a090Raw(t, f.exitHarness), "UPDATE exit_states SET high_water = 'abc' WHERE position_id = '"+p.ID+"'")
	c := a222Step(f, symbol, 200.01, "KRW")
	if c.Judged != 0 || c.Unobserved != 1 {
		t.Fatalf("cycle = %+v, want the entry alone to filter 200.01 (> 10 × 20)", c)
	}
}

// 시험 5e — 경고는 판정할 때만: 꼬리표만 엇갈린 시세가 임대 만료로 거부되면 경고 0 · 원인 quote_expired.
func TestA222AnExpiredTagOnlyQuoteDoesNotWarn(t *testing.T) {
	var spy *a111SubmitSpy
	f := a090Setup(t, func(o *engine.ExitObserverOptions) {
		spy = &a111SubmitSpy{delegate: o.Submit}
		o.Submit = spy
	})
	f.entry("000001", "10", "70000", "68000", "70000")
	later := f.entry("005930", "10", "70000", "68000", "70000")
	a222Quote(f, "000001", 70100, "KRW")
	a222Quote(f, "005930", 70100, "KRW")
	f.observe()
	// 첫 포지션 제출이 16초 걸리면 뒤 포지션 시세의 사용 임대(15초)가 끝남.
	spy.beforePlace = func(execgw.PlaceRequest) { f.clk.Advance(16 * time.Second) }
	a222Quote(f, "000001", 67900, "KRW")
	a222Quote(f, "005930", 70100, "USD")
	f.clk.Advance(5 * time.Second)
	cycle := f.observe()
	if cycle.Judged != 1 || cycle.Unobserved != 1 {
		t.Fatalf("cycle = %+v, want the first judged and the later expired", cycle)
	}
	lines := f.lines()
	if len(lines) != 1 || lines[0]["position_id"] != redact.String(later.ID) || lines[0]["cause"] != "quote_expired" {
		t.Fatalf("lines = %v, want the later position expired", lines)
	}
	if w := a222Warnings(f); len(w) != 0 {
		t.Fatalf("a quote that was never judged warned: %v", w)
	}
}

// 시험 5e — 경고 래치: 같은 포지션의 연속 구간마다 한 번. 시장 통화 꼬리표 · 빈 꼬리표가 래치를 풀고, 모르는 꼬리표(EUR)는 풀지 않음.
func TestA222TagOnlyWarningIsLatchedPerRun(t *testing.T) {
	f := a222Setup(t, false)
	_, symbol := a222Position(f, "kr", journal.ExitPolicyRatchet, "70000", "68000", "")
	for i, step := range []struct {
		tag  string
		want int
	}{
		{"USD", 1}, {"USD", 1}, {"USD", 1},
		{"KRW", 1}, {"USD", 2}, {"USD", 2},
		{"", 2}, {"USD", 3},
		{"EUR", 3}, {"USD", 3},
	} {
		if c := a222Step(f, symbol, 70100, step.tag); c.Judged != 1 {
			t.Fatalf("step %d (%q): cycle = %+v, want judged", i, step.tag, c)
		}
		if got := len(a222Warnings(f)); got != step.want {
			t.Fatalf("step %d (%q): warnings = %d, want %d", i, step.tag, got, step.want)
		}
	}
}

// 시험 6 — 시장을 모르는 포지션은 거르지 않음(모르는 시장을 KRW 로 접는 currencyFor 를 쓰면 USD 꼬리표 시세를 거름).
func TestA222UnknownMarketIsNeverFiltered(t *testing.T) {
	f := a222Setup(t, false)
	p, symbol := a222Position(f, "kr", journal.ExitPolicyRatchet, "70000", "68000", "")
	a090Exec(t, a090Raw(t, f.exitHarness), "UPDATE positions SET market = 'jp' WHERE id = '"+p.ID+"'")
	c := a222Step(f, symbol, 0.5, "USD")
	if c.Unobserved != 0 && len(f.lines()) == 1 && f.lines()[0]["cause"] == a222Cause {
		t.Fatalf("a position whose market is unknown was filtered: %+v", c)
	}
	if c.Judged != 1 {
		t.Fatalf("cycle = %+v, want the unknown-market position judged as before", c)
	}
}

// D4 — 시험 가짜 시세의 기본 꼬리표 규칙 고정: 명시 맵이 이기고, 맵에 없으면 숫자로만 된 기호 → KRW, 그 밖 → USD.
func TestA222FakePricesTagsBySymbolShape(t *testing.T) {
	f := &fakePrices{
		last:       map[string]float64{"005930": 1, "000001": 1, "AAPL": 1, "A1": 1, "TSLA": 1, "1A": 1},
		currencies: map[string]string{"TSLA": "EUR", "000001": "USD"},
	}
	quotes, err := f.Prices(context.Background(), []string{"005930", "000001", "AAPL", "A1", "TSLA", "1A"})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, q := range quotes {
		got[q.Symbol] = q.Currency
	}
	want := map[string]string{"005930": "KRW", "000001": "USD", "AAPL": "USD", "A1": "USD", "TSLA": "EUR", "1A": "USD"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("tags = %v, want %v", got, want)
	}
}

// 거른 포지션은 같은 주기 다른 포지션의 손절을 막지 않음(구현 리뷰 P2-1) — 거름 갈래가 순회를 끊으면(break) 뒤 포지션의 판정 ·
// 제출이 사라짐. 진입 순서는 고정하고 거르는 쪽을 바꿔, id 순이든 기호 순이든 거른 포지션이 한 번은 앞 · 한 번은 뒤에 섬.
func TestA222FilteredPositionDoesNotBlockAnotherStop(t *testing.T) {
	for _, tc := range []struct{ filtered, stopped string }{{"000001", "005930"}, {"005930", "000001"}} {
		t.Run(tc.filtered+" filtered", func(t *testing.T) {
			f := a222Setup(t, false)
			first := f.entry("000001", "10", "70000", "68000", "70000")
			second := f.entry("005930", "10", "70000", "68000", "70000")
			filteredID := first.ID
			if tc.filtered == "005930" {
				filteredID = second.ID
			}
			a222Quote(f, "000001", 70100, "KRW")
			a222Quote(f, "005930", 70100, "KRW")
			if c := f.observe(); c.Judged != 2 {
				t.Fatalf("first cycle = %+v, want both judged", c)
			}
			places := len(f.submit.places)
			a222Quote(f, tc.filtered, 50.2, "USD")     // KR · USD 꼬리표 · 진입가 1/20 미만 → 거름
			c := a222Step(f, tc.stopped, 67000, "KRW") // 보호선(68000) 아래 → 같은 주기 매도
			if c.Judged != 1 || c.Unobserved != 1 {
				t.Fatalf("cycle = %+v, want one judged and one unobserved", c)
			}
			sells := f.submit.places[places:]
			if len(sells) != 1 || sells[0].Intent.Symbol != tc.stopped {
				t.Fatalf("sells = %d, want one for %s in the same cycle", len(sells), tc.stopped)
			}
			lines := f.lines()
			if len(lines) != 1 || lines[0]["position_id"] != redact.String(filteredID) || lines[0]["cause"] != a222Cause {
				t.Fatalf("unobserved lines = %v, want the filtered position with cause %s", lines, a222Cause)
			}
		})
	}
}

// 만료된 오규모 시세의 원인은 통화 불일치임(구현 리뷰 P3-3/N4) — 거름 자리는 B6 뒤 · 임대 검사(quoteUsable) 앞이라, 앞 포지션
// 처리 중 임대가 끝난 시세라도 꼬리표 · 숫자가 오규모면 quote_currency_mismatch 로 적힘.
func TestA222AnExpiredMisScaledQuoteIsCausedByTheCurrency(t *testing.T) {
	var spy *a111SubmitSpy
	f := a090Setup(t, func(o *engine.ExitObserverOptions) {
		spy = &a111SubmitSpy{delegate: o.Submit}
		o.Submit = spy
	})
	f.entry("000001", "10", "70000", "68000", "70000")
	later := f.entry("005930", "10", "70000", "68000", "70000")
	a222Quote(f, "000001", 70100, "KRW")
	a222Quote(f, "005930", 70100, "KRW")
	f.observe()
	// 첫 포지션 제출이 16초 걸리면 뒤 포지션 시세의 사용 임대(15초)가 끝남.
	spy.beforePlace = func(execgw.PlaceRequest) { f.clk.Advance(16 * time.Second) }
	a222Quote(f, "000001", 67900, "KRW")
	a222Quote(f, "005930", 50.2, "USD")
	f.clk.Advance(5 * time.Second)
	cycle := f.observe()
	if cycle.Judged != 1 || cycle.Unobserved != 1 {
		t.Fatalf("cycle = %+v, want the first judged and the later unobserved", cycle)
	}
	lines := f.lines()
	if len(lines) != 1 || lines[0]["position_id"] != redact.String(later.ID) || lines[0]["cause"] != a222Cause {
		t.Fatalf("lines = %v, want the later position with cause %s (the currency check runs before the lease)", lines, a222Cause)
	}
}

// 경고 래치는 이번 주기 held 집합으로 정리됨(구현 리뷰 P3-4) — 청산된 포지션 id 는 지워지고, held 안이지만 판정 못 한 포지션은 남음.
func TestA222ClosedPositionLeavesTheQuoteCurrencyLatch(t *testing.T) {
	f := a222Setup(t, false)
	var lastOrder string
	record := f.submit.record
	f.submit.record = func(req execgw.PlaceRequest) string {
		lastOrder = record(req)
		return lastOrder
	}
	a := f.entry("005930", "10", "70000", "68000", "70000")
	c := f.entry("000660", "4", "120000", "118000", "120000")
	f.entry("035420", "5", "200000", "190000", "200000") // 읽기 전체가 실패하지 않게 매 주기 답하는 세 번째 포지션(경고 없음)
	a222Quote(f, "005930", 67000, "USD")                 // 꼬리표만 엇갈림(67000×20 ≥ 70000) · 보호선 아래 → 판정 · 매도 · 경고
	a222Quote(f, "000660", 120100, "USD")
	a222Quote(f, "035420", 200100, "KRW")
	if cycle := f.observe(); cycle.Judged != 3 || cycle.Proposed != 1 {
		t.Fatalf("cycle = %+v, want all three judged and a's liquidation", cycle)
	}
	if latch := f.observer.QuoteCurrencyLatchForTest(); len(latch) != 2 || !latch[a.ID] || !latch[c.ID] {
		t.Fatalf("latch = %v, want both warned positions", latch)
	}
	if lastOrder == "" {
		t.Fatal("no exit order was submitted to fill")
	}
	if _, err := f.journal.RecordFill(context.Background(), journal.FillObservation{
		OrderID: lastOrder, Symbol: "005930", Market: "kr", State: "CLOSED_FILLED", Terminal: true,
		Quantity: "10", FilledQuantity: "10", AveragePrice: "67000",
		AccountRef: exitAccount, TradingDay: "2026-03-30", Side: "SELL",
		ObservedAt: f.clk.Now().Format(time.RFC3339),
	}); err != nil {
		t.Fatalf("RecordFill: %v", err)
	}
	a222Quote(f, "000660", 0, "USD") // c 는 보유 · 대상이지만 이번 주기 판정되지 않음(쓸 수 없는 0 시세 → no_quote)
	f.clk.Advance(5 * time.Second)
	if cycle := f.observe(); cycle.Err != nil || cycle.Judged != 1 || cycle.Unobserved != 1 {
		t.Fatalf("cycle = %+v, want a gone, c unobserved and the third judged", cycle)
	}
	latch := f.observer.QuoteCurrencyLatchForTest()
	if _, kept := latch[a.ID]; kept || len(latch) != 1 || !latch[c.ID] {
		t.Fatalf("latch after a closed = %v, want only c — an id outside this cycle's held set is removed", latch)
	}
	// 남은 래치는 그대로 셈 — c 가 다시 같은 꼬리표로 판정돼도 경고는 늘지 않음.
	before := len(a222Warnings(f))
	a222Step(f, "000660", 120100, "USD")
	if got := len(a222Warnings(f)); got != before {
		t.Fatalf("warnings %d→%d, want the kept latch to hold", before, got)
	}
}
