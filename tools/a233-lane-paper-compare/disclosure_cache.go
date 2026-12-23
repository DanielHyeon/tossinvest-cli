package main

// disclosure_cache.go 는 run 한 번의 공시 세션(읽기 클라이언트 + 문서 캐시)임(design D12 추가 「문서 캐시」 · 「공시 호출 상한도 인자」, D10 50).
// 무엇을 하나: 문서 하나를 (출처 · 문서 종류 · 법인/CIK · 회계연도 · 보고서 코드) 키로 캐시에서 찾고, 없으면 기존 읽기 함수(opendart.go · edgar.go)로
// 받아 본문 바이트 · SHA-256 · 조회 시각을 둠. 판정용 값은 언제나 캐시한 바이트를 기존 해석기로 다시 풀어 얻음(캐시 적중 · 새로 받음이 같은 길).
// 받은 문서(캐시에서 읽은 것 포함)는 원래 해시 · 조회 시각으로 출처 기록에 실음 — verify 는 inputs.json 만 읽고 캐시를 읽지 않음.
// 날마다 바뀌는 문서(corpCode · 티커 표 · submissions · companyfacts · 정기보고서 · 배당 — 뒤 둘은 D10 72)와 OpenDART 「없음」(013)은 단계 날짜를 키에 넣어 그날만 기억함.
// 기업개황은 고정 이름에 수집 뒤 30일 만료(D10 71), Form 4 원문은 접수번호 이름에 만료 없음(제출 뒤 바뀌지 않음 — 정정은 4/A 로 따로 옴).
// 일시 실패(상한 · 걸쇠 · 429 · 5xx · 전송)는 캐시하지 않음 — 다시 돌리면 받을 수 있는 것을 굳히지 않게.
// 비밀: 파일 이름은 키 조각(검사한 모양)만, 내용은 본문 · 해시 · 시각만 — URL · 질의 · 키 · 연락처를 싣지 않음. 본문에 키 · 연락처가 섞였으면 쓰지 않음.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// 문서 종류(캐시 이름의 둘째 조각). 밑줄이 없어야 함 — 이름 조각을 밑줄로 잇기 때문.
const (
	discDocCorpCode     = "corpcode"
	discDocCompany      = "company"
	discDocFnltt        = "fnltt"
	discDocAlot         = "alot"
	discDocTickers      = "tickers"
	discDocSubmissions  = "submissions"
	discDocCompanyFacts = "companyfacts"
	discDocForm4        = "form4"
	discDocShares       = "shares" // 주식 총수(사업보고서) — 레인 B 적정가 주식수(D10 43)
	discDocCBList       = "cblist" // 주요사항보고 목록 한 쪽 — 레인 B 전환사채 발행결정이 있는 종목 찾기, 쪽마다 문서 하나
	discDocCvbd         = "cvbd"   // 전환사채권 발행결정 상세(회사 하나 · 12개월) — 논리 손절 ② 의 권면총액(D10 82)
	discDocAudit        = "audit"  // 사업보고서 감사의견(회계감사인 명칭 및 감사의견) — 논리 손절 ③ LS1(D10 84 사람 회신 3)
)

// discCompanyTTL 은 기업개황 캐시 만료임(사람 결정 D10 71 — 수집 시각 fetched_at 기준 30일). 정기보고서 · 배당은 단계 날짜 이름(D10 72)이라 만료가 따로 없음.
const discCompanyTTL = 30 * 24 * time.Hour

// discNotJSONBackoff 는 200 비 JSON 본문의 재시도 간격임(총괄 기본값 — 사람은 「3회 · 지수 백오프」만 정함, D10 71). 길이 = 재시도 횟수(최대 4 시도).
var discNotJSONBackoff = []time.Duration{1 * time.Second, 2 * time.Second, 4 * time.Second}

// discWaitCtx 는 재시도 대기의 기본 구현임 — ctx 가 취소되면 기다리지 않고 ctx 오류를 돌려줌.
func discWaitCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// discKeyPart 는 캐시 이름 조각 하나의 모양임(법인코드 · 연도 · 보고서 코드 · CIK · 접수번호). 경로 구분자 · 점 · 밑줄이 들어갈 수 없음.
var discKeyPart = regexp.MustCompile(`^[A-Za-z0-9-]+$`)

// discDoc 은 캐시 키 하나임. daily 면 단계 날짜를 키에 넣음(날마다 바뀌는 문서).
type discDoc struct {
	group string // discGroupDART · discGroupEDGAR
	kind  string
	parts []string
	daily bool
}

func (d discDoc) base() (string, error) {
	for _, p := range append([]string{d.group, d.kind}, d.parts...) {
		if !discKeyPart.MatchString(p) {
			return "", fmt.Errorf("a233: disclosure cache key part shape (%s %s)", d.group, d.kind)
		}
	}
	return strings.Join(append([]string{d.group, d.kind}, d.parts...), "_"), nil
}

// discCacheEntry 는 캐시 파일 하나(JSON)임. Body 는 받은 본문 바이트 그대로(base64), SHA256 은 Body 의 해시.
// NoData 는 OpenDART 013(그 요청의 데이터 없음) — 단계 날짜 이름에만 둠.
type discCacheEntry struct {
	Name      string `json:"name"`
	SHA256    string `json:"sha256"`
	FetchedAt string `json:"fetched_at"`
	NoData    bool   `json:"no_data,omitempty"`
	Body      []byte `json:"body"`
}

