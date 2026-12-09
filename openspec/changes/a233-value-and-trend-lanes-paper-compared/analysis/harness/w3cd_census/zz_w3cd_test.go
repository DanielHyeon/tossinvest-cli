//go:build ignore

// a233 W3c-D 실제 감사의견 수집기 · 판정 연결(D10 97 승인). 저장소 tools/ 에는 커밋하지 않음 —
// 실행기 w3cd.py 가 `git archive` 로 푼 도구 폴더 사본에 zz_w3cd_test.go 로 넣고(첫 줄 build 꼬리표를 떼고) 시험 하나만 돌림.
// 도구는 package main 이라 밖에서 import 할 수 없어 같은 패키지 시험 파일로 둠. 생산 코드는 고치지 않고 세션의 필드만 설정함.
//
// 무엇을 하나:
//   - TestZZW3CDCollect: 단계(list · pilot · full)를 환경변수로 받아 회사 목록 · 사업보고서 감사의견을 받아 저장소 밖 폴더에 쌓음.
//     실호출은 W3CD_LIVE=1 과 W3CD_LIVE_ARG=--live(실행기가 --live 를 받았을 때만 넣음) 둘 다 있을 때만 — 하나라도 없으면 가짜 전송.
//   - TestZZW3CDClassify: 수집 줄의 의견 · 기간 · 보고서를 이 사본(판정 기준 리비전)의 판정 함수로 판정함(실호출 0).
//   - TestZZW3CDSelf*: 가짜 전송 · 가짜 시계 · 임시 폴더로 수집기 동작을 잼(실호출 0, 실제로 자지 않음).
//
// 보관 형식은 Manager 수집(2026-12-09 20:17~)과 같음: corp-codes.json(종목코드 → 고유번호) · audit-2025.jsonl(회사마다 한 줄) · cache/(도구 응답 캐시).
// 이어 받기: result != "error" 인 줄의 회사는 건너뜀(오류 줄은 다시 받음). 도구 캐시는 단계 날짜 이름이라 다음 날엔 안 맞으므로 JSONL 로 판단함.

package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

const (
	w3cdYear    = 2025
	w3cdFakeKey = "w3cdfakekey0000000000000000000000000000"
	// w3cdLimitMode 는 한도 헤더를 모를 때의 모드 문구임(design D3 「한도 미상 모드」 문구 그대로).
	w3cdLimitMode = "한도 헤더 없음 — 한도를 몰라서 느리게 감(초당 1회 시작)"
)

// w3cdBackoff 는 429 · 403 재시도 대기임(design D3 한도 미상 모드 — 1 → 2 → … → 60초, 60초 대기 뒤에도 실패하면 멈춤).
var w3cdBackoff = []time.Duration{1 * time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second, 32 * time.Second, 60 * time.Second}

var w3cdKST = time.FixedZone("KST", 9*3600)

// w3cdLine 은 audit-2025.jsonl 한 줄임(Manager 형식 그대로 — 도구 구조체를 JSON 그대로 실음).
type w3cdLine struct {
	Corp      string            `json:"corp"`
	Stock     string            `json:"stock"`
	Year      int               `json:"year"`
	Result    string            `json:"result"` // ok · no_report(013) · error
	Reason    string            `json:"reason,omitempty"`
	Audit     *DartAudit        `json:"audit,omitempty"`
	Verdict   *DartAuditVerdict `json:"verdict_at_collect,omitempty"`
	FetchedAt string            `json:"fetched_at"`
}

type w3cdCfg struct {
	stage    string // list · pilot · full
	store    string
	maxCalls int
	pilotN   int
	mode     string // live · fake(진행 기록용 표시)
	open     func(cacheDir string, maxCalls int) (*discSession, error)
	now      func() time.Time
	sleep    func(time.Duration)
}

// w3cdStop 은 멈춤 사유임 — 상한 도달처럼 이어 받으면 되는 멈춤은 오류로 돌려주지 않음(실행기 rc 0).
type w3cdStop struct{ reason string }

func (e *w3cdStop) Error() string { return "W3CD STOP " + e.reason }

// w3cdLiveOn 은 실호출 모드 여부임 — 환경변수와 실행기 인자 둘 다 있어야 참(기본값은 가짜 전송).
func w3cdLiveOn(getenv func(string) string) bool {
	return getenv("W3CD_LIVE") == "1" && getenv("W3CD_LIVE_ARG") == "--live"
}

func TestZZW3CDCollect(t *testing.T) {
	stage := os.Getenv("W3CD_STAGE")
	if stage == "" {
		t.Skip("W3CD_STAGE 없음")
	}
	maxCalls, err := strconv.Atoi(os.Getenv("W3CD_MAX_CALLS"))
	if err != nil {
		t.Fatal("W3CD_MAX_CALLS 숫자 아님")
	}
	pilotN, _ := strconv.Atoi(os.Getenv("W3CD_PILOT_N"))
	cfg := w3cdCfg{stage: stage, store: os.Getenv("W3CD_STORE"), maxCalls: maxCalls, pilotN: pilotN,
		now: func() time.Time { return time.Now().In(w3cdKST) }, sleep: time.Sleep}
	if cfg.store == "" {
		t.Fatal("W3CD_STORE 없음")
	}
	if w3cdLiveOn(os.Getenv) {
		cfg.mode = "live"
		cfg.open = func(dir string, n int) (*discSession, error) { return openDiscSessionD2(MarketKR, dir, n, cfg.now) }
	} else {
		fx, err := w3cdLoadFake(os.Getenv("W3CD_FAKE"))
		if err != nil {
			t.Fatal(err)
		}
		clk := w3cdNewClock()
		cfg.mode, cfg.now, cfg.sleep = "fake", clk.now, clk.sleep
		cfg.open = func(dir string, n int) (*discSession, error) {
			return openDiscSession(MarketKR, dir, n, w3cdFakeKey, "", fx, clk.now)
		}
	}
	fmt.Printf("W3CD mode=%s stage=%s\n", cfg.mode, cfg.stage)
	if err := w3cdRun(context.Background(), cfg, os.Stdout); err != nil {
		t.Fatal(err)
	}
}

