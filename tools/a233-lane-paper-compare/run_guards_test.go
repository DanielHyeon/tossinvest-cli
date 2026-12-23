package main

// run_guards_test.go 는 W1 Manager 검증(2026-12-07)의 후속 수리 시험임: 변이 생존 s7 · r2 · r14 를 닫는 시험과
// 결정 A(상한 문구) · B(KR 신호 20:00 하한) · C(두 하한이 어느 경로로도 안 빠짐) · D(공시 미배선 거부) · E(후보군 조회 시각) ·
// F(리포트 순위 근거 문장 · 늦은 조회 단계 수) · G(재쓰기 거부는 클라이언트 열기 전).

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestSupplierAsksMinuteFromFirstLabel 은 1분봉 요청의 첫 이름표가 정규장 시작 + 1분(KR 09:01)임을 고정함(변이 s7):
// 분봉 이력이 정확히 09:01 에서 시작하면 받히고, 첫 이름표를 09:00 으로 물리면 개장 분 미도달로 키가 빠짐.
func TestSupplierAsksMinuteFromFirstLabel(t *testing.T) {
	day := "2025-10-27"
	w := newRunWorld(t, []string{day})
	w.f.series[officialStockKey("000010", "1m")] = officialMinuteSeries("KRW", officialKR(day, 9, 1), officialKR(day, 15, 31))
	w.f.series[officialIndexKey("KOSPI", "1m")] = officialMinuteSeries("", officialKR(day, 9, 1), officialKR(day, 15, 31))
	a, _ := officialTestAdapter(t, w.f, 1000)
	s, err := newOfficialSupplier(context.Background(), a, lateRec(day), MarketKR, w.state, day, verifiedMarket{})
	if err != nil {
		t.Fatal(err)
	}
	prev := NewLedger()
	prev.Accounts[0].Positions = []Position{{Market: MarketKR, Symbol: "000010"}}
	in, err := s.supply(prev, day, StageFills)
	if err != nil {
		t.Fatal(err)
	}
	if bars := in.Fills.Stocks["000010"]; len(bars) != 391 || in.Fills.Index == nil {
		t.Errorf("09:01 에서 시작하는 1분봉 %d 개 · 지수 %v, want 391 · 있음", len(bars), in.Fills.Index != nil)
	}
}

// TestRunUSResumesNextDayAfterFillsOnlyDay 는 US 가 D−1 체결 단계만 쓰고 멈춘 뒤 D 로 다시 돌리면
// D−1 신호 → D 체결 → D 신호를 차례로 씀을 고정함(변이 r2 — 「같은 날」 조건이 빠지면 D 신호만 시도해 거부됨).
func TestRunUSResumesNextDayAfterFillsOnlyDay(t *testing.T) {
	d1, d2 := "2025-10-27", "2025-10-28"
	w := newRunWorld(t, []string{d1, d2})
	w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == "/api/v1/stocks/all" {
			http.Error(rw, "busy", http.StatusBadGateway)
			return true
		}
		return false
	}
	if rc, out, errOut := w.run(t, atKST("2025-10-28", 7, 0), "--market", "US", "--date", d1); rc != 1 || !strings.Contains(out, "US 2025-10-27 fills 씀") {
		t.Fatalf("첫 실행 rc %d out %q err %q, want D−1 체결만 쓰고 rc 1", rc, out, errOut)
	}
	w.f.fail = nil
	var order []string
	stateTrace = func(op, path string) {
		if op == "rename" {
			order = append(order, filepath.Base(filepath.Dir(path))+" "+filepath.Base(path))
		}
	}
	t.Cleanup(func() { stateTrace = nil })
	rc, out, errOut := w.run(t, atKST("2025-10-29", 7, 0), "--market", "US", "--date", d2)
	stateTrace = nil
	if rc != 0 {
		t.Fatalf("D 실행 rc %d out %q err %q", rc, out, errOut)
	}
	for _, st := range []struct{ day, stage string }{{d1, stageSignals}, {d2, StageFills}, {d2, stageSignals}} {
		if _, err := os.Stat(stagePath(w.state, MarketUS, st.day, st.stage, "accounts.json")); err != nil {
			t.Errorf("%s %s 단계 없음: %v", st.day, st.stage, err)
		}
	}
	want := []string{d1 + " " + stageSignals, d2 + " " + StageFills, d2 + " " + stageSignals}
	if fmt.Sprint(order) != fmt.Sprint(want) {
		t.Errorf("쓴 순서 %v, want %v", order, want)
	}
}