// discTap 은 공시 클라이언트의 전송을 감싸 마지막 200 응답 본문 바이트를 붙잡음 — 기존 읽기 함수를 고치지 않고 받은 바이트를 캐시하려고 둠.
// 본문은 클라이언트 상한(discMaxBody)보다 한 바이트 더까지만 읽어 넘김(상한 판정은 클라이언트가 그대로 함).
type discTap struct {
	base  http.RoundTripper
	body  []byte
	meter discMeter // 응답 코드별 수 · 전송 오류 수(disclosure_meter.go — 세기만 함)
}

func (t *discTap) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
	t.meter.note(resp, err) // 본문 읽기 앞에서 셈 — 본문 읽기가 실패한 200 도 서버가 200 으로 답한 요청임
	if err != nil || resp.StatusCode != http.StatusOK {
		return resp, err
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, discMaxBody+1))
	resp.Body.Close()
	if err != nil {
		return nil, err // 클라이언트가 사유(전송 · 시간 초과)로만 바꿈 — 원 오류 문구를 싣지 않음
	}
	t.body = b
	resp.Body = io.NopCloser(bytes.NewReader(b))
	return resp, nil
}

// discSession 은 run 한 번(시장 하나)의 공시 세션임. 단일 고루틴(discClient 와 같음).
type discSession struct {
	c       *discClient
	tap     *discTap
	dir     string
	now     func() time.Time
	secrets []string       // 캐시에 쓰면 안 되는 값(OpenDART 키 · EDGAR 연락처, 빈 값 제외)
	sources []SourceRecord // 아직 단계 입력에 싣지 않은 출처 기록
	// wait 는 비 JSON 재시도 대기임(시험은 기록만 하는 가짜로 바꿈 — 실제로 자지 않음).
	wait func(ctx context.Context, d time.Duration) error
	// future 는 단계 날짜 뒤 거래일(공식 달력 nextBusinessDay 사슬, 최대 usFutureDays 개)을 돌려줌 — run 이 공급자의 것을 끼움.
	// nil 이면 미래 거래일 미확인(US 실적 구간 nil).
	future func(day string) ([]string, error)
	// backfill · held 는 공급자가 신호 단계마다 정하는 그 단계의 모드임(D10 72 — 판정 자리는 공급자 한 곳, supply_official.go signals).
	// backfill 이면 캐시만 읽고 없으면 받지 않음(메우기 · 공시 실호출 0). held 는 갱신 순서의 앞자리(직전 원장의 그 시장 보유 · 대기 종목).
	backfill bool
	held     []string
	// heldB 는 직전 원장의 그 시장 레인 B 계좌(B · B-noavg) 열린 포지션 종목임(사람 결정 D10 75 — 가격 선판정과 무관하게 공시를 받는 「보유 종목」).
	heldB []string
	// heldA 는 직전 원장의 그 시장 계좌 A 열린 포지션 종목임(L1 — 가격 선판정 · 후보군과 무관하게 논리 손절 문서를 받는 「보유 종목」, D10 113 (a)).
	heldA []string
	// market 은 세션의 시장임 — 메우기의 기업개황 수집일을 그 시장 현지 날짜로 바꿀 때 씀(단계 날짜가 곧 현지 날짜).
	market Market
}

// openDiscSession 은 시장 m 의 공시 세션을 엶. 그 시장이 쓰지 않는 출처는 걸쇠를 걸어 둠(KR 실행은 EDGAR, US 실행은 OpenDART 를 부르지 않음).
// rt 가 nil 이면 기본 전송. 캐시 디렉터리는 0700 으로 만들고 심링크 · 일반 파일이면 거절함.
func openDiscSession(m Market, cacheDir string, maxCalls int, dartKey, edgarContact string, rt http.RoundTripper, now func() time.Time) (*discSession, error) {
	if rt == nil {
		rt = http.DefaultTransport
	}
	tap := &discTap{base: rt}
	dartCap, edgarCap := 1, 1
	switch m {
	case MarketKR:
		dartCap = maxCalls
	case MarketUS:
		edgarCap = maxCalls
	default:
		return nil, fmt.Errorf("a233: disclosure session market %q", m)
	}
	c, err := newDiscClient(dartKey, edgarContact, dartCap, edgarCap, tap)
	if err != nil {
		return nil, err
	}
	if m == MarketKR {
		c.edgar.stopped = "not_used_for_kr"
	} else {
		c.dart.stopped = "not_used_for_us"
	}
	if err := os.MkdirAll(cacheDir, 0o700); err != nil {
		return nil, fmt.Errorf("a233: disclosure cache %s: not creatable", cacheDir)
	}
	if fi, err := os.Lstat(cacheDir); err != nil || !fi.IsDir() {
		return nil, fmt.Errorf("a233: disclosure cache %s is not a plain directory", cacheDir)
	}
	s := &discSession{c: c, tap: tap, dir: cacheDir, now: now, wait: discWaitCtx, market: m}
	for _, v := range []string{dartKey, edgarContact} {
		if v != "" {
			s.secrets = append(s.secrets, v)
		}
	}
	return s, nil
}