// w3cdRun 은 단계 하나를 돌림. 호출 상한은 min(--max-calls, 하루 2,000 − 오늘 이미 쓴 수)이고 도구 세션 상한이 그 값을 강제함.
func w3cdRun(ctx context.Context, cfg w3cdCfg, w io.Writer) error {
	if cfg.maxCalls < 1 || cfg.maxCalls > dartDailyLimit {
		// 세션 상한은 disclosure_http.go:105 가 1..2000 으로 막음(design D3 보수적 하한) — 그보다 먼저 사람이 읽는 문구로 거절함
		return fmt.Errorf("--max-calls %d: 1..%d 만 받음(design D3 하루 2,000 · disclosure_http.go:36)", cfg.maxCalls, dartDailyLimit)
	}
	if err := os.MkdirAll(cfg.store, 0o700); err != nil {
		return fmt.Errorf("보관 폴더 %s 를 만들 수 없음", cfg.store)
	}
	if fi, err := os.Lstat(cfg.store); err != nil || !fi.IsDir() {
		return fmt.Errorf("보관 폴더 %s 가 일반 폴더가 아님", cfg.store)
	}
	day := cfg.now().Format(time.DateOnly)
	jsonl := filepath.Join(cfg.store, fmt.Sprintf("audit-%d.jsonl", w3cdYear))
	used, err := w3cdUsedOn(cfg.store, jsonl, day)
	if err != nil {
		return err
	}
	budget := min(cfg.maxCalls, dartDailyLimit-used)
	pr := &w3cdProgress{path: filepath.Join(cfg.store, "progress.jsonl"), cfg: cfg}
	codesPath := filepath.Join(cfg.store, "corp-codes.json")
	if cfg.stage == "list" {
		return w3cdList(ctx, cfg, w, pr, codesPath, day, budget)
	}
	if cfg.stage != "pilot" && cfg.stage != "full" {
		return fmt.Errorf("단계 %q: list · pilot · full 만 받음", cfg.stage)
	}
	var codes map[string]string
	b, err := os.ReadFile(codesPath)
	if err != nil || json.Unmarshal(b, &codes) != nil {
		return fmt.Errorf("%s 를 못 읽음 — list 단계를 먼저 돌릴 것", codesPath)
	}
	stocks := make([]string, 0, len(codes))
	for k := range codes {
		stocks = append(stocks, k)
	}
	slices.Sort(stocks)
	if cfg.stage == "pilot" {
		stocks = stocks[:min(max(cfg.pilotN, 0), len(stocks))]
	}
	done, err := w3cdDone(jsonl)
	if err != nil {
		return err
	}
	var todo []string
	for _, st := range stocks {
		if !done[codes[st]] {
			todo = append(todo, st)
		}
	}
	fmt.Fprintf(w, "W3CD %s(%s): 대상 %d · 이미 받음 %d · 남음 %d · 이번에 최대 %d 번 부른다(--max-calls %d · 오늘 %s 이미 %d 번 · 하루 상한 %d · 429/403 재시도 포함) — 회사로는 최대 %d 곳\n",
		cfg.stage, cfg.mode, len(stocks), len(stocks)-len(todo), len(todo), max(budget, 0), cfg.maxCalls, day, used, dartDailyLimit, min(len(todo), max(budget, 0)))
	if len(todo) == 0 {
		fmt.Fprintln(w, "W3CD 남은 회사 없음 — 호출 0")
		return nil
	}
	if budget < 1 {
		pr.add(map[string]any{"event": "stop", "reason": "daily_cap_reached"})
		fmt.Fprintln(w, "W3CD STOP daily_cap_reached — 오늘 몫을 다 씀, 내일 같은 명령으로 이어 받음")
		return nil
	}
	s, hdr, err := w3cdOpen(cfg, budget)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(jsonl, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("%s 를 열 수 없음", jsonl)
	}
	defer f.Close()
	pr.add(map[string]any{"event": "start", "limit_mode": w3cdLimitMode, "budget": budget, "todo": len(todo)})
	t0 := cfg.now()
	cnt := map[string]int{}
	n, errs, streak, backoffs := 0, 0, 0, 0
	stop, fatal := "", false
	for _, st := range todo {
		corp := codes[st]
		c0, a0 := s.c.dart.calls, cfg.now()
		a, noData, bo, err := w3cdAudit(ctx, s, corp, day, cfg.sleep)
		backoffs += bo
		var de *discError
		if errors.As(err, &de) && de.Reason == discReasonCallCap {
			stop = "max_calls" // 상한 도달 — 줄을 쓰지 않고 다음 실행이 이어 받음
			break
		}
		if err != nil && !errors.As(err, &de) {
			return err // 취소된 ctx · 호출자 결함(도구 계약 — disclosure_http.go:7)
		}
		l := w3cdLine{Corp: corp, Stock: st, Year: w3cdYear, FetchedAt: a0.Format(time.RFC3339)}
		switch {
		case err != nil:
			l.Result, l.Reason = "error", w3cdRedact(s, err.Error())
			errs++
			streak++
			switch {
			case de.Reason == discReasonDartStatus:
				// 020 은 즉시 멈춤. 013 밖 상태는 도구가 걸쇠를 검(disclosure_http.go:238-240) — 남은 호출이 전부 막히므로 같이 멈춤
				stop, fatal = "dart_"+de.Detail, true
			case de.Reason == discReasonHTTP && slices.Contains([]string{"401", "403", "429"}, de.Detail):
				stop, fatal = "stopped_"+de.Detail, true // 401 은 즉시, 403 · 429 는 60초 대기 재시도 뒤에도 실패
			case de.Reason == discReasonStopped:
				stop, fatal = "latched_"+de.Detail, true
			}
		case noData:
			l.Result, streak = "no_report", 0
		default:
			v := dartAuditCurrentVerdict(a)
			l.Result, l.Audit, l.Verdict, streak = "ok", &a, &v, 0
		}
		j, _ := json.Marshal(l)
		if _, err := f.Write(append(j, '\n')); err != nil {
			return fmt.Errorf("%s 쓰기 실패", jsonl)
		}
		n++
		cnt[l.Result]++
		calls := s.c.dart.calls - c0
		pr.add(map[string]any{"event": "company", "corp": corp, "result": l.Result, "reason": l.Reason, "calls": calls,
			"extra": max(calls-1, 0), "backoffs": bo, "ms": cfg.now().Sub(a0).Milliseconds()})
		// 멈춤 규칙은 Manager 수집과 같음: 연속 오류 3 · 40건 뒤 오류율 5% 초과
		if stop == "" && streak >= 3 {
			stop, fatal = "3_consecutive_errors", true
		}
		if stop == "" && n >= 40 && 20*errs > n {
			stop, fatal = "error_rate_over_5pct", true
		}
		if stop != "" {
			break
		}
	}
	el := cfg.now().Sub(t0)
	per := time.Duration(0)
	if n > 0 {
		per = el / time.Duration(n)
	}
	hdrNote := fmt.Sprintf("응답 %d 개 중 한도 헤더(X-RateLimit-* · Retry-After) 있는 응답 %d — 도구 세션은 응답 헤더를 돌려주지 않아 수집기가 전송을 감싸 봄", hdr.resps, hdr.withHdr)
	pr.add(map[string]any{"event": "end", "stop": stop, "companies": n, "counts": cnt, "calls": s.c.dart.calls, "backoffs": backoffs,
		"elapsed_ms": el.Milliseconds(), "interval_ms": s.c.dart.minInterval.Milliseconds(), "limit_mode": w3cdLimitMode, "headers": hdr.seen, "header_note": hdrNote})
	cj, _ := json.Marshal(cnt)
	fmt.Fprintf(w, "W3CD done: 회사 %d · 호출 %d · 결과 %s · 오류율 %d/%d · 백오프 %d · 걸린 시간 %s · 건당 %s · 간격 %s\n",
		n, s.c.dart.calls, cj, errs, n, backoffs, el.Round(time.Second), per.Round(10*time.Millisecond), s.c.dart.minInterval)
	hj, _ := json.Marshal(hdr.seen)
	fmt.Fprintf(w, "W3CD 헤더: %s · 본 값 %s\n", hdrNote, hj)
	if stop != "" {
		fmt.Fprintf(w, "W3CD STOP %s\n", stop)
		if fatal {
			return &w3cdStop{stop}
		}
	}
	return nil
}