// TestRunPrintsHTTPAttempts 는 run 이 끝에 HTTP 시도 수와 상한을 한 줄로 냄을 고정함(변이 r14, design D10 65 「실제 호출 수」):
// 시도 수는 그 실행에서 서버가 받은 요청 수와 같아야 함.
func TestRunPrintsHTTPAttempts(t *testing.T) {
	day := "2025-10-27"
	w := newRunWorld(t, []string{day})
	before := w.f.hitCount()
	rc, out, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", "fills")
	if rc != 0 {
		t.Fatalf("rc %d err %q", rc, errOut)
	}
	n := w.f.hitCount() - before
	if want := fmt.Sprintf("run: HTTP 시도 %d / 상한 5000\n", n); n == 0 || !strings.HasSuffix(out, want) {
		t.Errorf("stdout %q, want 끝 줄 %q", out, want)
	}
}

// TestRunCallCapAsksToRaiseMaxCalls 는 호출 상한에 닿으면(공급자 시작 · 단계 중 둘 다) 단계를 쓰지 않고 「--max-calls 를 올려 다시 실행」을 냄을,
// 상한이 아닌 일시 실패(5xx)에는 그 문구가 없음을 고정함(결정 A).
func TestRunCallCapAsksToRaiseMaxCalls(t *testing.T) {
	day := "2025-10-27"
	w := newRunWorld(t, []string{day})
	const hint = "--max-calls 를 올려 다시 실행"
	// 공급자 시작 중 상한(지수 일봉 둘째 쪽).
	// 실패 문구에는 그때까지의 HTTP 시도 수가 붙음(review §25 r6 — 접미 단언): 상한 1 이면 첫 쪽 1 시도 뒤 둘째 쪽에서 멈춤.
	if rc, _, errOut := w.runCap(t, atKST(day, 15, 45), "1", "--market", "KR", "--date", day, "--stage", "fills"); rc != 1 || !strings.Contains(errOut, hint) || !strings.Contains(errOut, "(HTTP attempts 1)") {
		t.Errorf("시작 중 상한 rc %d err %q", rc, errOut)
	}
	if rc, _, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", "fills"); rc != 0 {
		t.Fatalf("체결 단계 rc %d %s", rc, errOut)
	}
	// 단계 중 상한(종목 목록부터).
	if rc, _, errOut := w.runCap(t, atKST(day, 20, 30), "3", "--market", "KR", "--date", day, "--stage", "signals"); rc != 1 || !strings.Contains(errOut, hint) || !strings.Contains(errOut, "(HTTP attempts 3)") {
		t.Errorf("단계 중 상한 rc %d err %q", rc, errOut)
	}
	w.f.fail = func(rw http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == "/api/v1/prices" {
			http.Error(rw, "busy", http.StatusServiceUnavailable)
			return true
		}
		return false
	}
	if rc, _, errOut := w.run(t, atKST(day, 20, 30), "--market", "KR", "--date", day, "--stage", "signals"); rc != 1 || strings.Contains(errOut, hint) {
		t.Errorf("5xx rc %d err %q — 상한이 아닌데 상한 문구", rc, errOut)
	}
	if _, err := os.Stat(filepath.Join(w.state, "days", "KR", day, stageSignals)); err == nil {
		t.Error("상한 · 5xx 인데 신호 단계를 씀")
	}
}