// openCacheOnlySession 은 캐시만 읽는 공시 세션을 엶(KR 체결 회차가 지난 신호 단계를 메울 때 — D10 72 「메우기는 실호출 0」).
// 키 · 연락처를 읽지 않음(빈 값으로 클라이언트를 만들고 두 출처에 걸쇠를 걸어 둠 — 요청이 나갈 자리가 없음), 디렉터리를 만들지 않음.
// cacheDir 가 빈 값이면 아무 파일도 읽지 않음(load 가 빈 디렉터리를 없는 것으로 봄 — 현재 디렉터리로 풀리지 않게).
// 메우기 모드로 엶 — 캐시에 없는 문서는 <문서>_backfill_no_original. 공급자가 신호 단계마다 backfill 을 다시 정하지만 KR 체결 회차가 쓰는 신호 단계는
// 언제나 실행 날짜 앞(메우기)이고, 혹 아니어도 걸쇠(cache_only)가 요청을 막아 단계 미기록(fail-closed)으로 끝남.
func openCacheOnlySession(m Market, cacheDir string, now func() time.Time) (*discSession, error) {
	if m != MarketKR && m != MarketUS {
		return nil, fmt.Errorf("a233: disclosure session market %q", m)
	}
	if cacheDir != "" {
		if fi, err := os.Lstat(cacheDir); err != nil || !fi.IsDir() {
			return nil, fmt.Errorf("a233: disclosure cache %s is not a plain directory", cacheDir)
		}
	}
	tap := &discTap{base: discNoTransport{}}
	c, err := newDiscClient("", "", 1, 1, tap)
	if err != nil {
		return nil, err // 방어용, 도달 경로 없음 — 상한 1 · 1 은 늘 받아들여짐
	}
	c.dart.stopped, c.edgar.stopped = "cache_only", "cache_only"
	return &discSession{c: c, tap: tap, dir: cacheDir, now: now, wait: discWaitCtx, backfill: true, market: m}, nil
}

// discNoTransport 는 캐시 전용 세션의 전송임 — 걸쇠가 요청을 먼저 막으므로 불리지 않음(방어용, 도달 경로 없음 — 불리면 전송 실패로 답함).
type discNoTransport struct{}

func (discNoTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("a233: cache-only disclosure session has no transport")
}

// group 은 그 시장 출처의 상태임(호출 수 · 상한).
func (s *discSession) group(m Market) *discGroup {
	if m == MarketKR {
		return &s.c.dart
	}
	return &s.c.edgar
}

// take 는 쌓인 출처 기록을 넘기고 비움(단계마다 한 번).
func (s *discSession) take() []SourceRecord {
	out := s.sources
	s.sources = nil
	return out
}

func (s *discSession) path(name string) string { return filepath.Join(s.dir, name+".json") }

// discCacheMaxFile 은 캐시 파일 하나의 읽기 상한임 — 본문은 JSON 안에서 base64(4/3 배)라 본문 상한의 두 배면 넉넉함.
const discCacheMaxFile = 2 * discMaxBody

