package main

// run_disclosure_test.go 는 run 의 공시 배선(design D12 추가)을 고정함: 공시 인자(캐시 · 시장별 상한) 검사와 거부가 클라이언트를 열기 전 ·
// D2 비밀 파일 자리 · 레인 A 조립을 끼운 KR 신호 단계 끝까지(inputs.json 기록 · 출처 · verify) · 공시 상한 · 일시 실패는 단계를 쓰지 않고
// 다시 돌리면 캐시 덕에 이어 받음. 실호출 0 — 공식 API 는 로컬 fixture, 공시는 discMem.

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// laneAOn 은 레인 A 조립기를 그대로 쓰되 Lanes 만 켠 시험 조립기임(생산 Lanes 는 W2b · W3 전까지 false · false).
type laneAOn struct{ laneADisc }

func (laneAOn) Lanes() (bool, bool) { return true, true }

// TestRunDisclosureArgs 는 공시 인자 검사가 사용법 오류(rc 2)이고 어떤 클라이언트 · 공시 세션도 열기 전임을 고정함.
func TestRunDisclosureArgs(t *testing.T) {
	if _, ok := runDeps.disc.(laneADisc); !ok {
		t.Fatalf("production assembler %T, want laneADisc (W2a)", runDeps.disc)
	}
	// W2b: 생산 조립기는 레인 A 만 끼움(US 실행 가능, KR 은 레인 B — W3 — 전까지 거부).
	if a, b := runDeps.disc.Lanes(); !a || b {
		t.Fatalf("production lanes A %t B %t, want A only (W2b)", a, b)
	}
	day := "2025-10-27"
	w := newRunWorld(t, []string{day})
	base := []string{"run", "--config-dir", w.configDir, "--state", w.state, "--max-calls", "50", "--date", day}
	// KR 행은 신호 회차(체결 회차는 공시 인자를 받지 않음 — D10 71, TestRunKRFillsRejectsDisclosureArgs).
	kr := append(append([]string{}, base...), "--market", "KR", "--stage", "signals")
	us := append(append([]string{}, base...), "--market", "US")
	for _, c := range []struct {
		name string
		args []string
		msg  string
	}{
		{"cache missing", append(append([]string{}, kr...), "--max-dart-calls", "10"), "--disclosure-cache 필수"},
		{"KR cap missing", append(append([]string{}, kr...), "--disclosure-cache", w.discCache), "--max-dart-calls 는 양의 정수"},
		{"KR cap zero", append(append([]string{}, kr...), "--disclosure-cache", w.discCache, "--max-dart-calls", "0"), "--max-dart-calls 는 양의 정수"},
		{"KR cap above daily limit", append(append([]string{}, kr...), "--disclosure-cache", w.discCache, "--max-dart-calls", "2001"), "--max-dart-calls 는 양의 정수"},
		{"KR given edgar cap", append(append([]string{}, kr...), "--disclosure-cache", w.discCache, "--max-dart-calls", "10", "--max-edgar-calls", "10"), "--max-edgar-calls 를 받지 않음"},
		{"US cap missing", append(append([]string{}, us...), "--disclosure-cache", w.discCache), "--max-edgar-calls 는 양의 정수"},
		{"US given dart cap", append(append([]string{}, us...), "--disclosure-cache", w.discCache, "--max-edgar-calls", "10", "--max-dart-calls", "10"), "--max-dart-calls 를 받지 않음"},
		{"cache is state", append(append([]string{}, kr...), "--disclosure-cache", w.state, "--max-dart-calls", "10"), "상태 디렉터리 밖"},
		{"cache inside state", append(append([]string{}, kr...), "--disclosure-cache", filepath.Join(w.state, "c"), "--max-dart-calls", "10"), "상태 디렉터리 밖"},
	} {
		var out, errb bytes.Buffer
		if rc := cli(c.args, &out, &errb); rc != 2 || !strings.Contains(errb.String(), c.msg) || w.opened != 0 || w.discOpens != 0 || w.f.hitCount() != 0 {
			t.Errorf("%s: rc %d err %q opened %d/%d hits %d", c.name, rc, errb.String(), w.opened, w.discOpens, w.f.hitCount())
		}
	}
	// 대조: 공시 인자가 맞으면 돎(상태 디렉터리의 형제 경로는 밖임 — 접두어만 같은 경로를 안으로 보지 않음). KR 체결 회차는 세션을 열지 않음.
	w.discCache = w.state + "-cache"
	if rc, _, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", "fills"); rc != 0 || w.discOpens != 0 {
		t.Errorf("KR fills rc %d err %q disclosure opens %d, want 0 opens", rc, errOut, w.discOpens)
	}
	if rc, _, errOut := w.run(t, atKST(day, 20, 30), "--market", "KR", "--date", day, "--stage", "signals"); rc != 0 || w.discOpens != 1 {
		t.Errorf("valid args rc %d err %q disclosure opens %d", rc, errOut, w.discOpens)
	}
	// 대조: 일일 상한(2,000)은 OpenDART 만임 — US 는 그보다 큰 EDGAR 상한도 사용법 오류가 아님(시장 조건만 따로 못 박는 행).
	if rc, _, errOut := w.run(t, atKST(day, 15, 45), "--market", "US", "--date", day, "--max-edgar-calls", "2001"); rc == 2 || w.discOpens != 2 {
		t.Errorf("US cap 2001: rc %d err %q disclosure opens %d, want past the usage checks", rc, errOut, w.discOpens)
	}
}