// TestRunKRSignalsFloorIs2000KST 는 실행 날짜 D 의 KR 신호 단계가 D 20:00 KST 가 지난 뒤에만 써짐을 경계 양쪽으로 고정함(결정 B).
func TestRunKRSignalsFloorIs2000KST(t *testing.T) {
	day := "2025-10-27"
	w := newRunWorld(t, []string{day})
	if rc, _, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", "fills"); rc != 0 {
		t.Fatalf("체결 단계 rc %d %s", rc, errOut)
	}
	sig := filepath.Join(w.state, "days", "KR", day, stageSignals)
	if rc, _, errOut := w.run(t, atKST(day, 20, 0), "--market", "KR", "--date", day, "--stage", "signals"); rc != 1 || !strings.Contains(errOut, "20:00") {
		t.Errorf("20:00:00 rc %d err %q, want 거부", rc, errOut)
	}
	if _, err := os.Stat(sig); err == nil {
		t.Fatal("20:00:00 에 신호 단계를 씀")
	}
	if rc, _, errOut := w.run(t, atKST(day, 20, 0).Add(time.Second), "--market", "KR", "--date", day, "--stage", "signals"); rc != 0 {
		t.Errorf("20:00:01 rc %d err %q, want 씀", rc, errOut)
	}
}

// TestSupplierFloorsHoldOnEveryPath 는 두 시각 하한(체결 = D 정규장 마지막 이름표 뒤, KR 신호 = D 20:00 KST 뒤)이
// D 단계 입력을 주는 유일한 자리(supply)에 있어 어느 명령 경로로도 안 빠짐을 고정함(결정 C):
// 하한 시각 정각은 거부 · 1초 뒤는 허용, 거부는 호출 전(서버 요청 0), 지난 날 메우기는 D 하한 대신 D 현지 자정만 봄.
func TestSupplierFloorsHoldOnEveryPath(t *testing.T) {
	day, past := "2025-10-27", "2025-10-24"
	w := newRunWorld(t, []string{day, past})
	a, _ := officialTestAdapter(t, w.f, 5000)
	var now time.Time
	rec := &sourceRecorder{now: func() time.Time { return now }}
	usDay := "2025-10-27"
	for _, c := range []struct {
		m     Market
		stage string
		floor time.Time
	}{
		{MarketKR, StageFills, atKST(day, 15, 31)},
		{MarketKR, stageSignals, atKST(day, 20, 0)},
		{MarketUS, StageFills, officialUS(usDay, 16, 0)},
		{MarketUS, stageSignals, officialUS(usDay, 16, 0)}, // US 신호는 체결 하한과 같음(이어 쓰기 경로도 체결 하한 아래로 못 감)
	} {
		now = c.floor.Add(time.Hour) // 공급자 시작(지수 · 달력)은 하한과 무관
		s, err := newOfficialSupplier(context.Background(), a, rec, c.m, w.state, day, verifiedMarket{})
		if err != nil {
			t.Fatal(err)
		}
		now = c.floor
		before := w.f.hitCount()
		if _, err := s.supply(NewLedger(), day, c.stage); err == nil || !strings.Contains(err.Error(), "not written") {
			t.Errorf("%s %s 하한 정각: err %v, want 거부", c.m, c.stage, err)
		}
		if n := w.f.hitCount() - before; n != 0 {
			t.Errorf("%s %s 하한 거부 전에 요청 %d 건", c.m, c.stage, n)
		}
		now = c.floor.Add(time.Second)
		if _, err := s.supply(NewLedger(), day, c.stage); err != nil {
			t.Errorf("%s %s 하한 1초 뒤: %v", c.m, c.stage, err)
		}
		// 지난 날(메우기)은 D 의 하한 대신 D 현지 자정만 봄: 정각 거부 · 1초 뒤 허용(그날 정규장 끝 · 20:00 은 이미 지남).
		start := atKST(day, 0, 0)
		if c.m == MarketUS {
			start = officialUS(day, 0, 0)
		}
		now = start
		if _, err := s.supply(NewLedger(), past, c.stage); err == nil || !strings.Contains(err.Error(), "run date has not started") {
			t.Errorf("%s %s 지난 날 D 자정: err %v, want 거부", c.m, c.stage, err)
		}
		now = start.Add(time.Second)
		if _, err := s.supply(NewLedger(), past, c.stage); err != nil {
			t.Errorf("%s %s 지난 날 D 자정 1초 뒤: %v", c.m, c.stage, err)
		}
	}
	// 명령 경로: KR 장 전 체결(08:00 — 차단 창 밖) · US 장 전 한 회차(08:00 ET) 둘 다 하한에 걸려 아무것도 안 씀.
	for _, c := range []struct {
		at   time.Time
		args []string
	}{
		{atKST(day, 8, 0), []string{"--market", "KR", "--date", day, "--stage", "fills"}},
		{officialUS(usDay, 8, 0), []string{"--market", "US", "--date", usDay}},
	} {
		if rc, _, errOut := w.run(t, c.at, c.args...); rc != 1 || !strings.Contains(errOut, "has not ended") {
			t.Errorf("%v: rc %d err %q", c.args, rc, errOut)
		}
	}
	if _, err := os.Stat(filepath.Join(w.state, "days")); err == nil {
		t.Error("하한 아래 실행이 상태를 씀")
	}
}