// w3cdList 는 회사 목록을 1회 받아 corp-codes.json 에 씀(이미 있으면 호출 0).
func w3cdList(ctx context.Context, cfg w3cdCfg, w io.Writer, pr *w3cdProgress, codesPath, day string, budget int) error {
	if b, err := os.ReadFile(codesPath); err == nil {
		var codes map[string]string
		if json.Unmarshal(b, &codes) == nil {
			fmt.Fprintf(w, "W3CD list: 이미 받음 — 호출 0 · 상장사(종목코드 있는 회사) %d\n", len(codes))
			return nil
		}
	}
	fmt.Fprintln(w, "W3CD list: 이번에 최대 1 번 부른다")
	if budget < 1 {
		fmt.Fprintln(w, "W3CD STOP daily_cap_reached")
		return nil
	}
	s, _, err := w3cdOpen(cfg, 1)
	if err != nil {
		return err
	}
	codes, err := s.dartCorpCodes(ctx, day)
	pr.add(map[string]any{"event": "list", "calls": s.c.dart.calls, "extra": s.c.dart.calls, "listed": len(codes)})
	if err != nil {
		return &w3cdStop{"list " + w3cdRedact(s, err.Error())}
	}
	b, _ := json.Marshal(codes)
	tmp := codesPath + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return fmt.Errorf("%s 쓰기 실패", tmp)
	}
	if err := os.Rename(tmp, codesPath); err != nil {
		return fmt.Errorf("%s 쓰기 실패", codesPath)
	}
	fmt.Fprintf(w, "W3CD list: 호출 %d · 상장사(종목코드 있는 회사) %d\n", s.c.dart.calls, len(codes))
	return nil
}