// load 는 캐시 파일 하나를 읽음. ok=false · err=nil 은 「원문 없음」: 파일이 없음(ENOENT) · 열었는데 캐시 형식이 아님(일반 파일 아님 · 상한 초과 ·
// 해석 불가 · 이름 · 해시 · 시각 불일치 — 다시 읽어도 같음). err 는 그 밖의 열기 · 읽기 오류(EACCES · ELOOP(심링크) · EIO 등 — 캐시가 FUSE 위일 수 있음).
// 둘을 가르는 까닭: 메우기는 다시 받을 수 없으므로 못 읽은 원문을 「원문 없음」으로 굳히지 않음(fetch — design D12 추가 4).
// 앞으로 도는 단계는 둘 다 없는 것으로 보고 다시 받아 덮어씀(지금 동작).
func (s *discSession) load(name string) (discCacheEntry, bool, error) {
	if s.dir == "" {
		return discCacheEntry{}, false, nil // 캐시 디렉터리 없는 캐시 전용 세션 — 상대 경로로 현재 디렉터리를 읽지 않음
	}
	// 한 번 열고 연 핸들로 종류를 봄 — 검사 뒤 경로를 다시 열면 그사이 FIFO · 심링크로 바뀐 파일에 멎거나 속음.
	// O_NOFOLLOW 는 심링크를, O_NONBLOCK 은 FIFO 열기 대기를 막고, 읽기는 상한(본문 상한의 base64 + JSON 여유)까지만.
	f, err := os.OpenFile(s.path(name), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if errors.Is(err, fs.ErrNotExist) {
		return discCacheEntry{}, false, nil
	}
	if err != nil {
		return discCacheEntry{}, false, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return discCacheEntry{}, false, err // 열린 핸들의 stat 실패 — 시험으로 만들 길 없음(방어용 · I/O)
	}
	if !fi.Mode().IsRegular() {
		return discCacheEntry{}, false, nil
	}
	raw, err := io.ReadAll(io.LimitReader(f, discCacheMaxFile+1))
	if err != nil {
		return discCacheEntry{}, false, err // 읽기 실패(EIO 등) — 시험으로 만들 길 없음(방어용 · I/O)
	}
	if int64(len(raw)) > discCacheMaxFile {
		return discCacheEntry{}, false, nil
	}
	var e discCacheEntry
	if json.Unmarshal(raw, &e) != nil || e.Name != name {
		return discCacheEntry{}, false, nil
	}
	sum := sha256.Sum256(e.Body)
	if hex.EncodeToString(sum[:]) != e.SHA256 {
		return discCacheEntry{}, false, nil
	}
	if _, err := time.Parse(time.RFC3339Nano, e.FetchedAt); err != nil {
		return discCacheEntry{}, false, nil
	}
	return e, true, nil
}

// store 는 캐시 파일 하나를 임시 파일 + rename 으로 씀. 같은 키의 다른 날짜 파일은 지움(날마다 받는 문서가 디스크를 끝없이 채우지 않게).
// 본문에 비밀이 섞였으면 쓰지 않음(실패가 아님 — 다음 실행이 다시 받음).
func (s *discSession) store(base string, e discCacheEntry) error {
	for _, v := range s.secrets {
		if bytes.Contains(e.Body, []byte(v)) {
			return nil
		}
	}
	raw, err := json.Marshal(e)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(s.dir, ".tmp-*")
	if err != nil {
		return fmt.Errorf("a233: disclosure cache write: %w", err)
	}
	_, werr := tmp.Write(raw)
	if cerr := tmp.Close(); werr == nil {
		werr = cerr
	}
	if werr == nil {
		werr = os.Rename(tmp.Name(), s.path(e.Name))
	}
	if werr != nil {
		os.Remove(tmp.Name())
		return fmt.Errorf("a233: disclosure cache write %s: %w", e.Name, werr)
	}
	// 목록은 디렉터리를 직접 읽어 이름으로 거름 — Glob 은 캐시 경로 속 [ * ? 를 패턴으로 읽어 실패하거나 엉뚱한 디렉터리를 맞힘.
	ents, err := os.ReadDir(s.dir)
	if err != nil {
		return err
	}
	for _, ent := range ents {
		rest, ok := strings.CutPrefix(ent.Name(), base+"_d")
		day, ok2 := strings.CutSuffix(rest, ".json")
		if ok && ok2 && officialValidDate(day) && ent.Name() != e.Name+".json" {
			os.Remove(filepath.Join(s.dir, ent.Name())) // 지우지 못해도 판정과 무관(다음 쓰기에서 다시 지움)
		}
	}
	return nil
}

// fetch 는 문서 d 의 본문을 돌려줌. noData 는 OpenDART 013(그날 그 요청의 데이터 없음 — 본문 nil).
// call 은 기존 읽기 함수를 부르는 자리(at = 조회 시각, 해석 결과는 버림 — 바이트만 씀). 적중이면 call 을 부르지 않음(호출 0).
// call 이 돌려준 오류 중 013 만 기억하고 나머지는 그대로 돌려줌(캐시하지 않음).
func (s *discSession) fetch(ctx context.Context, d discDoc, day string, call func(at string) error) (body []byte, fetchedAt string, noData bool, err error) {
	base, err := d.base()
	if err != nil {
		return nil, "", false, err
	}
	dayName := base + "_d" + day
	names := []string{dayName}
	if !d.daily {
		names = []string{base, dayName}
	}
	for _, name := range names {
		e, ok, rerr := s.load(name)
		if rerr != nil && s.backfill {
			// 메우기는 원문을 다시 받을 수 없으므로 못 읽은 원문을 「원문 없음」(결정적)으로 굳히지 않음 — 일시 실패로 그 단계를 쓰지 않음(design D12 추가 4).
			// 앞으로 도는 단계는 아래에서 없는 것으로 보고 다시 받음. 오류에는 캐시 이름만 실음(경로 · OS 오류 문구 없음).
			return nil, "", false, &discError{Group: d.group, Endpoint: name, Reason: discReasonCacheRead}
		}
		// 고정 이름에는 「없음」을 두지 않고, 날마다 받는 문서가 아니면 날짜 이름에는 「없음」만 둠 — 어긋나면 없는 것으로 봄.
		if !ok || name == base && e.NoData || name == dayName && !d.daily && !e.NoData {
			continue
		}
		// 기업개황은 고정 이름이라 쓸 수 있는 원문인지 수집 시각으로 가름(companyUsable). load 가 fetched_at 모양을 이미 확인함.
		if name == base && d.kind == discDocCompany {
			if at, _ := time.Parse(time.RFC3339Nano, e.FetchedAt); !s.companyUsable(at, day) {
				continue
			}
		}
		s.sources = append(s.sources, SourceRecord{Endpoint: name, FetchedAt: e.FetchedAt, SHA256: e.SHA256})
		if e.NoData {
			return nil, e.FetchedAt, true, nil
		}
		return e.Body, e.FetchedAt, false, nil
	}
	if s.backfill {
		// 메우기는 받지 않음(D10 72 — 공시 실호출 0 · 대기 0): 그 단계 날짜의 원문이 없으면 그 문서는 결측(결정적 — 다시 돌려도 그날 원문은 생기지 않음).
		return nil, "", false, &discError{Group: d.group, Endpoint: dayName, Reason: discReasonBackfill}
	}
	at := s.now().UTC().Format(time.RFC3339Nano)
	s.tap.body = nil
	err = call(at)
	// 200 인데 JSON 이 아닌 본문(점검 페이지 등)은 그 문서만 다시 보냄(D10 71) — 시도마다 공시 상한을 셈(get 이 셈).
	for i := 0; s.notJSON(d, err); i++ {
		if i == len(discNotJSONBackoff) {
			var de *discError
			errors.As(err, &de) // notJSON 이 참이면 *discError 임
			err = &discError{Group: de.Group, Endpoint: de.Endpoint, Reason: discReasonNotJSON}
			break
		}
		if werr := s.wait(ctx, discNotJSONBackoff[i]); werr != nil {
			return nil, "", false, werr
		}
		at = s.now().UTC().Format(time.RFC3339Nano)
		s.tap.body = nil
		err = call(at)
	}
	var de *discError
	switch {
	case err == nil:
	case errors.As(err, &de) && de.Reason == discReasonDartStatus && de.Detail == dartStatusNoData:
		noData = true
	default:
		return nil, "", false, err
	}
	if s.tap.body == nil {
		// 방어용, 도달 경로 없음 — 성공 · 013 은 둘 다 200 본문을 거쳐야 나옴(get 이 200 이 아니면 오류).
		return nil, "", false, errors.New("a233: disclosure body not captured")
	}
	name := base
	if d.daily || noData {
		name = dayName
	}
	sum := sha256.Sum256(s.tap.body)
	e := discCacheEntry{Name: name, SHA256: hex.EncodeToString(sum[:]), FetchedAt: at, NoData: noData, Body: s.tap.body}
	if err := s.store(base, e); err != nil {
		return nil, "", false, err
	}
	s.sources = append(s.sources, SourceRecord{Endpoint: name, FetchedAt: at, SHA256: e.SHA256})
	if noData {
		return nil, at, true, nil
	}
	return e.Body, at, false, nil
}

// companyUsable 은 고정 이름 기업개황 원문(수집 시각 at)을 단계 날짜 day 에 쓸 수 있는지임.
// 미래 수집 시각(시계 되감김 · 손댄 캐시)은 없는 것으로 봄 — 만료 계산이 음수라 영영 다시 받지 않는 것을 막음.
// 앞으로 도는 단계: 수집 뒤 30일 안(D10 71). 메우기: 수집일(그 시장 현지 날짜)이 단계 날짜 이하이고 단계 날짜 − 30일 이상(D10 72 —
// 그날 몰랐던 값을 섞지 않음). 날짜 비교는 현지 날짜 문자열로 함(UTC 날짜로 보면 KST 아침 수집이 전날 단계에 읽힘).
func (s *discSession) companyUsable(at time.Time, day string) bool {
	if at.After(s.now()) {
		return false
	}
	if !s.backfill {
		return s.now().Sub(at) <= discCompanyTTL
	}
	d, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return false // 방어용, 도달 경로 없음 — run 인자 검사가 단계 날짜 모양을 봄
	}
	got := at.In(markets[s.market].loc).Format(time.DateOnly)
	return got <= day && got >= d.AddDate(0, 0, -int(discCompanyTTL/(24*time.Hour))).Format(time.DateOnly)
}