// discLanes 는 레인 끼움 여부만 답하는 시험 조립기임.
type discLanes struct{ a, b bool }

func (discLanes) Assemble(context.Context, *discSession, *StageInput) error { return nil }
func (d discLanes) Lanes() (bool, bool)                                     { return d.a, d.b }

// TestRunRefusesWithoutDisclosureAssembler 는 공시 조립이 그 시장에 필요한 레인(KR: A · B, US: A)을 다 끼우지 못하면
// run 이 클라이언트를 열기 전에 거부함을 고정함(결정 D). W1 기본(disclosureMissing)은 두 시장 다 거부, 레인 A 만 끼운 조립기(laneADisc)는 KR 만 거부.
// 생산 기본값(laneABDisc — A · B)의 KR 통과는 TestRunKRProductionAssemblerPassesGate(design D10 169).
func TestRunRefusesWithoutDisclosureAssembler(t *testing.T) {
	day := "2025-10-27"
	prod := runDeps.disc // newRunWorld 가 바꾸기 전의 생산 기본값
	w := newRunWorld(t, []string{day})
	kr := []string{"--market", "KR", "--date", day, "--stage", "fills"}
	us := []string{"--market", "US", "--date", day}
	krAt, usAt := atKST(day, 15, 45), atKST("2025-10-28", 7, 0)
	for _, c := range []struct {
		name string
		disc disclosureAssembler
		at   time.Time
		args []string
	}{
		{"W1 기본 KR", disclosureMissing{}, krAt, kr},
		{"W1 기본 US", disclosureMissing{}, usAt, us},
		{"레인 A 조립기(laneADisc) KR", laneADisc{}, krAt, kr},
		{"A 만 KR", discLanes{a: true}, krAt, kr},
		{"B 만 US", discLanes{b: true}, usAt, us},
	} {
		runDeps.disc = c.disc
		rc, _, errOut := w.run(t, c.at, c.args...)
		if rc != 1 || !strings.Contains(errOut, "공시 조립 미배선(W2 · W3)") || w.opened != 0 || w.f.hitCount() != 0 || w.discOpens != 0 {
			t.Errorf("%s: rc %d err %q opened %d hits %d disclosure opens %d", c.name, rc, errOut, w.opened, w.f.hitCount(), w.discOpens)
		}
	}
	// 대조: US 는 A 만으로 돌고, KR 은 A · B 둘 다면 돎.
	runDeps.disc = discLanes{a: true}
	if rc, _, errOut := w.run(t, usAt, us...); rc != 0 {
		t.Errorf("A 만 US rc %d err %q", rc, errOut)
	}
	runDeps.disc = discLanes{a: true, b: true}
	if rc, _, errOut := w.run(t, krAt, kr...); rc != 0 {
		t.Errorf("A · B KR rc %d err %q", rc, errOut)
	}
	// W2b: 생산 기본은 US 를 거부하지 않음 — 새 상태 디렉터리에서 거부 문구 없이 클라이언트를 엶(이 세계의 공시 응답으로 성공까지는 보지 않음).
	runDeps.disc = prod
	w.state, w.opened = filepath.Join(t.TempDir(), "state"), 0
	if _, _, errOut := w.run(t, usAt, us...); strings.Contains(errOut, "공시 조립 미배선") || w.opened == 0 {
		t.Errorf("production US refused or never opened the client: err %q opened %d", errOut, w.opened)
	}
}