// w3cdOpen 은 도구 세션을 열고 시계 · 간격 · 헤더 관찰을 설정함(생산 코드 변경 없이 세션 필드만).
func w3cdOpen(cfg w3cdCfg, budget int) (*discSession, *w3cdHdr, error) {
	s, err := cfg.open(filepath.Join(cfg.store, "cache"), budget)
	if err != nil {
		return nil, nil, fmt.Errorf("세션 열기 실패: %v", err) // 도구 오류는 키 모양만 담음(secrets.go secretShape)
	}
	s.now, s.c.now, s.c.sleep = cfg.now, cfg.now, cfg.sleep
	s.wait = func(_ context.Context, d time.Duration) error { cfg.sleep(d); return nil }
	// 도구의 요청 간격 장치(disclosure_http.go:152-156)는 EDGAR 만 켜져 있음(:124) — OpenDART 도 초당 1회로 켬(한도 미상 모드)
	s.c.dart.minInterval = time.Second
	h := &w3cdHdr{base: s.tap.base, seen: map[string]string{}, secrets: s.secrets}
	s.tap.base = h
	return s, h, nil
}

// w3cdAudit 은 감사의견 하나를 받음. 429 · 403 은 도구가 걸쇠를 거므로(disclosure_http.go:176-178) 대기 뒤 걸쇠를 풀고 같은 요청을 다시 보냄.
// 대기는 1 → 2 → … → 60초, 60초 대기 뒤에도 실패하면 마지막 오류를 그대로 돌려줌(호출자가 멈춤). 회복하면 평상 간격을 두 배로(design D3).
func w3cdAudit(ctx context.Context, s *discSession, corp, day string, sleep func(time.Duration)) (a DartAudit, noData bool, backoffs int, err error) {
	for i := 0; ; i++ {
		a, noData, err = s.dartAudit(ctx, corp, w3cdYear, day)
		var de *discError
		if !(errors.As(err, &de) && de.Reason == discReasonHTTP && (de.Detail == "429" || de.Detail == "403")) {
			if i > 0 {
				s.c.dart.minInterval *= 2
			}
			return
		}
		if i == len(w3cdBackoff) {
			return
		}
		sleep(w3cdBackoff[i])
		backoffs++
		s.c.dart.stopped = ""
	}
}

// w3cdDone 은 이어 받기 집합임 — result != "error" 인 줄이 하나라도 있는 회사(Manager 규칙). 깨진 줄(쓰다 끊긴 끝 줄)은 건너뜀.
func w3cdDone(jsonl string) (map[string]bool, error) {
	done := map[string]bool{}
	err := w3cdEachLine(jsonl, func(l w3cdLine) {
		if l.Result != "error" {
			done[l.Corp] = true
		}
	})
	return done, err
}

// w3cdUsedOn 은 그 KST 날짜에 이미 쓴 호출 수임 — 회사 줄 수(캐시 적중 줄도 1로 셈 — 보수적) + 진행 기록의 덧 호출(재시도 · 목록).
// Manager 수집 줄은 진행 기록이 없어 줄 수로만 셈.
func w3cdUsedOn(store, jsonl, day string) (int, error) {
	used := 0
	if err := w3cdEachLine(jsonl, func(l w3cdLine) {
		if t, err := time.Parse(time.RFC3339, l.FetchedAt); err == nil && t.In(w3cdKST).Format(time.DateOnly) == day {
			used++
		}
	}); err != nil {
		return 0, err
	}
	f, err := os.Open(filepath.Join(store, "progress.jsonl"))
	if errors.Is(err, os.ErrNotExist) {
		return used, nil
	}
	if err != nil {
		return 0, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		var p struct {
			At    string `json:"at"`
			Extra int    `json:"extra"`
		}
		if json.Unmarshal(sc.Bytes(), &p) == nil && strings.HasPrefix(p.At, day) {
			used += p.Extra
		}
	}
	return used, sc.Err()
}

func w3cdEachLine(path string, fn func(w3cdLine)) error {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 64<<20) // 문단형 의견 줄이 길 수 있음
	for sc.Scan() {
		var l w3cdLine
		if json.Unmarshal(sc.Bytes(), &l) == nil && l.Corp != "" {
			fn(l)
		}
	}
	return sc.Err()
}

// w3cdRedact 는 오류 문구에서 비밀 값을 가림(도구 오류는 URL · 키를 싣지 않지만 한 번 더 막음).
func w3cdRedact(s *discSession, m string) string {
	for _, v := range s.secrets {
		m = strings.ReplaceAll(m, v, "<redacted>")
	}
	return m
}

type w3cdProgress struct {
	path string
	cfg  w3cdCfg
}

// add 는 진행 기록 한 줄을 덧붙임(실패해도 수집은 계속 — 정본은 audit JSONL).
func (p *w3cdProgress) add(m map[string]any) {
	m["at"], m["stage"], m["mode"] = p.cfg.now().Format(time.RFC3339), p.cfg.stage, p.cfg.mode
	j, _ := json.Marshal(m)
	f, err := os.OpenFile(p.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	f.Write(append(j, '\n'))
	f.Close()
}

// w3cdHdr 는 도구 전송 아래에 끼워 응답 헤더 가운데 한도 헤더 이름 · 값만 기록함(값에 비밀이 섞이면 가림).
type w3cdHdr struct {
	base           http.RoundTripper
	seen           map[string]string
	secrets        []string
	resps, withHdr int
}

func (h *w3cdHdr) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := h.base.RoundTrip(r)
	if err != nil {
		return resp, err
	}
	h.resps++
	hit := false
	for k, v := range resp.Header {
		lk := strings.ToLower(k)
		if strings.Contains(lk, "ratelimit") || strings.Contains(lk, "rate-limit") || lk == "retry-after" {
			val := strings.Join(v, ",")
			for _, s := range h.secrets {
				if strings.Contains(val, s) {
					val = "<redacted>"
				}
			}
			h.seen[k], hit = val, true
		}
	}
	if hit {
		h.withHdr++
	}
	return resp, nil
}

