package main

// window_check.go 는 첫 실행 창 확인임(r1j — design D10 135 ~ 137, 사람 회신 2026-12-17 12:55 · 14:52 · 16:05):
// 지수 봉 200개 창 안쪽을 공식 달력의 직전 영업일 사슬로 끝까지(창의 가장 오래된 봉 날짜 W0) 거꾸로 걸어, 영업일인데 지수 봉이 없는 날(구멍)을 찾음.
// 평소 사슬(chainDays)은 D 에서 마지막으로 쓴 날 L(상태가 없으면 직전 영업일 P1)까지만 걸으므로, 그보다 앞선 창 안쪽의 옛 구멍은 이 걷기만 찾음.
//   - X(DayInput.CalendarCheckedFrom) = 끊김 없이 확인한 가장 이른 날. 완료 = X ≤ W0(windowUnverified 한 곳). 미완료인 단계의 국면은 index_window_unverified.
//   - 실행마다 한 번(그 실행의 마지막 D 단계에서 — KR 은 그 회차 단계, US 는 신호 단계), 본 호출 뒤에 걸음. 완료 뒤에는 호출 0(창은 앞으로만 움직임).
//   - 걷기 전에 창 끝(W0) 달력을 한 번 물음: 답함 → 걸음 / 답하지 않음 → 그 실행은 걷지 않음(리포트 첫 줄) / 묻지 못함(일시 실패 · 상한) → 걷지 않음(진행 줄만).
//   - 멈춤(실행 오류 아님 — 단계는 쓰임, 다음 실행이 X 에서 이어 걸음): 시간 상한(60초, 주입 시계) · 호출 상한(부르기 전 확인) · 일시 실패 · 달력 비정상.
//     이 구간의 호출은 일시 실패 걸쇠를 남기지 않음(calendarUnlatched). 인증 실패만 실행 정지.
//   - 걸은 날은 거래일 목록에 넣지 않음(목록을 읽는 다른 판정에 닿지 않게) — 찾은 구멍만 CalendarWindowGaps 에 적음.
//   - 저장된 구멍은 단계마다 이번에 받은 지수 봉과 대조해 봉이 생긴 날 · 창 밖(W0 미만)으로 나간 날을 뺌(달력 추가 호출 0 — 저절로 닫힘).

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"time"
)

// windowTimeLimit 은 시장마다 한 run 명령에서 창 확인(창 끝 물음 + 걷기)에 쓰는 시간 상한임(사람 회신 2026-12-17 14:52 조건 4 「예: 60초」 — 그 값 그대로).
const windowTimeLimit = 60 * time.Second

// 창 끝 물음의 결과(DayInput.CalendarWindowEnd 글자 — 리포트가 읽음).
const (
	windowEndAnswered = "answered"
	windowEndNoAnswer = "no_answer"
	windowEndUnasked  = "unasked"
)

// 멈춘 이유(run 진행 줄 글자 그대로 — design D10 136 (사) · 137 (아)).
const (
	windowStopDone      = "완료"
	windowStopTime      = "시간 상한"
	windowStopCap       = "호출 상한"
	windowStopTransient = "일시 실패"
	windowStopCalendar  = "달력 비정상"
	windowStopNoAnswer  = "창 끝 답 없음"
)

// windowCheck 는 run 한 번(시장 하나)의 창 확인 상태임.
type windowCheck struct {
	x      string    // 끊김 없이 확인한 가장 이른 날
	gaps   []string  // 창 확인이 찾은 구멍(마지막 단계에서 읽어 이어 감)
	walked bool      // 이 실행에서 걷기 자리를 지났는지(실행마다 한 번)
	w0     string    // 걸은 D 단계 창의 가장 오래된 봉 날짜
	win    []string  // 그 창의 봉 날짜(오름차순)
	end    string    // 창 끝 물음 결과(windowEnd*, 묻지 않았으면 "")
	stop   string    // 멈춘 이유(windowStop*)
	steps  int       // 이번 실행에 X 를 옮긴 걸음 수
	start  time.Time // 첫 창 확인 호출 직전 시각(주입 시계)
}

