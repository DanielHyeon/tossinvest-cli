package main

// disclosure_cache.go 는 run 한 번의 공시 세션(읽기 클라이언트 + 문서 캐시)임(design D12 추가 「문서 캐시」 · 「공시 호출 상한도 인자」, D10 50).
// 무엇을 하나: 문서 하나를 (출처 · 문서 종류 · 법인/CIK · 회계연도 · 보고서 코드) 키로 캐시에서 찾고, 없으면 기존 읽기 함수(opendart.go · edgar.go)로
// 받아 본문 바이트 · SHA-256 · 조회 시각을 둠. 판정용 값은 언제나 캐시한 바이트를 기존 해석기로 다시 풀어 얻음(캐시 적중 · 새로 받음이 같은 길).
// 받은 문서(캐시에서 읽은 것 포함)는 원래 해시 · 조회 시각으로 출처 기록에 실음 — verify 는 inputs.json 만 읽고 캐시를 읽지 않음.
// 날마다 바뀌는 문서(corpCode · 티커 표 · submissions · companyfacts)와 OpenDART 「없음」(013)은 단계 날짜를 키에 넣어 그날만 기억함.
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
)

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
	base http.RoundTripper
	body []byte
}

func (t *discTap) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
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
	s := &discSession{c: c, tap: tap, dir: cacheDir, now: now}
	for _, v := range []string{dartKey, edgarContact} {
		if v != "" {
			s.secrets = append(s.secrets, v)
		}
	}
	return s, nil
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

// load 는 캐시 파일 하나를 읽음. 없거나 · 일반 파일이 아니거나 · 해석 불가 · 이름 · 해시 · 시각이 맞지 않으면 없는 것으로 봄(다시 받아 덮어씀).
func (s *discSession) load(name string) (discCacheEntry, bool) {
	// 한 번 열고 연 핸들로 종류를 봄 — 검사 뒤 경로를 다시 열면 그사이 FIFO · 심링크로 바뀐 파일에 멎거나 속음.
	// O_NOFOLLOW 는 심링크를, O_NONBLOCK 은 FIFO 열기 대기를 막고, 읽기는 상한(본문 상한의 base64 + JSON 여유)까지만.
	f, err := os.OpenFile(s.path(name), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return discCacheEntry{}, false
	}
	defer f.Close()
	if fi, err := f.Stat(); err != nil || !fi.Mode().IsRegular() {
		return discCacheEntry{}, false
	}
	raw, err := io.ReadAll(io.LimitReader(f, discCacheMaxFile+1))
	if err != nil || int64(len(raw)) > discCacheMaxFile {
		return discCacheEntry{}, false
	}
	var e discCacheEntry
	if json.Unmarshal(raw, &e) != nil || e.Name != name {
		return discCacheEntry{}, false
	}
	sum := sha256.Sum256(e.Body)
	if hex.EncodeToString(sum[:]) != e.SHA256 {
		return discCacheEntry{}, false
	}
	if _, err := time.Parse(time.RFC3339Nano, e.FetchedAt); err != nil {
		return discCacheEntry{}, false
	}
	return e, true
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
func (s *discSession) fetch(d discDoc, day string, call func(at string) error) (body []byte, fetchedAt string, noData bool, err error) {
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
		e, ok := s.load(name)
		// 고정 이름에는 「없음」을 두지 않고, 날마다 받는 문서가 아니면 날짜 이름에는 「없음」만 둠 — 어긋나면 없는 것으로 봄.
		if !ok || name == base && e.NoData || name == dayName && !d.daily && !e.NoData {
			continue
		}
		s.sources = append(s.sources, SourceRecord{Endpoint: name, FetchedAt: e.FetchedAt, SHA256: e.SHA256})
		if e.NoData {
			return nil, e.FetchedAt, true, nil
		}
		return e.Body, e.FetchedAt, false, nil
	}
	at := s.now().UTC().Format(time.RFC3339Nano)
	s.tap.body = nil
	err = call(at)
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

// discTransient 는 다시 돌리면 다른 답을 받을 수 있는 실패인지 가름(타입 · 사유로만 — 문구 비교 없음).
// 결정적(그 종목만 결측): 본문 모양 · 표본 밖 모양 · 본문 상한 · submissions recent 범위 부족 · 013 · 401 · 403 · 429 밖 4xx.
// 일시(단계를 쓰지 않음): 상한 · 걸쇠 · 리다이렉트 · 시간 초과 · 전송 · 5xx · 013 밖 OpenDART status(걸쇠를 검) · *discError 가 아닌 오류(취소된 ctx · 호출자 결함).
func discTransient(err error) bool {
	var de *discError
	if !errors.As(err, &de) {
		return true
	}
	switch de.Reason {
	case discReasonSchema, discReasonUnmeasured, discReasonTooLarge, discReasonCoverage:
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
	body, _, noData, err := s.fetch(discDoc{group: discGroupDART, kind: discDocCorpCode, daily: true}, day, func(string) error {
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

// dartCompany 는 기업개황임 — 업종 코드는 거의 바뀌지 않아 만료 없이 둠(Manager 해석, D10 65 「최초 약 400 호출, 이후 캐시」와 같은 방향).
func (s *discSession) dartCompany(ctx context.Context, corp, day string) (DartCompany, bool, error) {
	body, _, noData, err := s.fetch(discDoc{group: discGroupDART, kind: discDocCompany, parts: []string{corp}}, day, func(string) error {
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
func (s *discSession) dartFinancials(ctx context.Context, corp string, year int, reprt, day string) (DiscReport, bool, error) {
	body, at, noData, err := s.fetch(discDoc{group: discGroupDART, kind: discDocFnltt, parts: []string{corp, strconv.Itoa(year), reprt}}, day, func(at string) error {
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

// dartDPS 는 사업보고서 배당 사항임. noData = 013.
func (s *discSession) dartDPS(ctx context.Context, corp string, year int, day string) (DiscDPS, bool, error) {
	body, at, noData, err := s.fetch(discDoc{group: discGroupDART, kind: discDocAlot, parts: []string{corp, strconv.Itoa(year), dartReprtFY}}, day, func(at string) error {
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

func (s *discSession) edgarTickers(ctx context.Context, day string) (map[string]int, error) {
	body, _, _, err := s.fetch(discDoc{group: discGroupEDGAR, kind: discDocTickers, daily: true}, day, func(string) error {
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
	body, _, _, err := s.fetch(discDoc{group: discGroupEDGAR, kind: discDocSubmissions, parts: []string{fmt.Sprintf("%010d", cik)}, daily: true}, day, func(string) error {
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
	body, at, _, err := s.fetch(discDoc{group: discGroupEDGAR, kind: discDocCompanyFacts, parts: []string{fmt.Sprintf("%010d", cik)}, daily: true}, day, func(at string) error {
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