// --- 판정(세는 스크립트용, 실호출 0) ---

func TestZZW3CDClassify(t *testing.T) {
	in := os.Getenv("W3CD_CLASSIFY_IN")
	if in == "" {
		t.Skip("W3CD_CLASSIFY_IN 없음")
	}
	b, err := os.ReadFile(in)
	if err != nil {
		t.Fatal(err)
	}
	var x struct {
		Opinions []string    `json:"opinions"`
		Periods  []string    `json:"periods"`
		Audits   []DartAudit `json:"audits"`
	}
	if err := json.Unmarshal(b, &x); err != nil {
		t.Fatal(err)
	}
	var out struct {
		Opinions [][3]string        `json:"opinions"`
		Periods  []bool             `json:"periods"`
		Verdicts []DartAuditVerdict `json:"verdicts"`
	}
	for i := range x.Opinions {
		o, w, r := dartAuditClassify(&x.Opinions[i])
		out.Opinions = append(out.Opinions, [3]string{string(o), w, r})
	}
	for _, p := range x.Periods {
		out.Periods = append(out.Periods, dartAuditIsCurrent(p))
	}
	for _, a := range x.Audits {
		out.Verdicts = append(out.Verdicts, dartAuditCurrentVerdict(a))
	}
	b, _ = json.Marshal(out)
	if err := os.WriteFile(os.Getenv("W3CD_CLASSIFY_OUT"), b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// --- 가짜 전송 · 가짜 시계 ---

type w3cdClock struct {
	t     time.Time
	slept []time.Duration
}

func w3cdNewClock() *w3cdClock      { return &w3cdClock{t: time.Date(2026, 12, 10, 6, 0, 0, 0, w3cdKST)} }
func (c *w3cdClock) now() time.Time { return c.t }
func (c *w3cdClock) sleep(d time.Duration) {
	c.slept = append(c.slept, d)
	c.t = c.t.Add(d)
}

type w3cdFakeRow struct {
	Period   string  `json:"period"`
	Opinion  *string `json:"opinion"`
	Special  string  `json:"special"`
	Emphasis string  `json:"emphasis"`
	KeyAudit string  `json:"key_audit"`
}

// w3cdFakeResp 는 가짜 응답 하나임: http 0 이면 200, status 빈 값이면 000, stlm_dt 빈 값이면 2025-12-31.
type w3cdFakeResp struct {
	HTTP    int               `json:"http"`
	Status  string            `json:"status"`
	StlmDt  string            `json:"stlm_dt"`
	Rows    []w3cdFakeRow     `json:"rows"`
	Headers map[string]string `json:"headers"`
}

// w3cdFake 는 OpenDART 가짜 전송임. 회사별 응답 목록을 차례로 내고 마지막 것을 되풀이함, 목록이 없는 회사는 013.
type w3cdFake struct {
	Corps []struct {
		Corp  string `json:"corp"`
		Stock string `json:"stock"` // 빈 값 = 비상장
		Name  string `json:"name"`
	} `json:"corps"`
	Audit map[string][]w3cdFakeResp `json:"audit"`
	hits  map[string]int            // "corpcode" · 회사 고유번호별 실제 요청 수
}

func w3cdLoadFake(path string) (*w3cdFake, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("가짜 전송 픽스처 %q 를 못 읽음", path)
	}
	var f w3cdFake
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("가짜 전송 픽스처 모양: %v", err)
	}
	f.hits = map[string]int{}
	return &f, nil
}

func w3cdResp(r *http.Request, code int, hdr map[string]string, body []byte) *http.Response {
	h := http.Header{}
	for k, v := range hdr {
		h.Set(k, v)
	}
	return &http.Response{StatusCode: code, Header: h, Body: io.NopCloser(bytes.NewReader(body)), Request: r}
}