// startWindowCheck 는 검증한 마지막 단계의 X · 구멍에서 시작함. 상태가 없으면 X = D 의 직전 영업일 P1(newOfficialSupplier 가 chainDays 로 이미 검사함),
// 마지막 단계의 X 가 빈 값이면(이 칸 전 상태) 마지막으로 쓴 날 L — 평소 사슬이 D ~ L 을 확인하므로 L 에서 이어 걸음.
func startWindowCheck(prev verifiedMarket, p1 string) windowCheck {
	w := windowCheck{x: prev.x, gaps: slices.Clone(prev.gaps)}
	switch n := len(prev.refs); {
	case n == 0:
		w.x = p1
	case w.x == "":
		w.x = prev.refs[n-1].day
	}
	return w
}

// windowOldest 는 지수 일봉(그 단계 날짜 이하)의 날짜(오름차순)와 국면이 읽는 마지막 200봉 창의 가장 오래된 봉 날짜 W0 임(200 미만이면 가진 봉의 첫 봉, 0 이면 "").
func windowOldest(m Market, bars []DailyBar) ([]string, string, error) {
	dates := make([]string, 0, len(bars))
	for _, b := range bars {
		d, err := dailyDate(markets[m], b.Timestamp)
		if err != nil {
			return nil, "", fmt.Errorf("a233: %s index daily: %w", m, err)
		}
		dates = append(dates, d)
	}
	sort.Strings(dates)
	if len(dates) == 0 {
		return nil, "", nil
	}
	return dates, dates[max(0, len(dates)-ma200Days)], nil
}

// walksHere 는 이 단계가 그 실행의 걷기 자리인지임 — 실행 날짜 D 의 마지막 단계(KR 은 회차마다 단계 하나, US 는 체결 → 신호라 신호 단계).
// US 체결 단계에서 걸으면 창 확인이 호출 상한을 써서 같은 실행의 신호 단계가 「호출 상한 — 단계 미기록」 이 되므로 마지막 단계에서 걸음.
func (s *officialSupplier) walksHere(day, stage string) bool {
	return day == s.day && (s.m == MarketKR || stage == stageSignals)
}

// windowStage 는 단계 입력에 창 확인 칸을 채움: 저장된 구멍 다시 대조(모든 단계) → 걷기 자리면 한 번 걸음 → X · 구멍(· 창 끝 물음 결과) 적음.
func (s *officialSupplier) windowStage(in *StageInput, day, stage string, idx []DailyBar) error {
	dates, w0, err := windowOldest(s.m, idx)
	if err != nil {
		return err
	}
	have := map[string]bool{}
	for _, d := range dates {
		have[d] = true
	}
	// 저절로 닫힘: 봉이 생긴 날 · 창 밖(W0 미만)으로 나간 날은 뺌(달력 다시 부르지 않음 — 그 날이 영업일이라는 답은 이미 받음).
	s.win.gaps = slices.DeleteFunc(s.win.gaps, func(g string) bool { return have[g] || g < w0 })
	if s.walksHere(day, stage) && !s.win.walked {
		if err := s.walkWindow(dates, w0, have); err != nil {
			return err
		}
		in.Day.CalendarWindowEnd = s.win.end
	}
	slices.Sort(s.win.gaps)
	s.win.gaps = slices.Compact(s.win.gaps)
	in.Day.CalendarCheckedFrom, in.Day.CalendarWindowGaps = s.win.x, slices.Clone(s.win.gaps)
	return nil
}

