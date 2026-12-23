package main

// run_cmd.go 는 run 명령임(design D1 · D2 · D8 · D12): 차단 창 확인 → 공식 클라이언트 열기(별도 키 디렉터리 · 토큰 캐시 필수)
// → 거래일 목록 → 단계 계산 · 쓰기(state.go Run). 시계와 클라이언트 열기는 runDeps 로 주입함(시험은 고정 시계 · httptest).
// 단계 고르기: KR 은 회차가 둘이라(15:45 체결 · 20:30 신호, D4 · D8) --stage 로 받고, US 는 한 회차가 체결 → 신호를 차례로 씀.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

// officialHTTPTimeout 은 요청 하나의 시간 상한임 — 공식 클라이언트 기본값(internal/official/client.go defaultTimeout)과 같은 값.
// WithHTTPClient 로 전송을 바꾸면 기본 클라이언트를 못 쓰므로 같은 값을 여기 둠.
const officialHTTPTimeout = 15 * time.Second

// errRunUsage 는 run 인자 오류임(cli 가 사용법 rc 2 로 바꿈).
var errRunUsage = errors.New("run usage")

// runDeps 는 run 의 바깥 의존(시계 · 클라이언트 열기)임. 시험만 바꿈.
var runDeps = struct {
	now  func() time.Time
	open func(configDir string, rec *sourceRecorder) (officialReader, error)
	disc disclosureAssembler
	// discOpen 은 공시 세션 열기임(비밀 파일 읽기 + 클라이언트 + 캐시 디렉터리). 시험은 가짜 전송 · 가짜 비밀로 바꿈.
	discOpen func(m Market, cacheDir string, maxCalls int, now func() time.Time) (*discSession, error)
}{
	now:      time.Now,
	disc:     laneABDisc{}, // 레인 A · B 조립(W2a · W2b · W3b) — Lanes 가 (true, true) 라 KR · US 둘 다 돎(KR 켜기 — 사람 승인 2026-12-24, design D10 169)
	discOpen: openDiscSessionD2,
	open: func(configDir string, rec *sourceRecorder) (officialReader, error) {
		// 실제 실행만 호출 간격을 둠(run_pace.go, design D10 155) — 시험은 open 을 바꿔 끼우므로 쉬지 않음.
		rec.pace = newRunPacer(rec.now)
		c, err := openRecordedOfficial(configDir, rec, http.DefaultTransport.(*http.Transport).Clone())
		if err != nil {
			return nil, err // nil *official.Client 를 인터페이스에 담아 돌려주지 않음
		}
		return c, nil
	},
}