// TestUniverseRecordsFetchTime 은 새로 짠 후보군에 실제 조회 시각(주입 시계, RFC3339 UTC)이 적히고, 같은 주 다음 날이 다시 쓴 기록은
// 원래 값을 그대로 가짐을 고정함(결정 E).
func TestUniverseRecordsFetchTime(t *testing.T) {
	d1, d2 := "2025-10-27", "2025-10-28"
	w := newRunWorld(t, []string{d1, d2})
	for _, d := range []string{d1, d2} {
		for _, st := range []struct {
			stage  string
			hh, mm int
		}{{StageFills, 15, 45}, {stageSignals, 20, 30}} {
			if rc, _, errOut := w.run(t, atKST(d, st.hh, st.mm), "--market", "KR", "--date", d, "--stage", st.stage); rc != 0 {
				t.Fatalf("%s %s rc %d %s", d, st.stage, rc, errOut)
			}
		}
	}
	want := atKST(d1, 20, 30).UTC().Format(time.RFC3339)
	for _, d := range []string{d1, d2} {
		if u := w.stageInput(t, MarketKR, d, stageSignals).Universe; u == nil || u.FetchedAt != want || u.Built != d1 {
			t.Errorf("%s 후보군 %+v, want fetched_at %s", d, u, want)
		}
	}
}