// TestRunDisclosureSecretsAtD2Paths 는 생산 공시 세션 열기가 D2 자리(~/.config/tossos-a233/)의 그 시장 비밀 하나만 읽음을 고정함:
// KR 은 OpenDART 키(연락처 파일이 깨져 있어도 읽지 않음), US 는 EDGAR 연락처. 오류 문구에 비밀 내용이 없음. 요청은 0(열기만).
func TestRunDisclosureSecretsAtD2Paths(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".config", "tossos-a233")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	now := func() time.Time { return discTestAt }
	if _, err := openDiscSessionD2(MarketKR, t.TempDir(), 5, now); err == nil {
		t.Fatal("KR opened without a key file")
	}
	if err := os.WriteFile(filepath.Join(dir, "opendart.key"), []byte(fakeDartKey+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "edgar-contact"), []byte(fakeEdgarContact+"\n"), 0o644); err != nil { // 권한 644 — 읽으면 거절됨
		t.Fatal(err)
	}
	s, err := openDiscSessionD2(MarketKR, t.TempDir(), 5, now)
	if err != nil {
		t.Fatalf("KR open: %v", err)
	}
	if s.c.dartKey != fakeDartKey || s.c.edgarUA != "" || s.c.dart.maxCalls != 5 || s.c.edgar.stopped == "" {
		t.Errorf("KR session: key set %v, contact read %v, dart cap %d, edgar latched %q", s.c.dartKey == fakeDartKey, s.c.edgarUA != "", s.c.dart.maxCalls, s.c.edgar.stopped)
	}
	_, err = openDiscSessionD2(MarketUS, t.TempDir(), 5, now)
	if err == nil || !strings.Contains(err.Error(), "edgar-contact") || !strings.Contains(err.Error(), "permission") {
		t.Errorf("US with a 644 contact file: err %v", err)
	}
	discAssertClean(t, "US open error", err)
	if err := os.Chmod(filepath.Join(dir, "edgar-contact"), 0o600); err != nil {
		t.Fatal(err)
	}
	if s, err := openDiscSessionD2(MarketUS, t.TempDir(), 7, now); err != nil || s.c.edgarUA != fakeEdgarContact || s.c.dartKey != "" || s.c.edgar.maxCalls != 7 || s.c.dart.stopped == "" {
		t.Errorf("US session err %v", err)
	}
}

// laneARunWorld 는 KR 신호 단계를 레인 A 조립기로 끝까지 돌릴 세계임: 단계 날짜 2026-11-16, 후보 000010(가격 통과 — 법인 00126380 삼성 표본) ·
// 000030(가격 탈락 no_entry_setup — 법인 00688996). corpCode 는 **합성**(종목코드 → 표본 법인코드 둘).
func laneARunWorld(t *testing.T) (*runWorld, string, dartDocs) {
	t.Helper()
	all := daysEnding(t, "2026-11-16", 260)
	day := all[len(all)-1]
	w := newRunWorld(t, []string{day})
	runDeps.disc = laneAOn{}
	noDip := laneAPullback(260)
	noDip[259] = dspec{"1262", "1272", "1251", "1270", "1000"}
	w.f.series[officialIndexKey("KOSPI", "1d")] = runSeries(t, "", dailyAsBars(dailyFor(t, MarketKR, all, risingIndex(260))))
	w.f.series[officialStockKey("000010", "1d")] = runSeries(t, "KRW", dailyAsBars(dailyFor(t, MarketKR, all, laneAPullback(260))))
	w.f.series[officialStockKey("000030", "1d")] = runSeries(t, "KRW", dailyAsBars(dailyFor(t, MarketKR, all, noDip)))
	docs := samsungDocs(t)
	docs.docs["corpcode"] = dartTestZip(t, "CORPCODE.xml", `<result><list><corp_code>00126380</corp_code><stock_code>000010</stock_code></list>`+
		`<list><corp_code>00688996</corp_code><stock_code>000030</stock_code></list></result>`)
	docs.docs["company 00126380"] = bytes.ReplaceAll(docs.docs["company 00126380"], []byte(`"stock_code":"005930"`), []byte(`"stock_code":"000010"`))
	w.disc.resp = docs.resp
	return w, day, docs
}