// openRecordedOfficial 은 응답 기록 전송(rec)을 base 위에 끼운 공식 클라이언트를 엶. 키 디렉터리 검사는 officialOpen 그대로.
// extra 는 시험이 로컬 서버 주소를 넘기는 자리임.
// 외부 리뷰 5번(사람 회신 2026-12-15 — 조건 셋): 리다이렉트는 따라가지 않음 — 3xx 는 응답 그대로 돌아와 공식 클라이언트의 「2xx 아님」 길
// (client.go send · token.go exchange → classifyStatus → *official.APIError)로 감. Go 기본 동작은 10번까지 따라가고 307 · 308 이면 토큰 발급 본문(키 · 비밀키)째
// 다른 호스트로 다시 보냄. 기록 전송의 허용 기준 주소는 클라이언트가 실제로 부를 기준 주소(BaseURL)에서 유도함 — 생산은 internal/official 기본값,
// 시험은 extra 의 WithBaseURL 로컬 서버(같은 자리 · 같은 방법). 클라이언트 생성은 요청을 보내지 않으므로 첫 요청 전에 기준 주소가 섬.
func openRecordedOfficial(configDir string, rec *sourceRecorder, base http.RoundTripper, extra ...official.Option) (*official.Client, error) {
	rec.base = base
	hc := &http.Client{
		Timeout:   officialHTTPTimeout,
		Transport: rec,
		// 공시 클라이언트(disclosure_http.go)와 같은 꼴 — 3xx 를 그대로 받음.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	opts := append([]official.Option{official.WithHTTPClient(hc)}, extra...)
	c, err := officialOpen(configDir, opts...)
	if err != nil {
		return nil, err
	}
	o, err := url.Parse(c.BaseURL())
	if err != nil || o.Host == "" || o.Scheme != "https" && o.Scheme != "http" {
		return nil, errors.New("a233: 공식 API 기준 주소를 해석하지 못해 거부") // 주소는 싣지 않음(기록 전송 거절 문구와 같은 관례)
	}
	rec.origin = o
	return c, nil
}

// openDiscSessionD2 는 design D2 의 비밀 파일(~/.config/tossos-a233/opendart.key · edgar-contact)로 공시 세션을 엶.
// 그 시장이 쓰는 비밀 하나만 읽음(KR 은 OpenDART 키, US 는 EDGAR 연락처) — 경로 인자는 두지 않음(D2 「한 파일만 읽는다」).
func openDiscSessionD2(m Market, cacheDir string, maxCalls int, now func() time.Time) (*discSession, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(home, ".config", "tossos-a233")
	var key, contact string
	if m == MarketKR {
		key, err = readOpenDARTKey(filepath.Join(dir, "opendart.key"))
	} else {
		contact, err = readEDGARContact(filepath.Join(dir, "edgar-contact"))
	}
	if err != nil {
		return nil, err
	}
	// 전송은 호스트로 갈림 — OpenDART 만 옛 암호(RSA 키 교환)를 더한 설정, EDGAR 는 Go 기본 전송(disclosure_tls.go, design D10 150).
	return openDiscSession(m, cacheDir, maxCalls, key, contact, newDiscTransport(), now)
}

// discCapArg 는 시장별 공시 호출 상한 인자임(KR 실행은 OpenDART, US 실행은 EDGAR 만 부름 — design D12 추가).
var discCapArg = map[Market]string{MarketKR: "--max-dart-calls", MarketUS: "--max-edgar-calls"}

// insideDir 은 p 가 root 와 같거나 그 아래인지임(절대 경로로 바꿔 비교 — 심링크는 따라가지 않음).
func insideDir(p, root string) (bool, error) {
	ap, err := filepath.Abs(p)
	if err != nil {
		return false, err
	}
	ar, err := filepath.Abs(root)
	if err != nil {
		return false, err
	}
	return ap == ar || strings.HasPrefix(ap, ar+string(filepath.Separator)), nil
}

// runCommand 는 run 을 실행함. vals 는 cli 가 거른 인자(빈 값 · 중복 없음), state 는 상태 루트.
func runCommand(vals map[string]string, state string, stdout io.Writer) error {
	m, day, stage, configDir := Market(vals["--market"]), vals["--date"], vals["--stage"], vals["--config-dir"]
	usage := func(msg string) error { return fmt.Errorf("%w: %s", errRunUsage, msg) }
	switch {
	case m != MarketKR && m != MarketUS:
		return usage("--market 은 KR 또는 US")
	case !officialValidDate(day):
		return usage("--date 는 YYYY-MM-DD")
	case configDir == "":
		return usage("--config-dir 필수(기본 경로 금지)")
	case m == MarketKR && stage != StageFills && stage != stageSignals:
		return usage("KR 은 --stage fills|signals 필요(15:45 체결 · 20:30 신호 회차)")
	case m == MarketUS && stage != "":
		return usage("US 는 --stage 없음(한 회차가 체결 → 신호를 차례로 씀)")
	}
	// KR 체결 회차는 공시를 부르지 않으므로 공시 상한 인자를 받지 않음(D10 71 — 다른 시장 상한 인자와 같은 사용법 오류).
	// 캐시 인자는 받음(선택 — D10 72): 그 실행이 지난 신호 단계를 메우면 캐시 전용 세션으로 그날 원문만 읽음(키 · HTTP 0).
	krFills := m == MarketKR && stage == StageFills
	if krFills && vals[discCapArg[MarketKR]] != "" {
		return usage(fmt.Sprintf("KR --stage fills 는 %s 를 받지 않음(체결 회차는 공시를 부르지 않음)", discCapArg[MarketKR]))
	}
	// 호출 상한은 design 에 수치가 없음(첫 실호출에서 정함, D3) — 지어내지 않고 실행하는 사람이 정함.
	maxCalls, err := strconv.Atoi(vals["--max-calls"])
	if err != nil || maxCalls < 1 {
		return usage("--max-calls 는 양의 정수(HTTP 시도 상한)")
	}
	// 공시 호출 상한도 실행하는 사람이 정함(design D12 추가 — 기본값 없음). 그 시장이 부르지 않는 출처의 상한은 받지 않음(헷갈리지 않게).
	capArg := discCapArg[m]
	for _, other := range discCapArg {
		if other != capArg && vals[other] != "" {
			return usage(fmt.Sprintf("%s 실행은 %s 를 받지 않음(%s 만)", m, other, capArg))
		}
	}
	var discMax int
	cacheDir := vals["--disclosure-cache"]
	if !krFills {
		discMax, err = strconv.Atoi(vals[capArg])
		if err != nil || discMax < 1 || m == MarketKR && discMax > dartDailyLimit {
			return usage(fmt.Sprintf("%s 는 양의 정수(공시 HTTP 시도 상한, OpenDART 는 %d 이하)", capArg, dartDailyLimit))
		}
		if cacheDir == "" {
			return usage("--disclosure-cache 필수(상태 디렉터리 밖 공시 문서 캐시)")
		}
	}
	// 단계 디렉터리는 한 번만 쓰므로 캐시를 그 안에 섞지 않음(design D12 추가 「상태 디렉터리 밖 경로」) — KR 체결 회차의 선택 캐시도 같음.
	if cacheDir != "" {
		if in, err := insideDir(cacheDir, state); err != nil || in {
			return usage("--disclosure-cache 는 상태 디렉터리 밖이어야 함")
		}
	}
	// 공시 조립이 그 시장에 필요한 레인(KR: A · B, US: A)을 다 끼우기 전에는 호출 · 쓰기 전에 거부함(design D12) —
	// 공시 필드가 비면 가격 통과 후보가 전부 input_missing 보류(매수 0)라 한 달 비교가 「규칙」이 아니라 「배선 안 됨」을 재게 됨.
	if la, lb := runDeps.disc.Lanes(); !la || m == MarketKR && !lb {
		return fmt.Errorf("a233: run refused — 공시 조립 미배선(W2 · W3): KR 은 레인 A · B, US 는 레인 A 가 필요함 (%s, 끼움 A %t · B %t)", m, la, lb)
	}
	now := runDeps.now()
	if marketHoursBlocked(now) {
		return fmt.Errorf("a233: run refused inside the market-hours block window (%s)", now.Format(time.RFC3339))
	}
	refs, err := marketStages(state, m)
	if err != nil {
		return err
	}
	stages := []string{stage}
	if m == MarketUS {
		stages = []string{StageFills, stageSignals}
		// 앞선 실행이 그날 체결 단계만 쓰고 멈췄으면 신호 단계만 이어 씀.
		if n := len(refs); n > 0 && refs[n-1].day == day && refs[n-1].stage == StageFills {
			stages = stages[1:]
		}
	}
	// state.go Run 이 거부할 순서(이미 쓴 단계 · 그 뒤 단계가 쓰인 자리 · 그날 체결 없는 신호)는 클라이언트를 열기 전에 거부함 —
	// Run 도 거부하지만 그때는 지수 일봉 · 달력을 이미 받은 뒤라 호출만 씀. 순서는 Run 의 단계 순서(날짜, 체결 → 신호)와 같음.
	if n := len(refs); n > 0 {
		last := refs[n-1]
		if last.day > day || last.day == day && (last.stage == stageSignals || stages[0] == StageFills) {
			return fmt.Errorf("%w: %s %s %s (last written %s)", errStageExists, m, day, stages[0], last.name())
		}
	}
	if n := len(refs); stages[0] == stageSignals && (n == 0 || refs[n-1].day != day) {
		return fmt.Errorf("a233: %s %s signals needs that day's fills written just before", m, day)
	}
	// 규칙 판 줄(D10 111 (ㄹ)) — Run 이 단계에 싣는 값과 같은 자리(stageRulesStamp)에서 만들고, 첫 단계를 쓴 뒤 그 단계 줄 앞에 한 번만 냄
	// (쓰지 못한 실행에는 내지 않음 — 버린 단계의 줄과 같은 관례). 순수 로컬 계산이라 클라이언트를 열기 전에 만듦(실패해도 HTTP 0).
	stamp, err := stageRulesStamp()
	if err != nil {
		return err
	}
	// 진입 조건(외부 리뷰 지적 2): 공시 세션 · 공식 클라이언트를 열기 전(HTTP 0)에 두 시장 상태 전체를 검증함 — 갈리면 멈추고 아무것도 쓰지 않음.
	// Run 도 쓰기 전에 같은 함수로 다시 검증하고 그 원장으로 이어 씀(여기서는 호출 전에 거부하려는 것).
	// 검증 결과(마지막으로 쓴 날 · 그 단계의 거래일 목록)는 공급자의 직전 영업일 사슬에 넘김.
	vs, _, err := verifyState(state, &stamp)
	if err != nil {
		return fmt.Errorf("a233: run refused — %w", err)
	}
	var ds *discSession
	if krFills {
		// 캐시 전용 세션(키를 읽지 않음 · 요청 0 — 지난 신호 단계 메우기용). 캐시 인자가 없으면 아무 원문도 읽지 않아 가격 통과 후보 전원 결측.
		ds, err = openCacheOnlySession(m, cacheDir, runDeps.now)
	} else {
		ds, err = runDeps.discOpen(m, cacheDir, discMax, runDeps.now)
	}
	if err != nil {
		return err
	}
	rec := &sourceRecorder{now: runDeps.now}
	r, err := runDeps.open(configDir, rec)
	if err != nil {
		return err
	}
	a := newOfficialAdapter(r, maxCalls)
	a.tokenEnded = rec.tokenEnded // 토큰 발급에서 끝난 실패를 어댑터가 알게 함(시도 수 + 인증 걸쇠 — official.go errorOutcome)
	// failed 는 호출 뒤 실패에 시도 수를 붙이고, 호출 상한에 닿았으면 다음 행동을 알려 줌(결정 A — 상한 수치는 실행하는 사람이 정함).
	// 공시 상한은 단계를 버리지 않으므로(D10 72 — 남은 종목 refresh_deferred) 여기 오지 않음: 「올려 다시 실행」 문구는 단계 미기록 경로(공식 상한)에만 둠.
	failed := func(err error) error {
		err = fmt.Errorf("%w (HTTP attempts %d)", err, a.Attempts())
		// 멈춘 실행(5xx · 429 · 401)이 가장 알아야 할 값이라 실패 문구에도 전송 계측을 붙임(성공하면 아래 stdout 줄).
		err = fmt.Errorf("%w (전송 계측 — %s)", err, rec.meter.String())
		if rec.pace != nil {
			err = fmt.Errorf("%w (호출 간격 — %s)", err, rec.pace.String()) // 429 를 준 끝점 · 끝점별 한도가 여기서 보임
		}
		if !krFills {
			err = fmt.Errorf("%w (disclosure HTTP attempts %d)", err, ds.group(m).calls)
			err = fmt.Errorf("%w (공시 전송 계측 — %s)", err, ds.tap.meter.String()) // 멈추게 한 코드(429 · 5xx · 404)가 여기서 보임
		}
		if a.Transient() == officialReasonCallCap {
			err = fmt.Errorf("%w — 호출 상한 도달: --max-calls 를 올려 다시 실행", err)
		}
		return err
	}
	sup, err := newOfficialSupplier(context.Background(), a, rec, m, state, day, vs[m])
	if err != nil {
		return failed(err)
	}
	sup.disc, sup.ds = runDeps.disc, ds
	if ds != nil && m == MarketUS {
		ds.future = sup.futureDays // US 실적 구간의 미래 거래일(공식 달력 다음 영업일 사슬)
	}
	// 체결 · 신호 단계의 시각 하한은 공급자(supply)가 D 단계 입력을 줄 때 봄 — 명령 경로(KR 두 회차 · US 한 회차 · 이어 쓰기 · 메우기)와 무관한 한 자리.
	for i, st := range stages {
		if err := Run(state, m, day, st, sup.days, sup.supply); err != nil {
			return failed(err)
		}
		if i == 0 {
			fmt.Fprintf(stdout, "run: 규칙 판 %s\n", stamp.label())
		}
		fmt.Fprintf(stdout, "run: %s %s %s 씀\n", m, day, st)
	}
	// 창 확인 진행 줄(r1j — 몇 번째 봉까지 · 멈춘 이유). 쓴 실행에서만(버린 단계의 줄은 내지 않음).
	if line := sup.windowLine(); line != "" {
		fmt.Fprintln(stdout, line)
	}
	// 공시 한도로 갱신 못 한 종목(D10 72) · 메우기 원문 없는 종목(D12 추가 4) — 조용히 넘어가지 않게, 리포트에도 남음. 실행이 성공한 뒤에만 — 버린 단계의 줄은 내지 않음.
	for _, line := range sup.deferred {
		fmt.Fprintln(stdout, line)
	}
	if !krFills {
		fmt.Fprintf(stdout, "run: 공시 HTTP 시도 %d / 상한 %d\n", ds.group(m).calls, discMax)
		// 그 시도의 응답 코드별 수(disclosure_meter.go) — 합이 바로 위 줄의 시도 수와 같음.
		fmt.Fprintf(stdout, "run: 공시 전송 계측 — %s\n", ds.tap.meter.String())
	}
	// 호출 간격 줄(run_pace.go — 끝점별 요청 수 · 가장 작은 한도 · 429 수 · 쉰 시간). 간격기가 붙은 실행에서만, 전송 계측 줄 앞에.
	if rec.pace != nil {
		fmt.Fprintf(stdout, "run: 호출 간격 — %s\n", rec.pace.String())
	}
	// 전송 계측 줄(run_meter.go — tasks 5.2 가 세는 401 · 토큰 발급 횟수 · 한도 헤더). 「HTTP 시도」 줄이 마지막이라는 계약은 그대로 둠.
	fmt.Fprintf(stdout, "run: 전송 계측 — %s\n", rec.meter.String())
	fmt.Fprintf(stdout, "run: HTTP 시도 %d / 상한 %d\n", a.Attempts(), maxCalls)
	return nil
}
