package main

// r1d4_survivor_test.go 는 Manager 독립 변이(r1d2_mgr_mutation, a21bcdb9e 에서 잼)에서 살아남은 넷(P1 · P2 · Q8 · Q15)을 시험으로 닫음
// (사람 회신 2026-12-15 「r1e 검증」 3 · 5번 — 생존은 시험 전용 커밋으로). 생산 코드는 바꾸지 않음 — 각 갈래의 현재 동작을 직접 단언함.
// P1 · P2 · Q8 의 뼈대는 analysis/measurements/r1d2-draft-guard-test.go.txt 초안이고, 변이를 걸어 죽는지로 확인한 뒤 넣음. 입력은 전부 지어낸 값, 실호출 0.

import (
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

// TestR1d4OpenRecordedRefusesUnusableBase 는 openRecordedOfficial 이 기준 주소에서 허용 주소를 못 뽑으면 클라이언트를 돌려주지 않고 거절함을 고정함.
//
//	P1(빈 호스트 검사 삭제): 「http:///api」 처럼 scheme 은 맞고 호스트가 빈 주소가 통과하면 여기서 죽음.
//	P2(scheme 검사 삭제): 「ftp://…」 처럼 호스트는 있고 scheme 이 http(s) 아닌 주소가 통과하면 여기서 죽음.
//
// 거절이면 반환 클라이언트 nil · 기록 전송의 허용 주소(origin) nil · base 전송 요청 0건(기록 전송에 닿지 않음) · 거절 문구에 주소 없음.
// 양성 대조: http · https 기준 주소는 둘 다 열림(거절이 모든 입력을 막는 것이 아님을 보임 — 검사를 통째로 거절로 바꾸는 변이를 가름).
func TestR1d4OpenRecordedRefusesUnusableBase(t *testing.T) {
	for _, base := range []string{
		"",                      // 빈 값 — 호스트 · scheme 둘 다 없음
		"127.0.0.1:18080",       // 해석 실패(첫 경로 조각에 콜론)
		"http:///api",           // P1 — scheme 은 맞고 호스트 없음
		"https:///api",          // P1 — https 쪽도 같음
		"ftp://127.0.0.1:18080", // P2 — 호스트는 있고 scheme 이 http(s) 아님
		"ws://127.0.0.1:18080",  // P2 — 다른 scheme 하나 더(ftp 만 거르는 특수 처리를 가름)
		"file:///tmp/x",         // scheme · 호스트 둘 다 틀림
	} {
		cnt := &r1d2Count{}
		rec := &sourceRecorder{now: time.Now}
		c, err := openRecordedOfficial(r1d2Config(t, true), rec, cnt, official.WithBaseURL(base))
		if err == nil || c != nil {
			t.Errorf("base %q: client %v err %v, want refused", base, c, err)
			continue
		}
		if !strings.Contains(err.Error(), "공식 API 기준 주소를 해석하지 못해 거부") {
			t.Errorf("base %q: err %v, want the base refusal", base, err)
		}
		if base != "" && strings.Contains(err.Error(), base) || strings.Contains(err.Error(), "127.0.0.1") {
			t.Errorf("base %q: refusal %q carries the address", base, err)
		}
		if rec.origin != nil || cnt.n != 0 {
			t.Errorf("base %q: origin %v · base calls %d, want nil · 0", base, rec.origin, cnt.n)
		}
	}
	// 양성 대조 — http · https 둘 다 열리고 허용 주소가 그 기준 주소로 박힘. 여는 동안 요청은 0건(열기는 전송을 안 부름).
	for _, base := range []string{"http://127.0.0.1:18080", "https://127.0.0.1:18443"} {
		cnt := &r1d2Count{}
		rec := &sourceRecorder{now: time.Now}
		c, err := openRecordedOfficial(r1d2Config(t, true), rec, cnt, official.WithBaseURL(base))
		if err != nil || c == nil || rec.origin == nil {
			t.Errorf("usable base %q refused: client %v err %v origin %v", base, c, err, rec.origin)
			continue
		}
		if got := rec.origin.Scheme + "://" + rec.origin.Host; got != base {
			t.Errorf("usable base %q: origin %q, want the base itself", base, got)
		}
		if cnt.n != 0 {
			t.Errorf("usable base %q: %d base calls while opening, want 0", base, cnt.n)
		}
	}
	// 자격 디렉터리가 비면 officialOpen 오류 그대로 — 기준 주소 검사까지 안 감(거절 문구가 기준 주소 쪽이면 순서가 바뀐 것).
	rec := &sourceRecorder{now: time.Now}
	if c, err := openRecordedOfficial(t.TempDir(), rec, &r1d2Count{}, official.WithBaseURL("http://127.0.0.1:18080")); err == nil || c != nil || rec.origin != nil {
		t.Errorf("empty config dir: client %v err %v origin %v, want the open error", c, err, rec.origin)
	} else if strings.Contains(err.Error(), "기준 주소") {
		t.Errorf("empty config dir: err %v came from the base check, want officialOpen's", err)
	}
}

// TestR1d4MinuteInvalidDroppedParse 는 리포트가 minute_invalid detail 을 읽는 규칙을 고정함: 첫 낱말 「dropped=N」 의 N 이 양의 정수일 때만 셈,
// 그 밖(빈 값 · 다른 낱말 · 숫자 아님 · 0 · 음수)은 0 으로 삼키지 않고 「셈 불가」(ok false)로 감.
// Q8(n > 0 → n >= 0): dropped=0 이 「결함 0건을 읽음」 으로 바뀌면 그 줄에서 죽음 — 0 은 셈 불가이지 결함 0건이 아님(fillDay 는 결함이 있을 때만 씀).
func TestR1d4MinuteInvalidDroppedParse(t *testing.T) {
	for _, cs := range []struct {
		in string
		n  int
		ok bool
	}{
		{"dropped=3 first=09:05", 3, true},
		{"dropped=1", 1, true},
		{"dropped=0 first=09:05", 0, false}, // Q8 — 0 은 셈 불가
		{"dropped=0", 0, false},
		{"dropped=-2 first=09:05", 0, false}, // 음수
		{"dropped=x first=09:05", 0, false},  // 숫자 아님
		{"dropped= first=09:05", 0, false},   // 빈 숫자
		{"first=09:05 dropped=3", 0, false},  // 첫 낱말이 아님
		{"", 0, false},
		{"garbled", 0, false},
	} {
		n, ok := minuteInvalidDropped(cs.in)
		if ok != cs.ok || ok && n != cs.n {
			t.Errorf("minuteInvalidDropped(%q) = %d %v, want %d %v", cs.in, n, ok, cs.n, cs.ok)
		}
	}
}

// TestR1d4ZeroVolumeInvertedBarIsDefect 는 「거래량 0 이어도 고가 < 저가 봉은 값 결함」 을 직접 단언함(Q15 — 뒤집힌 봉 검사를 거래량 > 0 일 때만 하면
// 이 시험이 이름으로 잡음). regular 결과: bad != nil · traded false · 네 가격 nil. 체결 단계: 그날 그 종목 minute_invalid 정확히 1건(dropped=1),
// 리포트가 그 detail 을 정확히 1 로 셈. 짝 장면: 거래량 0 · 고가 = 저가(정상 빈 봉)는 결함 아님 — 같은 판에서 minute_invalid 0.
// 체결가 · 사유 표시는 묻지 않음(현재 동작인 「결함으로 셈」 만 못 박음).
func TestR1d4ZeroVolumeInvertedBarIsDefect(t *testing.T) {
	day := "2026-12-04"
	for _, c := range []struct {
		name   string
		bar    Bar
		defect bool
	}{
		{"zero-volume inverted bar", Bar{Open: "1000", High: "990", Low: "1010", Close: "1000", Volume: "0"}, true},
		{"zero-volume flat bar", Bar{Open: "1000", High: "1000", Low: "1000", Close: "1000", Volume: "0"}, false},
	} {
		bars := dayBars(t, MarketKR, day, []string{"09:01"}, "1000", "100", map[string]Bar{"09:01": c.bar})
		_, rb, err := regular(StandardSession(MarketKR, day), bars)
		if err != nil || len(rb) != 1 {
			t.Fatalf("%s: regular = %+v · %v", c.name, rb, err)
		}
		mb := rb[0]
		if (mb.bad != nil) != c.defect {
			t.Errorf("%s: bad = %v, want defect %v", c.name, mb.bad, c.defect)
		}
		if mb.traded {
			t.Errorf("%s: traded = true, want false (volume 0)", c.name)
		}
		for i, v := range []*big.Rat{mb.open, mb.high, mb.low, mb.close} {
			if (v == nil) != c.defect {
				t.Errorf("%s: price %d = %v, want nil only for a defect", c.name, i, v)
			}
		}
		b := newFillBench(t)
		b.stock("S", "1000", "1000", map[string]Bar{"10:00": c.bar})
		b.l.Accounts[1].Positions = []Position{bPosition("S", "100", "1000.0000")}
		_, log := b.run()
		e := eventsOf([]DayLog{log}, EventMinuteInvalid)
		if !c.defect {
			if len(e) != 0 {
				t.Errorf("%s: minute_invalid %+v, want none", c.name, e)
			}
			continue
		}
		if len(e) != 1 || e[0].Account != AccountB || e[0].Symbol != "S" || e[0].Detail != "dropped=1 first=10:00" {
			t.Errorf("%s: minute_invalid %+v, want exactly one for B's S dropped=1 first=10:00", c.name, e)
			continue
		}
		if n, ok := minuteInvalidDropped(e[0].Detail); !ok || n != 1 {
			t.Errorf("%s: report reads %q as %d %v, want exactly 1", c.name, e[0].Detail, n, ok)
		}
	}
}