// TestReportCarriesUniverseBasisAndLateFetchCount 는 리포트가 후보군 기록이 있을 때만 사람 문장(design D10 68)을 그대로 싣고
// 「조회 시각이 단계 날짜보다 뒤인 단계」 수를 냄을 고정함(결정 F). D−1 신호를 D 08:00 KST(= D−1 23:00 UTC)에 메우면 그 후보군은
// 현지 날짜 D 에 받은 것 — 1건(UTC 날짜로 세면 0 이라 시장 시간대로 셈을 가름). 같은 주 D 신호는 그 기록을 다시 써도 조회 날짜 = 단계 날짜라 세지 않음.
func TestReportCarriesUniverseBasisAndLateFetchCount(t *testing.T) {
	const sentence = "순위 = 발행주식수 × 조회 시점 현재가, 시총 값은 D일 종가로 재계산"
	if universeBasis != sentence {
		t.Fatalf("universeBasis %q, want 사람 문장 %q", universeBasis, sentence)
	}
	d1, d2 := "2025-10-27", "2025-10-28"
	w := newRunWorld(t, []string{d1, d2})
	report := func() string {
		t.Helper()
		var out, errb bytes.Buffer
		if rc := cli([]string{"report", "--state", w.state, "--as-of", d2}, &out, &errb); rc != 0 {
			t.Fatalf("report rc %d err %q", rc, errb.String())
		}
		return out.String()
	}
	if rc, _, errOut := w.run(t, atKST(d1, 15, 45), "--market", "KR", "--date", d1, "--stage", "fills"); rc != 0 {
		t.Fatalf("d1 체결 rc %d %s", rc, errOut)
	}
	// d2 08:00(차단 창 밖): d1 신호를 메운 뒤 d2 체결은 하한(정규장 끝)에 걸려 rc 1.
	if rc, _, errOut := w.run(t, atKST(d2, 8, 0), "--market", "KR", "--date", d2, "--stage", "fills"); rc != 1 || !strings.Contains(errOut, "has not ended") {
		t.Fatalf("d2 아침 rc %d %s", rc, errOut)
	}
	if u := w.stageInput(t, MarketKR, d1, stageSignals).Universe; u == nil || u.FetchedAt != atKST(d2, 8, 0).UTC().Format(time.RFC3339) {
		t.Fatalf("메운 d1 후보군 %+v", u)
	}
	if rc, _, errOut := w.run(t, atKST(d2, 15, 45), "--market", "KR", "--date", d2, "--stage", "fills"); rc != 0 {
		t.Fatalf("d2 체결 rc %d %s", rc, errOut)
	}
	if rc, _, errOut := w.run(t, atKST(d2, 20, 30), "--market", "KR", "--date", d2, "--stage", "signals"); rc != 0 {
		t.Fatalf("d2 신호 rc %d %s", rc, errOut)
	}
	// US d1 한 회차는 d2 07:00 KST = d1 18:00 ET 에 받음 — US 현지 날짜로는 늦지 않음(KST 로 세면 2건).
	if rc, _, errOut := w.run(t, atKST(d2, 7, 0), "--market", "US", "--date", d1); rc != 0 {
		t.Fatalf("US d1 rc %d %s", rc, errOut)
	}
	got := report()
	if !strings.Contains(got, sentence) || !strings.Contains(got, "후보군 조회 시각이 단계 날짜보다 뒤인 단계 1건") {
		t.Errorf("리포트에 순위 근거 · 늦은 조회 줄이 없음:\n%s", got)
	}
	// 후보군 기록이 없으면 두 줄 다 없음.
	noUniverse := t.TempDir()
	runDays(t, noUniverse, krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}), 299, 301)
	var out, errb bytes.Buffer
	asOf := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}).sc.days[301]
	if rc := cli([]string{"report", "--state", noUniverse, "--as-of", asOf}, &out, &errb); rc != 0 {
		t.Fatalf("report rc %d err %q", rc, errb.String())
	}
	if s := out.String(); strings.Contains(s, sentence) || strings.Contains(s, "후보군 조회 시각") {
		t.Errorf("후보군 기록이 없는데 후보군 줄이 나옴:\n%s", s)
	}
}

// TestReportRefusesUnreadableUniverseFetchTime 은 조회 시각(fetched_at)을 못 읽는 후보군 기록이 있으면 리포트가 늦은 조회 수를
// 지어내지 않고 실패함을 고정함(fail-closed — run 이 쓴 기록에는 늘 값이 있으므로 빈 값은 상태 이상).
func TestReportRefusesUnreadableUniverseFetchTime(t *testing.T) {
	w := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"})
	root, d := t.TempDir(), w.sc.days
	sup := func(prev Ledger, day, stage string) (StageInput, error) {
		in, err := w.supplier(t)(prev, day, stage)
		if stage == stageSignals {
			in.Universe = &UniverseRecord{Status: universeStatusOK, Built: day, Basis: universeBasis}
		}
		return in, err
	}
	for _, st := range []string{StageFills, stageSignals} {
		if err := Run(root, MarketKR, d[299], st, d, sup); err != nil {
			t.Fatal(err)
		}
	}
	var out, errb bytes.Buffer
	if rc := cli([]string{"report", "--state", root, "--as-of", d[299]}, &out, &errb); rc != 1 || !strings.Contains(errb.String(), "universe fetched_at") {
		t.Errorf("report rc %d err %q, want 조회 시각 해석 실패", rc, errb.String())
	}
}