func (f *w3cdFake) RoundTrip(r *http.Request) (*http.Response, error) {
	q := r.URL.Query()
	if r.URL.Host != dartHost || q.Get("crtfc_key") != w3cdFakeKey {
		return nil, errors.New("w3cd fake: unexpected request")
	}
	switch r.URL.Path {
	case "/api/corpCode.xml":
		f.hits["corpcode"]++
		var x strings.Builder
		x.WriteString("<result>")
		for _, c := range f.Corps {
			fmt.Fprintf(&x, "<list><corp_code>%s</corp_code><corp_name>%s</corp_name><stock_code>%s </stock_code><modify_date>20261201</modify_date></list>", c.Corp, c.Name, c.Stock)
		}
		x.WriteString("</result>")
		var zb bytes.Buffer
		zw := zip.NewWriter(&zb)
		m, _ := zw.Create("CORPCODE.xml")
		m.Write([]byte(x.String()))
		zw.Close()
		return w3cdResp(r, 200, nil, zb.Bytes()), nil
	case "/api/accnutAdtorNmNdAdtOpinion.json":
		corp := q.Get("corp_code")
		f.hits[corp]++
		seq := f.Audit[corp]
		if len(seq) == 0 {
			return w3cdResp(r, 200, nil, []byte(`{"status":"013","message":"합성 — 조회된 데이타가 없습니다"}`)), nil
		}
		x := seq[min(f.hits[corp]-1, len(seq)-1)]
		if x.HTTP != 0 && x.HTTP != 200 {
			return w3cdResp(r, x.HTTP, x.Headers, nil), nil
		}
		if x.Status != "" && x.Status != "000" {
			return w3cdResp(r, 200, x.Headers, []byte(`{"status":"`+x.Status+`","message":"합성"}`)), nil
		}
		name := ""
		for _, c := range f.Corps {
			if c.Corp == corp {
				name = c.Name
			}
		}
		stlm := w3cdOr(x.StlmDt, "2025-12-31")
		list := []map[string]any{}
		for _, row := range x.Rows {
			m := map[string]any{"rcept_no": "202603" + corp, "corp_code": corp, "corp_name": name, "stlm_dt": stlm, "bsns_year": row.Period,
				"adtor": "합성회계법인", "adt_reprt_spcmnt_matter": row.Special, "emphs_matter": row.Emphasis, "core_adt_matter": row.KeyAudit}
			if row.Opinion != nil {
				m["adt_opinion"] = *row.Opinion
			}
			list = append(list, m)
		}
		b, _ := json.Marshal(map[string]any{"status": "000", "message": "정상", "list": list})
		return w3cdResp(r, 200, x.Headers, b), nil
	}
	return nil, errors.New("w3cd fake: unexpected path")
}

func w3cdOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// --- 수집기 자체 시험(가짜 전송 · 가짜 시계 · 임시 폴더, 실호출 0) ---

func w3cdOK(op string) []w3cdFakeResp {
	return []w3cdFakeResp{{Rows: []w3cdFakeRow{{Period: "제10기\n(당기)", Opinion: &op}, {Period: "제9기\n(전기)", Opinion: &op}}}}
}

// w3cdFx 는 상장 n 곳(고유번호 9000000k · 종목코드 90000k, 전부 적정) + 비상장 1 곳의 픽스처임.
func w3cdFx(n int) *w3cdFake {
	f := &w3cdFake{Audit: map[string][]w3cdFakeResp{}, hits: map[string]int{}}
	add := func(corp, stock string) {
		f.Corps = append(f.Corps, struct {
			Corp  string `json:"corp"`
			Stock string `json:"stock"`
			Name  string `json:"name"`
		}{corp, stock, "합성회사" + corp})
	}
	for k := 1; k <= n; k++ {
		corp := fmt.Sprintf("9%07d", k)
		add(corp, fmt.Sprintf("9%05d", k))
		f.Audit[corp] = w3cdOK("적정의견")
	}
	add("80000001", "") // 비상장 — 목록에서 빠져야 함
	return f
}

func w3cdCorp(k int) string { return fmt.Sprintf("9%07d", k) }

type w3cdT struct {
	t     *testing.T
	fx    *w3cdFake
	store string
	clk   *w3cdClock
}

func newW3cdT(t *testing.T, fx *w3cdFake) *w3cdT {
	return &w3cdT{t: t, fx: fx, store: filepath.Join(t.TempDir(), "store"), clk: w3cdNewClock()}
}

func (x *w3cdT) run(stage string, maxCalls, pilotN int) (string, error) {
	var out bytes.Buffer
	cfg := w3cdCfg{stage: stage, store: x.store, maxCalls: maxCalls, pilotN: pilotN, mode: "fake", now: x.clk.now, sleep: x.clk.sleep,
		open: func(dir string, n int) (*discSession, error) {
			return openDiscSession(MarketKR, dir, n, w3cdFakeKey, "", x.fx, x.clk.now)
		}}
	err := w3cdRun(context.Background(), cfg, &out)
	return out.String(), err
}

func (x *w3cdT) must(stage string, maxCalls, pilotN int) string {
	out, err := x.run(stage, maxCalls, pilotN)
	if err != nil {
		x.t.Fatalf("%s: %v\n%s", stage, err, out)
	}
	return out
}

func (x *w3cdT) auditHits() int {
	n := 0
	for k, v := range x.fx.hits {
		if k != "corpcode" {
			n += v
		}
	}
	return n
}

func (x *w3cdT) lines() []w3cdLine {
	var ls []w3cdLine
	if err := w3cdEachLine(filepath.Join(x.store, "audit-2025.jsonl"), func(l w3cdLine) { ls = append(ls, l) }); err != nil {
		x.t.Fatal(err)
	}
	return ls
}