// TestRunKRLaneAEndToEnd 는 레인 A 조립기를 끼운 KR 신호 단계를 run 으로 끝까지 돌려 고정함: 가격 탈락 종목 공시 호출 0, 통과 종목의 채점 기록 ·
// 후보 공시 필드 · 문서 출처가 inputs.json 에 실림, 신호 사유는 판정 함수 그대로, verify rc 0.
func TestRunKRLaneAEndToEnd(t *testing.T) {
	w, day, _ := laneARunWorld(t)
	if rc, _, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", "fills"); rc != 0 {
		t.Fatalf("fills rc %d %s", rc, errOut)
	}
	if w.disc.total() != 0 {
		t.Errorf("fills stage made %d disclosure calls", w.disc.total())
	}
	rc, out, errOut := w.run(t, atKST(day, 20, 30), "--market", "KR", "--date", day, "--stage", "signals")
	if rc != 0 {
		t.Fatalf("signals rc %d %s", rc, errOut)
	}
	if !strings.Contains(out, "run: 공시 HTTP 시도 10 / 상한 2000\n") {
		t.Errorf("stdout %q, want the disclosure attempt line", out)
	}
	if n := w.disc.calls("corp_code=00688996"); n != 0 {
		t.Errorf("price-screened 000030 got %d disclosure calls", n)
	}
	in := w.stageInput(t, MarketKR, day, stageSignals)
	s := scoreOf(t, in, "000010")
	if s.Latest != "2026 Q3" || len(s.Missing) != 0 || len(in.LaneAScores) != 1 {
		t.Errorf("lane A scores %+v", in.LaneAScores)
	}
	c := candOf(t, in, "000010")
	if c.Sector == nil || c.Item2 == nil || c.Item3 == nil || c.Item4 == nil || c.Item6 == nil || c.MarketCap == nil {
		t.Fatalf("candidate 000010 %+v", c)
	}
	// 점수 값(W2a 생존 변이 a13): 삼성 표본 · D 종가 1270 → 항목 2 = 0 · 3 = 1 · 4 = 2 · 6 = 2(손 유도는 TestAssembleLaneAKRScoreValuesTrackObservedPrice), 소계 5.
	if *c.Item2 != 0 || *c.Item3 != 1 || *c.Item4 != 2 || *c.Item6 != 2 || s.Score == nil || s.Score.Subtotal == nil || *s.Score.Subtotal != 5 {
		t.Errorf("candidate 000010 points %d %d %d %d", *c.Item2, *c.Item3, *c.Item4, *c.Item6)
	}
	disc := 0
	for _, src := range in.Sources {
		if strings.HasPrefix(src.Endpoint, "opendart_") {
			disc++
		}
	}
	if disc != 10 {
		t.Errorf("disclosure sources %d, want 10: %+v", disc, in.Sources)
	}
	var sigs []CandidateSignal
	raw, err := os.ReadFile(stagePath(w.state, MarketKR, day, stageSignals, "signals.json"))
	if err != nil || json.Unmarshal(raw, &sigs) != nil {
		t.Fatal(err)
	}
	if s := sigOf(t, sigs, "000030"); s.Reason != "no_entry_setup" {
		t.Errorf("screened candidate reason %q, want the price reason no_entry_setup", s.Reason)
	}
	// 소계 5 + 항목 7(가격 표본 laneAPullback — 2) = 7 < 8 → total_below_8(판정 함수 그대로).
	if s := sigOf(t, sigs, "000010"); s.Reason != "total_below_8" || s.Total == nil || *s.Total != 7 || s.Item7 == nil || *s.Item7 != 2 {
		t.Errorf("assembled candidate signal %+v", s)
	}
	var vout, verr bytes.Buffer
	if rc := cli([]string{"verify", "--state", w.state}, &vout, &verr); rc != 0 {
		t.Errorf("verify rc %d %s", rc, verr.String())
	}
	rep, err := Report(w.state, day)
	if err != nil {
		t.Fatal(err)
	}
	if want := "- 레인 A 공시 채점(가격 통과 후보, 종목 · 일 건수): KR 평가 1 · 결측 0 · US " + reportNoRecord + "\n"; !strings.Contains(rep, want) {
		t.Errorf("report lacks %q", want)
	}
	if strings.Contains(string(raw)+jsonOf(t, in), fakeDartKey) {
		t.Error("key leaked into the state")
	}
}