// discLimit 는 err 가 공시 한도(D10 72 「한도」)인지임: 상한 인자(call_cap) · HTTP 429 · OpenDART 020(요청 제한 — OpenDART 문서의 값, 실응답 표본 없음)
// 과 그 걸쇠가 막은 뒤 요청(group_stopped http_429 · dart_020). 한도면 앞으로 도는 단계는 버리지 않고 남은 종목을 refresh_deferred 로 씀.
// 401 · 403 · 5xx · 전송 · 시간 초과 · 다른 OpenDART status 는 한도가 아님(지금처럼 단계 미기록).
func discLimit(err error) bool {
	var de *discError
	if !errors.As(err, &de) {
		return false
	}
	switch de.Reason {
	case discReasonCallCap:
		return true
	case discReasonHTTP:
		return de.Detail == strconv.Itoa(http.StatusTooManyRequests)
	case discReasonDartStatus:
		return de.Detail == dartStatusLimit
	case discReasonStopped:
		return de.Detail == fmt.Sprintf("http_%d", http.StatusTooManyRequests) || de.Detail == "dart_"+dartStatusLimit
	}
	return false
}

// discAuth 는 인증 실패(401 · 403)나 그 걸쇠가 막은 요청인지임 — 한도가 아니고 다시 돌려도 같은 키로는 풀리지 않으므로 단계를 쓰지 않음.
func discAuth(de *discError) bool {
	switch de.Reason {
	case discReasonHTTP:
		return de.Detail == strconv.Itoa(http.StatusUnauthorized) || de.Detail == strconv.Itoa(http.StatusForbidden)
	case discReasonStopped:
		return de.Detail == fmt.Sprintf("http_%d", http.StatusUnauthorized) || de.Detail == fmt.Sprintf("http_%d", http.StatusForbidden)
	}
	return false
}

// notJSON 은 이번 시도가 「200 본문이 JSON 이 아님」인지임: 기존 읽기 함수는 그것을 모양 불일치(schema)로 돌려주므로 붙잡은 본문을 직접 봄.
// corpCode(zip)와 Form 4(XML)는 JSON 문서가 아니라 대상이 아님. 상한 초과 본문은 사유가 body_too_large 라 대상이 아님.
func (s *discSession) notJSON(d discDoc, err error) bool {
	var de *discError
	if d.kind == discDocCorpCode || d.kind == discDocForm4 || !errors.As(err, &de) || de.Reason != discReasonSchema {
		return false
	}
	return s.tap.body != nil && !json.Valid(s.tap.body)
}