// walkWindow 는 창 확인 걷기임(실행마다 한 번). 실행 오류는 인증 실패 · ctx 취소뿐 — 그 밖의 멈춤은 stop 에 남기고 단계를 씀.
func (s *officialSupplier) walkWindow(dates []string, w0 string, have map[string]bool) error {
	w := &s.win
	w.walked, w.w0, w.win = true, w0, dates[max(0, len(dates)-ma200Days):]
	if w0 == "" || !windowUnverified(w.x, w0) { // 봉 0 = 창 없음(확인할 것 없음)
		w.stop = windowStopDone
		return nil
	}
	w.start = s.rec.now()
	// 창 끝 물음(사람 조건 3) — 걷기 전에 W0 달력을 한 번. 답하지 않으면 이 실행은 걷지 않음(추가 호출 0).
	res, why, err := s.windowCall(w0)
	switch {
	case err != nil:
		return err
	case why != "":
		w.end, w.stop = windowEndUnasked, why
		return nil
	case res.Status != officialStatusOK:
		w.end, w.stop = windowEndNoAnswer, windowStopNoAnswer
		return nil
	}
	w.end = windowEndAnswered
	// 걷기: X 의 달력에서 직전 영업일 p 를 받아 X 를 p 로 내림. p 가 W0 이하면 완료(W0 이하인 날의 달력은 부르지 않음 — W0 은 위 물음 한 번뿐).
	for windowUnverified(w.x, w0) {
		res, why, err := s.windowCall(w.x)
		if err != nil {
			return err
		}
		if why != "" {
			w.stop = why
			return nil
		}
		p := res.Day.PreviousBusinessDay
		if res.Status != officialStatusOK || officialToSession(s.m, res.Day) == nil || !officialValidDate(p) || p >= w.x {
			w.stop = windowStopCalendar
			return nil
		}
		// 구멍에서 멈추지 않음 — 사슬은 달력만 따라가므로 봉이 없는 날에서도 끊기지 않음.
		if p > w0 && !have[p] {
			w.gaps = append(w.gaps, p)
		}
		w.x = p
		w.steps++
	}
	w.stop = windowStopDone
	return nil
}

// windowCall 은 창 확인 호출 하나임: 부르기 전에 시간 상한 · 호출 상한을 보고 넘었으면 부르지 않음(멈춘 이유를 돌려줌).
// 걸쇠를 남기지 않는 달력 호출(calendarUnlatched) — 일시 실패는 멈춘 이유로만. 인증 실패는 오류(실행 정지 · 단계 미기록).
func (s *officialSupplier) windowCall(date string) (officialCalendarResult, string, error) {
	switch {
	case s.rec.now().Sub(s.win.start) > windowTimeLimit:
		return officialCalendarResult{}, windowStopTime, nil
	case s.a.capped():
		return officialCalendarResult{}, windowStopCap, nil
	}
	res, err := s.a.calendarUnlatched(s.ctx, string(s.m), date)
	if err != nil {
		return res, "", err
	}
	if s.a.AuthStopped() {
		return res, "", errors.New("a233: official API auth failed — stage not written")
	}
	if officialTransientReasons[res.Reason] || res.Reason == officialReasonCallCap {
		return res, windowStopTransient, nil
	}
	return res, "", nil
}

// windowEndPhrase 는 창 끝 물음 결과의 진행 줄 글자임.
var windowEndPhrase = map[string]string{windowEndAnswered: "답함", windowEndNoAnswer: "답하지 않음", windowEndUnasked: "묻지 못함", "": "묻지 않음(완료)"}

// windowLine 은 run 진행 줄 하나임(시장 · 이번 실행 걸음 수 · 확인한 가장 이른 날 · 창의 가장 오래된 봉 · 창 200봉 가운데 몇 번째 봉까지 · 구멍 수 · 창 끝 물음 · 멈춘 이유).
// 걷기 자리를 지나지 않은 실행(쓴 단계가 없는 실행)에는 ""(run 은 쓴 실행 뒤에만 부름).
func (s *officialSupplier) windowLine() string {
	w := s.win
	if !w.walked {
		return ""
	}
	reached := 0 // 창의 마지막 봉부터 세어 X 이상인 봉 수 — X ≤ W0 이면 창 전체
	for _, d := range w.win {
		if d >= w.x {
			reached++
		}
	}
	return fmt.Sprintf("run: 창 확인 %s — 걸음 %d · 확인한 가장 이른 날 %s · 창의 가장 오래된 봉 %s · 창 %d봉 가운데 %d번째 봉까지 · 구멍 %d · 창 끝 물음 %s · 멈춘 이유 %s",
		s.m, w.steps, w.x, w.w0, len(w.win), reached, len(w.gaps), windowEndPhrase[w.end], w.stop)
}