// TestRunDisclosureCapAndTransientResume 는 공시 상한 · 일시 실패가 그 단계를 쓰지 않고(rc 1, 상한이면 --max-dart-calls 를 올리라는 문구 ·
// 공식 · 공시 시도 수), 다시 돌리면 이미 받은 문서를 다시 부르지 않고 이어 받음을 고정함.
func TestRunDisclosureCapAndTransientResume(t *testing.T) {
	w, day, docs := laneARunWorld(t)
	if rc, _, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", "fills"); rc != 0 {
		t.Fatalf("fills rc %d %s", rc, errOut)
	}
	sig := filepath.Join(w.state, "days", "KR", day, stageSignals)
	const hint = "--max-dart-calls 를 올려 다시 실행"
	w.discCap = "4"
	rc, _, errOut := w.run(t, atKST(day, 20, 30), "--market", "KR", "--date", day, "--stage", "signals")
	if rc != 1 || !strings.Contains(errOut, hint) || !strings.Contains(errOut, "(disclosure HTTP attempts 4)") || !strings.Contains(errOut, "(HTTP attempts ") {
		t.Errorf("cap rc %d err %q", rc, errOut)
	}
	if _, err := os.Stat(sig); err == nil {
		t.Fatal("signals stage written although the disclosure cap was hit")
	}
	discAssertClean(t, "cap error", errOut)
	// 일시 실패(5xx): 단계 없음, 상한 문구 없음.
	w.discCap = "2000"
	docs.status["fnltt 00126380 2025 11014"] = 503
	if rc, _, errOut := w.run(t, atKST(day, 20, 30), "--market", "KR", "--date", day, "--stage", "signals"); rc != 1 || strings.Contains(errOut, hint) {
		t.Errorf("5xx rc %d err %q", rc, errOut)
	}
	if _, err := os.Stat(sig); err == nil {
		t.Fatal("signals stage written although a disclosure 5xx happened")
	}
	before := w.disc.total()
	delete(docs.status, "fnltt 00126380 2025 11014")
	if rc, _, errOut := w.run(t, atKST(day, 20, 30), "--market", "KR", "--date", day, "--stage", "signals"); rc != 0 {
		t.Fatalf("resume rc %d %s", rc, errOut)
	}
	// 재개 실행은 날마다 키 문서(corpCode — 같은 날이라 캐시)와 고정 문서를 다시 부르지 않음: 남은 것은 5xx 였던 2025 3분기 하나 + 그 뒤 문서들.
	w.disc.mu.Lock()
	seen := append([]string(nil), w.disc.seen...)
	w.disc.mu.Unlock()
	counts := map[string]int{}
	for _, s := range seen {
		counts[s]++
	}
	for s, n := range counts {
		if n > 1 && !strings.Contains(s, "bsns_year=2025&corp_code=00126380&fs_div=CFS&reprt_code=11014") {
			t.Errorf("document requested %d times across runs (cache should stop repeats): %s", n, s)
		}
	}
	if resumed := w.disc.total() - before; resumed == 0 || resumed >= 10 {
		t.Errorf("resume made %d calls, want fewer than a cold run's 10 and more than 0", resumed)
	}
	in := w.stageInput(t, MarketKR, day, stageSignals)
	if s := scoreOf(t, in, "000010"); len(s.Missing) != 0 || s.Latest != "2026 Q3" {
		t.Errorf("resumed score %+v", s)
	}
}

// TestRunSkipsDisclosureWhenOfficialAlreadyFailed 는 공식 API 가 이미 그 단계를 못 쓰게 된 실행(호출 상한)에서 공시 호출이 0 임을 고정함 —
// supply 가 그 단계를 버리므로 공시 호출은 쓸모없이 일일 예산만 씀. 상한을 1 부터 올려 성공 직전까지 모든 실패 실행을 봄.
func TestRunSkipsDisclosureWhenOfficialAlreadyFailed(t *testing.T) {
	w, day, _ := laneARunWorld(t)
	if rc, _, errOut := w.run(t, atKST(day, 15, 45), "--market", "KR", "--date", day, "--stage", "fills"); rc != 0 {
		t.Fatalf("fills rc %d %s", rc, errOut)
	}
	failedRuns := 0
	for k := 1; ; k++ {
		rc, _, errOut := w.runCap(t, atKST(day, 20, 30), strconv.Itoa(k), "--market", "KR", "--date", day, "--stage", "signals")
		if rc == 0 {
			break
		}
		if k > 100 {
			t.Fatalf("no success up to cap %d: %s", k, errOut)
		}
		if !strings.Contains(errOut, "--max-calls 를 올려 다시 실행") {
			t.Fatalf("cap %d: rc %d err %q, want the official cap failure", k, rc, errOut)
		}
		if n := w.disc.total(); n != 0 {
			t.Fatalf("cap %d: %d disclosure calls although the official API had already failed", k, n)
		}
		failedRuns++
	}
	if failedRuns < 2 || w.disc.total() == 0 {
		t.Errorf("failed runs %d, disclosure calls on success %d — the probe did not reach the assembler", failedRuns, w.disc.total())
	}
}