// discTransient 는 다시 돌리면 다른 답을 받을 수 있는 실패인지 가름(타입 · 사유로만 — 문구 비교 없음).
// 결정적(그 종목만 결측): 메우기 원문 없음 · 본문 모양 · 재시도 뒤에도 비 JSON · 표본 밖 모양 · 본문 상한 · submissions recent 범위 부족 · 013 · 401 · 403 · 429 밖 4xx.
// 일시(다시 받을 수 있음): 상한 · 걸쇠 · 리다이렉트 · 시간 초과 · 전송 · 5xx · 013 밖 OpenDART status(걸쇠를 검) · 메우기 캐시 원문 못 읽음(cache_unreadable) ·
// *discError 가 아닌 오류(취소된 ctx · 호출자 결함).
// 일시라도 단계를 버리는지는 호출자가 정함: 한도(discLimit)는 단계를 쓰고 refresh_deferred(D10 72), Form 4 는 인증 걸쇠에서만 단계를 버림(design D12 추가 3).
func discTransient(err error) bool {
	var de *discError
	if !errors.As(err, &de) {
		return true
	}
	switch de.Reason {
	case discReasonSchema, discReasonUnmeasured, discReasonTooLarge, discReasonCoverage, discReasonNotJSON, discReasonBackfill:
		return false
	case discReasonHTTP:
		code, cerr := strconv.Atoi(de.Detail)
		if cerr != nil {
			return true // 방어용, 도달 경로 없음 — get 은 Detail 에 상태 코드 숫자만 실음
		}
		latched := code == http.StatusUnauthorized || code == http.StatusForbidden || code == http.StatusTooManyRequests
		return latched || code < 400 || code >= 500
	case discReasonDartStatus:
		return de.Detail != dartStatusNoData
	}
	return true
}

// --- 문서별 읽기(캐시 경유). 반환 값은 언제나 캐시한 바이트를 기존 해석기로 푼 것임. ---

func (s *discSession) dartCorpCodes(ctx context.Context, day string) (map[string]string, error) {
	body, _, noData, err := s.fetch(ctx, discDoc{group: discGroupDART, kind: discDocCorpCode, daily: true}, day, func(string) error {
		_, err := s.c.dartCorpCodes(ctx)
		return err
	})
	if err != nil {
		return nil, err
	}
	if noData {
		return nil, discFail(&s.c.dart, dartHost+"/api/corpCode.xml", discReasonDartStatus, dartStatusNoData)
	}
	m, err := parseDartCorpCodes(body)
	if err != nil {
		return nil, discSchema(&s.c.dart, dartHost+"/api/corpCode.xml", err)
	}
	return m, nil
}

// dartCompany 는 기업개황임 — 고정 이름, 수집 뒤 30일 만료(사람 결정 D10 71, fetch 의 discCompanyTTL).
func (s *discSession) dartCompany(ctx context.Context, corp, day string) (DartCompany, bool, error) {
	body, _, noData, err := s.fetch(ctx, discDoc{group: discGroupDART, kind: discDocCompany, parts: []string{corp}}, day, func(string) error {
		_, err := s.c.dartCompany(ctx, corp)
		return err
	})
	if err != nil || noData {
		return DartCompany{}, noData, err
	}
	co, err := parseDartCompany(body, corp)
	if err != nil {
		return DartCompany{}, false, discSchema(&s.c.dart, dartHost+"/api/company.json", err)
	}
	return co, false, nil
}

// dartFinancials 는 정기보고서 하나(연결)임. noData = 013(그날 그 보고서 없음).
// 단계 날짜 이름(사람 결정 D10 72 — 「단계 날짜가 바뀌면 만료」: 정정 공시가 다음 단계에 반영되게, 같은 단계의 재개 실행은 호출 0).
func (s *discSession) dartFinancials(ctx context.Context, corp string, year int, reprt, day string) (DiscReport, bool, error) {
	body, at, noData, err := s.fetch(ctx, discDoc{group: discGroupDART, kind: discDocFnltt, parts: []string{corp, strconv.Itoa(year), reprt}, daily: true}, day, func(at string) error {
		_, err := s.c.dartFinancials(ctx, corp, year, reprt, at)
		return err
	})
	if err != nil || noData {
		return DiscReport{}, noData, err
	}
	r, err := parseDartFinancials(body, corp, year, reprt, at)
	if err != nil {
		return DiscReport{}, false, discSchema(&s.c.dart, dartHost+"/api/fnlttSinglAcntAll.json", err)
	}
	return r, false, nil
}

// dartDPS 는 사업보고서 배당 사항임. noData = 013. 단계 날짜 이름(D10 72 — 정기보고서와 같음).
func (s *discSession) dartDPS(ctx context.Context, corp string, year int, day string) (DiscDPS, bool, error) {
	body, at, noData, err := s.fetch(ctx, discDoc{group: discGroupDART, kind: discDocAlot, parts: []string{corp, strconv.Itoa(year), dartReprtFY}, daily: true}, day, func(at string) error {
		_, err := s.c.dartDPS(ctx, corp, year, at)
		return err
	})
	if err != nil || noData {
		return DiscDPS{}, noData, err
	}
	d, err := parseDartDPS(body, corp, at)
	if err != nil {
		return DiscDPS{}, false, discSchema(&s.c.dart, dartHost+"/api/alotMatter.json", err)
	}
	return d, false, nil
}

// dartShares 는 사업보고서 주식 총수임. noData = 013. 단계 날짜 이름(배당과 같은 사업보고서 문서 — D10 72).
func (s *discSession) dartShares(ctx context.Context, corp string, year int, day string) (DartShares, string, bool, error) {
	body, at, noData, err := s.fetch(ctx, discDoc{group: discGroupDART, kind: discDocShares, parts: []string{corp, strconv.Itoa(year), dartReprtFY}, daily: true}, day, func(string) error {
		_, err := s.c.dartShares(ctx, corp, year)
		return err
	})
	if err != nil || noData {
		return DartShares{}, at, noData, err
	}
	sh, err := parseDartShares(body, corp)
	if err != nil {
		return DartShares{}, at, false, discSchema(&s.c.dart, dartHost+"/api/stockTotqySttus.json", err)
	}
	return sh, at, false, nil
}