func TestZZW3CDSelfStagesAndResume(t *testing.T) {
	x := newW3cdT(t, w3cdFx(5))
	out := x.must("list", 1, 0)
	if x.fx.hits["corpcode"] != 1 || !strings.Contains(out, "상장사(종목코드 있는 회사) 5") {
		t.Fatalf("list: hits %d\n%s", x.fx.hits["corpcode"], out)
	}
	if fi, err := os.Stat(x.store); err != nil || fi.Mode().Perm() != 0o700 {
		t.Fatalf("보관 폴더 권한: %v", fi.Mode())
	}
	x.must("list", 1, 0)
	if x.fx.hits["corpcode"] != 1 {
		t.Fatal("list 재실행이 다시 부름")
	}
	out = x.must("pilot", 10, 2)
	if x.auditHits() != 2 || !strings.Contains(out, "이번에 최대 10 번 부른다") || !strings.Contains(out, "회사로는 최대 2 곳") {
		t.Fatalf("pilot: hits %d\n%s", x.auditHits(), out)
	}
	sl0 := len(x.clk.slept)
	x.must("full", 10, 0)
	if x.auditHits() != 5 {
		t.Fatalf("full: hits %d", x.auditHits())
	}
	// 세 회사를 부르는 세션의 간격 재움 2번(첫 요청 앞은 안 잠) — 각 1초
	if got := x.clk.slept[sl0:]; !slices.Equal(got, []time.Duration{time.Second, time.Second}) {
		t.Fatalf("간격 재움 %v", got)
	}
	out = x.must("full", 10, 0)
	if x.auditHits() != 5 || !strings.Contains(out, "남은 회사 없음 — 호출 0") {
		t.Fatalf("이어 받기: 둘째 full 이 다시 부름 hits %d\n%s", x.auditHits(), out)
	}
	ls := x.lines()
	if len(ls) != 5 || ls[0].Result != "ok" || ls[0].Audit == nil || len(ls[0].Audit.Rows) != 2 || ls[0].Verdict == nil || ls[0].Verdict.Outcome != DartAuditPass {
		t.Fatalf("줄 모양: %+v", ls)
	}
	for _, l := range ls {
		if l.Stock == "" || l.Corp == "80000001" {
			t.Fatalf("비상장 회사가 들어감: %+v", l)
		}
	}
}

func TestZZW3CDSelfMaxCalls(t *testing.T) {
	x := newW3cdT(t, w3cdFx(5))
	x.must("list", 1, 0)
	for _, bad := range []int{0, dartDailyLimit + 1} {
		if _, err := x.run("full", bad, 0); err == nil || !strings.Contains(err.Error(), "1..2000") {
			t.Fatalf("--max-calls %d 거절 안 함: %v", bad, err)
		}
	}
	if x.auditHits() != 0 {
		t.Fatal("거절된 인자로 불렀음")
	}
	out := x.must("full", 2, 0)
	if x.auditHits() != 2 || !strings.Contains(out, "STOP max_calls") || len(x.lines()) != 2 {
		t.Fatalf("상한 2: hits %d\n%s", x.auditHits(), out)
	}
	x.must("full", 10, 0)
	if x.auditHits() != 5 || len(x.lines()) != 5 {
		t.Fatalf("상한 뒤 이어 받기: hits %d", x.auditHits())
	}
}

// 하루 상한: 오늘 날짜 줄 1,999 개가 이미 있으면 이번 몫은 1, 그다음은 0(호출 없이 멈춤).
func TestZZW3CDSelfDailyCap(t *testing.T) {
	x := newW3cdT(t, w3cdFx(3))
	x.must("list", 1, 0) // 진행 기록에 덧 호출 1(목록)
	var b strings.Builder
	for k := 0; k < dartDailyLimit-2; k++ {
		j, _ := json.Marshal(w3cdLine{Corp: fmt.Sprintf("7%07d", k), Result: "error", FetchedAt: x.clk.now().Format(time.RFC3339)})
		b.Write(append(j, '\n'))
	}
	if err := os.WriteFile(filepath.Join(x.store, "audit-2025.jsonl"), []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	out := x.must("full", 10, 0)
	if x.auditHits() != 1 || !strings.Contains(out, "이번에 최대 1 번") {
		t.Fatalf("하루 상한: hits %d\n%s", x.auditHits(), out)
	}
	out = x.must("full", 10, 0)
	if x.auditHits() != 1 || !strings.Contains(out, "daily_cap_reached") {
		t.Fatalf("하루 상한 소진: hits %d\n%s", x.auditHits(), out)
	}
}

func TestZZW3CDSelfResultKinds(t *testing.T) {
	fx := w3cdFx(5)
	delete(fx.Audit, w3cdCorp(2))                                                              // 013 → no_report
	fx.Audit[w3cdCorp(3)] = []w3cdFakeResp{{StlmDt: "2024-12-31", Rows: w3cdOK("적정")[0].Rows}} // 결산일 연도 불일치 → 도구 모양 오류(error)
	fx.Audit[w3cdCorp(5)] = []w3cdFakeResp{{HTTP: 500}, {Rows: w3cdOK("적정의견")[0].Rows}}        // 5xx → error, 다음 실행에서 정상
	x := newW3cdT(t, fx)
	x.must("list", 1, 0)
	x.must("full", 10, 0)
	got := map[string]string{}
	for _, l := range x.lines() {
		got[l.Corp] = l.Result + "|" + l.Reason
	}
	want := map[string]string{w3cdCorp(1): "ok|", w3cdCorp(2): "no_report|", w3cdCorp(4): "ok|"}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("%s: %q, want %q", k, got[k], v)
		}
	}
	if !strings.HasPrefix(got[w3cdCorp(3)], "error|") || !strings.Contains(got[w3cdCorp(3)], "schema") ||
		!strings.HasPrefix(got[w3cdCorp(5)], "error|") || !strings.Contains(got[w3cdCorp(5)], "500") {
		t.Fatalf("오류 줄: %v", got)
	}
	if strings.Contains(fmt.Sprint(got), w3cdFakeKey) {
		t.Fatal("키가 줄에 들어감")
	}
	// 오류 줄만 다시 부름 — ok · no_report 는 안 부름
	h0 := w3cdCopy(fx.hits)
	x.must("full", 10, 0)
	for k := 1; k <= 5; k++ {
		d := fx.hits[w3cdCorp(k)] - h0[w3cdCorp(k)]
		if want := map[int]int{3: 1, 5: 1}[k]; d != want {
			t.Fatalf("둘째 실행 회사 %d 호출 %d, want %d", k, d, want)
		}
	}
	done, _ := w3cdDone(filepath.Join(x.store, "audit-2025.jsonl"))
	if !done[w3cdCorp(5)] || done[w3cdCorp(3)] {
		t.Fatalf("이어 받기 집합: %v", done)
	}
}