// TestRunRefusesRewriteBeforeOpening 은 이미 쓴 단계(또는 그 뒤 단계가 쓰인 날)를 다시 쓰려는 run 이 클라이언트를 열기 전 ·
// HTTP 시도 0 으로 거부됨을 고정함(결정 G).
func TestRunRefusesRewriteBeforeOpening(t *testing.T) {
	d1, d2 := "2025-10-27", "2025-10-28"
	w := newRunWorld(t, []string{d1, d2})
	// 그날 체결 없는 KR 신호(상태 없음 · 앞 날만 있음)도 열기 전에 거부.
	signalsFirst := func(name, day string) {
		t.Helper()
		opened, hits := w.opened, w.f.hitCount()
		rc, _, errOut := w.run(t, atKST(day, 20, 30), "--market", "KR", "--date", day, "--stage", "signals")
		if rc != 1 || !strings.Contains(errOut, "needs that day's fills") || w.opened != opened || w.f.hitCount() != hits {
			t.Errorf("%s: rc %d err %q opened +%d hits +%d", name, rc, errOut, w.opened-opened, w.f.hitCount()-hits)
		}
	}
	signalsFirst("상태 없음", d1)
	for _, c := range []struct {
		at   time.Time
		args []string
	}{
		{atKST(d1, 15, 45), []string{"--market", "KR", "--date", d1, "--stage", "fills"}},
		{atKST(d1, 20, 30), []string{"--market", "KR", "--date", d1, "--stage", "signals"}},
		{atKST(d2, 15, 45), []string{"--market", "KR", "--date", d2, "--stage", "fills"}},
		{atKST("2025-10-28", 7, 0), []string{"--market", "US", "--date", d1}},
	} {
		if rc, _, errOut := w.run(t, c.at, c.args...); rc != 0 {
			t.Fatalf("%v rc %d %s", c.args, rc, errOut)
		}
	}
	for _, c := range []struct {
		at   time.Time
		args []string
	}{
		{atKST(d2, 20, 30), []string{"--market", "KR", "--date", d1, "--stage", "fills"}},   // 이미 씀
		{atKST(d2, 20, 30), []string{"--market", "KR", "--date", d1, "--stage", "signals"}}, // 이미 씀
		{atKST(d2, 16, 0), []string{"--market", "KR", "--date", d2, "--stage", "fills"}},    // 이미 씀
		{atKST("2025-10-28", 7, 0), []string{"--market", "US", "--date", d1}},               // 두 단계 다 씀
	} {
		opened, hits := w.opened, w.f.hitCount()
		rc, out, errOut := w.run(t, c.at, c.args...)
		if rc != 1 || !strings.Contains(errOut, "already written") || w.opened != opened || w.f.hitCount() != hits {
			t.Errorf("%v: rc %d out %q err %q opened +%d hits +%d", c.args, rc, out, errOut, w.opened-opened, w.f.hitCount()-hits)
		}
	}
	// 대조: 거부가 모든 실행을 막는 것이 아님 — 다음 단계는 씀.
	if rc, _, errOut := w.run(t, atKST(d2, 20, 30), "--market", "KR", "--date", d2, "--stage", "signals"); rc != 0 {
		t.Errorf("d2 신호 rc %d %s", rc, errOut)
	}
	// 같은 날 신호가 마지막인데 같은 날 신호 재실행.
	opened, hits := w.opened, w.f.hitCount()
	if rc, _, errOut := w.run(t, atKST(d2, 21, 0), "--market", "KR", "--date", d2, "--stage", "signals"); rc != 1 || !strings.Contains(errOut, "already written") || w.opened != opened || w.f.hitCount() != hits {
		t.Errorf("d2 신호 재실행 rc %d err %q opened +%d hits +%d", rc, errOut, w.opened-opened, w.f.hitCount()-hits)
	}
	signalsFirst("앞 날만 있음", "2025-10-29")
}