// dartCBWindow 는 단계 날짜를 끝으로 한 최근 12개월 창(YYYYMMDD, 1년 전 같은 날 ~ 단계 날짜, 양 끝 포함 — finfilter 의 창과 같음)임.
// 목록(dartCBList)과 발행결정 상세(dartCBDecisions)가 같은 창을 씀.
func dartCBWindow(day string) (string, string, error) {
	asOf, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return "", "", fmt.Errorf("a233: stage day %q", day) // 방어용, 도달 경로 없음 — run 인자 검사가 날짜 모양을 봄
	}
	return asOf.AddDate(-finCBWindowYear, 0, 0).Format("20060102"), asOf.Format("20060102"), nil
}

// dartCBList 는 단계 날짜를 끝으로 한 최근 12개월(1년 전 같은 날 ~ 단계 날짜, 양 끝 포함 — finfilter 의 창과 같음) 전환사채 발행결정 목록임.
// 12개월을 3개월 이하 창으로 나눠 물음(dartCBCollectWindows — D10 84). 창 · 쪽마다 단계 날짜 이름 문서 하나(같은 단계의 재개 실행은 호출 0).
// 모으는 규칙은 클라이언트 직접 읽기와 같은 dartCBCollect 한 곳.
// 013(목록 없음)은 시장 전체 목록으로는 정상이 아니라 실패로 돌려줌(호출자가 시장 전체 문서 규칙으로 다룸) — 「공시 없음」으로 바꾸지 않음.
// 쪽 사이 총계가 바뀌거나 받은 행 수 합이 총건수와 다르면(dartCBListTotalsMoved — 둘 다 가름) 이번 실행은 실패로 두고 그 창의 오늘 쪽 캐시를 지움 — 지우지 않으면 같은 날 다시 돌려도
// 어긋난 두 쪽을 캐시에서 다시 읽어 같은 실패에 영영 묶임(review §37 캐시 고착). 메우기는 다시 받을 수 없으므로 원문을 지우지 않음.
func (s *discSession) dartCBList(ctx context.Context, day string) (DartCBList, error) {
	bgn, end, err := dartCBWindow(day)
	if err != nil {
		return DartCBList{}, err
	}
	var wb, we string // 마지막으로 읽은 창 — 실패한 창임(창마다 순서대로 읽고 첫 실패에서 멈춤)
	out, err := s.c.dartCBCollectWindows(bgn, end, func(b, e string, page int) (DartListPage, error) {
		wb, we = b, e
		body, _, noData, err := s.fetch(ctx, discDoc{group: discGroupDART, kind: discDocCBList, parts: []string{b, e, strconv.Itoa(page)}, daily: true}, day, func(string) error {
			raw, err := s.c.dartJSONBody(ctx, "/api/list.json", dartCBListQuery(b, e, page))
			if err == nil {
				_, err = s.c.dartCBPage(raw, page) // 해석 못 하는 쪽은 캐시하지 않음
			}
			return err
		})
		if err != nil {
			return DartListPage{}, err
		}
		if noData {
			return DartListPage{}, discFail(&s.c.dart, dartHost+"/api/list.json", discReasonDartStatus, dartStatusNoData)
		}
		return s.c.dartCBPage(body, page)
	})
	if dartCBListTotalsMoved(err) && !s.backfill {
		s.dropCBListWindow(wb, we, day)
	}
	return out, err
}

// dropCBListWindow 는 창 [wb, we] 의 단계 날짜 day 쪽 캐시 파일을 모두 지움(쪽 번호 무관). 지우지 못해도 이번 실행은 이미 실패로 끝나므로 무시함.
// 디렉터리를 직접 읽어 이름으로 거름(store 와 같은 까닭 — Glob 은 경로 속 특수 글자를 패턴으로 읽음).
func (s *discSession) dropCBListWindow(wb, we, day string) {
	if s.dir == "" {
		return
	}
	ents, err := os.ReadDir(s.dir)
	if err != nil {
		return
	}
	prefix := strings.Join([]string{discGroupDART, discDocCBList, wb, we}, "_") + "_"
	for _, ent := range ents {
		if strings.HasPrefix(ent.Name(), prefix) && strings.HasSuffix(ent.Name(), "_d"+day+".json") {
			os.Remove(filepath.Join(s.dir, ent.Name()))
		}
	}
}

// dartAudit 는 사업보고서(사업연도 year) 감사의견임. noData = 013(그 보고서 없음). 단계 날짜 이름(사업보고서 문서 — 배당 · 주식 총수와 같음, D10 72).
func (s *discSession) dartAudit(ctx context.Context, corp string, year int, day string) (DartAudit, bool, error) {
	body, _, noData, err := s.fetch(ctx, discDoc{group: discGroupDART, kind: discDocAudit, parts: []string{corp, strconv.Itoa(year), dartReprtFY}, daily: true}, day, func(string) error {
		_, err := s.c.dartAuditOpinion(ctx, corp, year, dartReprtFY)
		return err
	})
	if err != nil || noData {
		return DartAudit{}, noData, err
	}
	a, err := parseDartAudit(body, corp, year)
	if err != nil {
		return DartAudit{}, false, discSchema(&s.c.dart, dartHost+"/api/accnutAdtorNmNdAdtOpinion.json", err)
	}
	return a, false, nil
}

