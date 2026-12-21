package main

// run_pace.go 는 run 의 공식 API 호출 간격임(design D10 155).
// 왜: US 첫 실호출 1단계(2026-12-21)가 여섯째 요청에서 429 로 멈춤 — run 에 간격이 없어 초당 1회 묶음의 요청 둘이 1초 안에 나감(D10 154).
// 어디서: 기록 전송(sourceRecorder.RoundTrip)이 허용 목록 GET 을 보내기 직전에 wait, 응답 직후에 note 를 부름. 실제 실행의 기본 open 만 붙임(run_cmd.go) —
// 받기 도구는 자기 문(backtest_fetch_gate.go)이 간격을 두므로 붙이지 않음.
// 규칙(받기 문과 같은 뜻): 끝점마다 직전 요청이 끝난 시각 + 간격까지 미룸. 간격 = 한도 헤더가 읽히면 2초 ÷ 그 끝점에서 본 가장 작은 Limit(실측 한도의 절반 속도),
// 못 읽으면 1초, 오다 말다 하면 둘 중 긴 쪽. remaining 0 응답 뒤에는 reset 초 동안 어느 끝점도 보내지 않음(끝점 이름이 달라도 한도 묶음이 같을 수 있음).
// 판정 입력이 아님: 보내는 시각만 바꿈. 간격 줄은 stdout · 실패 문구에만 실림(숫자와 끝점 이름만).
// 한계: 기다림은 요청 하나의 시간 상한(officialHTTPTimeout) 안에서 셈 — reset 이 그보다 길면 그 요청은 전송 오류가 되고 그 단계는 쓰지 않음(다시 실행).

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"
)

// runPaceUnknown 은 한도를 모를 때의 간격임(받기 문의 「초당 1회로 시작」 과 같은 값).
const runPaceUnknown = time.Second

// paceEnd 는 끝점 하나의 간격 상태와 간격 줄에 싣는 수임.
type paceEnd struct {
	lastAt   time.Time     // 가장 최근 요청이 끝난 시각
	minLimit int           // 이 끝점에서 본 가장 작은 X-RateLimit-Limit(0 = 아직 못 읽음)
	unknown  bool          // 한도 헤더가 안 읽힌 응답이 한 번이라도 있었음(그 실행 끝까지)
	sent     int           // 서버로 보낸 요청 수(전송 오류 포함)
	limited  int           // 그중 429 응답 수
	waited   time.Duration // 이 끝점의 요청을 보내려고 쉰 시간 합
}

// interval 은 이 끝점의 요청 사이 간격임.
func (e *paceEnd) interval() time.Duration {
	if e.minLimit == 0 {
		return runPaceUnknown
	}
	d := 2 * time.Second / time.Duration(e.minLimit)
	if e.unknown {
		d = max(d, runPaceUnknown) // 헤더가 오다 말다 하면 느린 쪽
	}
	return d
}

// runPacer 는 run 의 간격기임. 도구는 단일 고루틴이라 잠금 없음. nil 이면 아무것도 하지 않음(간격기를 안 붙인 기록 전송).
type runPacer struct {
	now   func() time.Time
	sleep func(context.Context, time.Duration) error
	ends  map[string]*paceEnd
	hold  time.Time // 이 시각 전에는 어느 끝점도 보내지 않음(remaining 0 응답의 reset)
}

// newRunPacer 는 실제 쉼(paceSleep)을 쓰는 간격기를 만듦. now 는 기록 전송과 같은 시계.
func newRunPacer(now func() time.Time) *runPacer {
	return &runPacer{now: now, sleep: paceSleep, ends: map[string]*paceEnd{}}
}

// paceSleep 은 d 만큼 쉼. 요청이 취소되거나 시간 상한에 닿으면 바로 그 오류로 돌아옴.
func paceSleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// end 는 끝점 name 의 상태를 돌려줌(없으면 만듦).
func (p *runPacer) end(name string) *paceEnd {
	e := p.ends[name]
	if e == nil {
		e = &paceEnd{}
		p.ends[name] = e
	}
	return e
}

// wait 는 끝점 name 의 다음 요청을 보내도 되는 시각까지 쉼: 막음 시각과 「직전 요청 끝 + 간격」 가운데 늦은 쪽. 그 끝점의 첫 요청은 막음만 기다림.
// name 이 "" 이면(토큰 발급 POST) 쉬지 않음. 쉼이 실패하면 그 오류를 돌려줌 — 부른 쪽은 요청을 보내지 않음.
func (p *runPacer) wait(ctx context.Context, name string) error {
	if p == nil || name == "" {
		return nil
	}
	until := p.hold
	if e := p.ends[name]; e != nil {
		if t := e.lastAt.Add(e.interval()); t.After(until) {
			until = t
		}
	}
	d := until.Sub(p.now())
	if d <= 0 {
		return nil
	}
	if err := p.sleep(ctx, d); err != nil {
		return fmt.Errorf("a233: 호출 간격 대기 중단 — 요청을 보내지 않음: %w", err)
	}
	p.end(name).waited += d
	return nil
}

// note 는 끝점 name 으로 보낸 요청 하나의 결과를 적음. err 가 nil 이 아니면 resp 는 nil 임(RoundTripper 계약) — 그때도 요청 끝 시각은 찍음.
// name 이 "" 이면(토큰 발급 POST) 적지 않음 — 그 응답의 한도 헤더는 읽지 않음.
func (p *runPacer) note(name string, resp *http.Response, err error) {
	if p == nil || name == "" {
		return
	}
	e := p.end(name)
	e.lastAt = p.now()
	e.sent++
	if err != nil {
		return
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		e.limited++
	}
	l := fetchReadLimits(resp.Header)
	if !l.ok {
		e.unknown = true
		return
	}
	if e.minLimit == 0 || l.limit < e.minLimit {
		e.minLimit = l.limit
	}
	if l.remaining == 0 {
		// 요청은 막음이 지난 뒤에만 나가므로 새 막음은 늘 옛 막음보다 늦음 — 비교 없이 덮어씀.
		p.hold = e.lastAt.Add(time.Duration(l.reset) * time.Second)
	}
}

// String 은 간격 줄임 — 끝점 이름 순으로 요청 수 · 가장 작은 Limit · 429 수 · 쉰 시간 합. 보낸 요청이 없으면 「요청 0」.
func (p *runPacer) String() string {
	var parts []string
	for _, name := range slices.Sorted(maps.Keys(p.ends)) {
		e := p.ends[name]
		limit := "미상"
		if e.minLimit > 0 {
			limit = fmt.Sprint(e.minLimit)
			if e.unknown {
				limit += "(헤더 없는 응답 있음)"
			}
		}
		parts = append(parts, fmt.Sprintf("%s 요청 %d · limit %s · 429 %d · 쉼 %.1f초", name, e.sent, limit, e.limited, e.waited.Seconds()))
	}
	if len(parts) == 0 {
		return "요청 0"
	}
	return strings.Join(parts, "; ")
}