func w3cdCopy(m map[string]int) map[string]int {
	o := map[string]int{}
	for k, v := range m {
		o[k] = v
	}
	return o
}

func TestZZW3CDSelf020StopsAtOnce(t *testing.T) {
	fx := w3cdFx(3)
	fx.Audit[w3cdCorp(2)] = []w3cdFakeResp{{Status: dartStatusLimit}}
	x := newW3cdT(t, fx)
	x.must("list", 1, 0)
	out, err := x.run("full", 10, 0)
	if err == nil || err.Error() != "W3CD STOP dart_020" || len(x.lines()) != 2 || fx.hits[w3cdCorp(3)] != 0 || fx.hits[w3cdCorp(2)] != 1 {
		t.Fatalf("020: err %v hits %v\n%s", err, fx.hits, out)
	}
}

func TestZZW3CDSelf429Backoff(t *testing.T) {
	fx := w3cdFx(3)
	ok := w3cdOK("적정의견")[0]
	fx.Audit[w3cdCorp(1)] = []w3cdFakeResp{{HTTP: 403}, {HTTP: 429, Headers: map[string]string{"Retry-After": "1"}}, ok}
	fx.Audit[w3cdCorp(2)] = []w3cdFakeResp{{HTTP: 429}} // 끝까지 429
	x := newW3cdT(t, fx)
	x.must("list", 1, 0)
	wall := time.Now()
	out, err := x.run("full", 50, 0)
	if time.Since(wall) > 30*time.Second {
		t.Fatal("실제로 잠")
	}
	if err == nil || !strings.Contains(err.Error(), "stopped_429") {
		t.Fatalf("429 소진 멈춤 없음: %v\n%s", err, out)
	}
	if fx.hits[w3cdCorp(1)] != 3 || fx.hits[w3cdCorp(2)] != 1+len(w3cdBackoff) || fx.hits[w3cdCorp(3)] != 0 {
		t.Fatalf("호출 수 %v", fx.hits)
	}
	// 백오프 1·2(회사 1) 뒤 간격이 2초로 두 배, 회사 2 의 1→60초 일곱 — 간격 재움과 섞여 있으므로 60초가 있는지 · 합계로 봄
	total := time.Duration(0)
	for _, d := range x.clk.slept {
		total += d
	}
	if !slices.Contains(x.clk.slept, 60*time.Second) || total < (1+2)*time.Second+(1+2+4+8+16+32+60)*time.Second {
		t.Fatalf("백오프 재움 %v", x.clk.slept)
	}
	ls := x.lines()
	if len(ls) != 2 || ls[0].Result != "ok" || ls[1].Result != "error" || !strings.Contains(ls[1].Reason, "429") {
		t.Fatalf("줄: %+v", ls)
	}
	if !strings.Contains(out, "간격 2s") || !strings.Contains(out, `"Retry-After":"1"`) {
		t.Fatalf("회복 뒤 간격 두 배 · 헤더 기록 없음\n%s", out)
	}
	pb, _ := os.ReadFile(filepath.Join(x.store, "progress.jsonl"))
	if !strings.Contains(string(pb), w3cdLimitMode) || !strings.Contains(string(pb), `"backoffs":9`) {
		t.Fatalf("진행 기록에 모드 · 백오프 수 없음\n%s", pb)
	}
}

func TestZZW3CDSelfStopRules(t *testing.T) {
	fx := w3cdFx(4)
	for k := 1; k <= 3; k++ {
		fx.Audit[w3cdCorp(k)] = []w3cdFakeResp{{HTTP: 500}}
	}
	x := newW3cdT(t, fx)
	x.must("list", 1, 0)
	if _, err := x.run("full", 10, 0); err == nil || !strings.Contains(err.Error(), "3_consecutive_errors") || fx.hits[w3cdCorp(4)] != 0 {
		t.Fatalf("연속 오류 3: %v %v", err, fx.hits)
	}
	// 40건 뒤 오류율: 41 곳 중 2·15·28 번째가 오류(연속 아님) — 40건째에서 3/40 > 5% 로 멈춤
	fx = w3cdFx(41)
	for _, k := range []int{2, 15, 28} {
		fx.Audit[w3cdCorp(k)] = []w3cdFakeResp{{HTTP: 500}}
	}
	x = newW3cdT(t, fx)
	x.must("list", 1, 0)
	if _, err := x.run("full", 100, 0); err == nil || !strings.Contains(err.Error(), "error_rate_over_5pct") || fx.hits[w3cdCorp(41)] != 0 {
		t.Fatalf("오류율: %v hits41 %d", err, fx.hits[w3cdCorp(41)])
	}
}

func TestZZW3CDSelfLiveSwitch(t *testing.T) {
	for _, c := range []struct {
		live, arg string
		want      bool
	}{{"1", "--live", true}, {"1", "", false}, {"", "--live", false}, {"0", "--live", false}, {"1", "live", false}, {"", "", false}} {
		env := map[string]string{"W3CD_LIVE": c.live, "W3CD_LIVE_ARG": c.arg}
		if got := w3cdLiveOn(func(k string) string { return env[k] }); got != c.want {
			t.Fatalf("%+v: %v", c, got)
		}
	}
}