// dartCBDecisions 는 회사 하나의 기간(YYYYMMDD) 전환사채 발행결정 상세임. noData = 013(그 기간 발행결정 없음). 단계 날짜 이름 문서.
func (s *discSession) dartCBDecisions(ctx context.Context, corp, bgn, end, day string) ([]DartCBDecision, bool, error) {
	body, _, noData, err := s.fetch(ctx, discDoc{group: discGroupDART, kind: discDocCvbd, parts: []string{corp, bgn, end}, daily: true}, day, func(string) error {
		_, err := s.c.dartCBDecisions(ctx, corp, bgn, end)
		return err
	})
	if err != nil || noData {
		return nil, noData, err
	}
	ds, err := parseDartCBDecisions(body, corp)
	if err != nil {
		return nil, false, discSchema(&s.c.dart, dartHost+"/api/cvbdIsDecsn.json", err)
	}
	return ds, false, nil
}

func (s *discSession) edgarTickers(ctx context.Context, day string) (map[string]int, error) {
	body, _, _, err := s.fetch(ctx, discDoc{group: discGroupEDGAR, kind: discDocTickers, daily: true}, day, func(string) error {
		_, err := s.c.edgarTickers(ctx)
		return err
	})
	if err != nil {
		return nil, err
	}
	m, err := parseEdgarTickers(body)
	if err != nil {
		return nil, discSchema(&s.c.edgar, edgarWWWHost+"/files/company_tickers.json", err)
	}
	return m, nil
}

func (s *discSession) edgarSubmissions(ctx context.Context, cik int, day string) (EdgarSubmissions, error) {
	body, _, _, err := s.fetch(ctx, discDoc{group: discGroupEDGAR, kind: discDocSubmissions, parts: []string{fmt.Sprintf("%010d", cik)}, daily: true}, day, func(string) error {
		_, err := s.c.edgarSubmissions(ctx, cik)
		return err
	})
	if err != nil {
		return EdgarSubmissions{}, err
	}
	sub, err := parseEdgarSubmissions(body, cik)
	if err != nil {
		return EdgarSubmissions{}, discSchema(&s.c.edgar, edgarDataHost+fmt.Sprintf("/submissions/CIK%010d.json", cik), err)
	}
	return sub, nil
}

// edgarCompanyFacts 는 판정일 asOf(단계 날짜)까지 접수된 정기보고서들임.
func (s *discSession) edgarCompanyFacts(ctx context.Context, cik int, day string) (EdgarFacts, error) {
	body, at, _, err := s.fetch(ctx, discDoc{group: discGroupEDGAR, kind: discDocCompanyFacts, parts: []string{fmt.Sprintf("%010d", cik)}, daily: true}, day, func(at string) error {
		_, err := s.c.edgarCompanyFacts(ctx, cik, day, at)
		return err
	})
	if err != nil {
		return EdgarFacts{}, err
	}
	ef, err := parseEdgarFacts(body, cik, day, at)
	if err != nil {
		return EdgarFacts{}, discSchema(&s.c.edgar, edgarDataHost+fmt.Sprintf("/api/xbrl/companyfacts/CIK%010d.json", cik), err)
	}
	return ef, nil
}

// edgarForm4 는 판정일 day 기준 30일 창의 Form 4 를 원문 캐시(접수번호 이름, 만료 없음)로 읽어 클러스터 결과를 냄 — 기록만(판정 입력 아님, D5).
// 결정적 실패(모양 · 4xx · recent 범위 부족 · 창 안 4/A · 메우기 원문 없음)는 그 종목 확인 불가(form4_<사유>)로 두고 단계는 계속.
// 한도는 form4_refresh_deferred, 5xx · 전송 · 시간 초과 · 메우기 캐시 원문 못 읽음 등 일시 실패도 form4_<사유>로 두고 단계는 씀
// (design D12 추가 3 · 4 — Form 4 는 기록만이라 단계 존재를 좌우하지 않음).
// 인증 걸쇠(401 · 403)와 *discError 가 아닌 오류(취소된 ctx · 호출자 결함)만 오류(단계 미기록) — 판정 문서와 같은 대우.
func (s *discSession) edgarForm4(ctx context.Context, sym string, cik int, sub EdgarSubmissions, day string) (Form4Result, error) {
	in, err := s.c.edgarForm4Read(ctx, sym, cik, sub, day, func(f EdgarFiling, path string) ([]byte, error) {
		body, _, _, err := s.fetch(ctx, discDoc{group: discGroupEDGAR, kind: discDocForm4, parts: []string{f.Accession}}, day, func(string) error {
			b, err := s.c.get(ctx, &s.c.edgar, edgarWWWHost, path, nil)
			if err != nil {
				return err
			}
			if _, err := parseForm4(b, cik, f.Accession); err != nil {
				return discSchema(&s.c.edgar, edgarWWWHost+path, err) // 해석 못 하는 원문은 캐시하지 않음
			}
			return nil
		})
		return body, err
	})
	if err != nil {
		why, ok := discMissReason(discDocForm4, err)
		var de *discError
		switch {
		case ok:
		case discLimit(err):
			why = discDocForm4 + "_" + disclosureGapDeferred
		case errors.As(err, &de) && !discAuth(de):
			why = discDocForm4 + "_" + de.Reason
		default:
			return Form4Result{}, err
		}
		return Form4Result{Symbol: sym, Status: Form4StatusUnavailable, Reason: why}, nil
	}
	r, err := Form4Cluster(in, day)
	if err != nil {
		// 방어용 — 읽기가 판정일 뒤 접수를 거르고(실제 Form 4 거래일은 접수일 이하) 거래일 모양을 검사함. 판정과 무관한 기록이라 단계를 멈추지 않음.
		return Form4Result{Symbol: sym, Status: Form4StatusUnavailable, Reason: "form4_cluster_invalid"}, nil
	}
	return r, nil
}
