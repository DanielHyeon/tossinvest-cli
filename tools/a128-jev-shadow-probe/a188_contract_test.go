package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
)

// a188 design D2': 공식 랭킹의 금지 조합(순위 × 기간)은 손으로 베끼지 않고 저장소 스냅숏 문장에서 읽음 —
// docs/migration/openapi.latest.json /api/v1/rankings 설명의 「`A` / `B` 는 `duration=X` 을 지원하지 않습니다 (400 …)」 줄.
const openAPISnapshot = "../../docs/migration/openapi.latest.json"

type rankingContract struct {
	types, durations map[string]bool
	forbidden        map[string]map[string]bool // type → duration
}

var (
	rankingContractOnce sync.Once
	rankingContractVal  rankingContract
	rankingContractErr  error
)

var unsupportedDurationLine = regexp.MustCompile("(?m)^- ((?:`[A-Z_]+`(?: / )?)+) 는 `duration=([a-z0-9]+)` 을 지원하지 않습니다 \\(400 `unsupported-ranking-duration`\\)")

func loadRankingContract() (rankingContract, error) {
	rankingContractOnce.Do(func() {
		rankingContractVal, rankingContractErr = readRankingContract(filepath.FromSlash(openAPISnapshot))
	})
	return rankingContractVal, rankingContractErr
}

func readRankingContract(path string) (rankingContract, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return rankingContract{}, err
	}
	var doc struct {
		Paths map[string]map[string]struct {
			Description string `json:"description"`
			Parameters  []struct {
				Name   string `json:"name"`
				Schema struct {
					Enum []string `json:"enum"`
				} `json:"schema"`
			} `json:"parameters"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return rankingContract{}, err
	}
	op, ok := doc.Paths["/api/v1/rankings"]["get"]
	if !ok {
		return rankingContract{}, fmt.Errorf("%s: no GET /api/v1/rankings", path)
	}
	c := rankingContract{types: map[string]bool{}, durations: map[string]bool{}, forbidden: map[string]map[string]bool{}}
	for _, p := range op.Parameters {
		for _, v := range p.Schema.Enum {
			switch p.Name {
			case "type":
				c.types[v] = true
			case "duration":
				c.durations[v] = true
			}
		}
	}
	matches := unsupportedDurationLine.FindAllStringSubmatch(op.Description, -1)
	// 문형이 다른 금지 줄을 조용히 빠뜨리지 않게: 금지 코드가 나온 횟수와 정규식이 읽은 줄 수가 같아야 함(한 줄에 두 번이면 거절 — fail-closed).
	if mentions := strings.Count(op.Description, "unsupported-ranking-duration"); mentions != len(matches) {
		return rankingContract{}, fmt.Errorf("%s: %d description lines mention unsupported-ranking-duration but %d match the parser", path, mentions, len(matches))
	}
	for _, m := range matches {
		for _, typ := range strings.Split(m[1], " / ") {
			typ = strings.Trim(typ, "`")
			if c.forbidden[typ] == nil {
				c.forbidden[typ] = map[string]bool{}
			}
			c.forbidden[typ][m[2]] = true
		}
	}
	// 표본 0 이면 아래 「금지 아님」 판정이 전부 참이 되므로 읽기 실패로 다룸.
	if len(c.types) == 0 || len(c.durations) == 0 || len(c.forbidden) == 0 {
		return rankingContract{}, fmt.Errorf("%s: rankings contract not found (types %d, durations %d, forbidden %d)", path, len(c.types), len(c.durations), len(c.forbidden))
	}
	return c, nil
}

// serveWithContract 는 rig 의 공식 mock 앞에서 랭킹 요청의 금지 조합을 스냅숏 계약대로 400 으로 돌려줌.
func (m *officialMock) serveWithContract(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/api/v1/rankings" {
		c, err := loadRankingContract()
		q := r.URL.Query()
		if err != nil || c.forbidden[q.Get("type")][q.Get("duration")] {
			m.mu.Lock()
			m.calls[r.URL.Path]++
			m.methods[r.Method+" "+r.URL.Path] = true
			m.queries[r.URL.Path] = r.URL.RawQuery
			m.mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = fmt.Fprintf(w, `{"error":{"code":"mock-contract-unreadable","message":%q}}`, err.Error())
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"code":"unsupported-ranking-duration","message":"지원하지 않는 랭킹 기간입니다.","data":{"field":"duration"}}}`))
			return
		}
	}
	m.serve(w, r)
}

// 스냅숏에서 읽은 금지 조합이 지금 문장(TOP_GAINERS·TOP_LOSERS × realtime)과 같음 — 파서가 0 건을 읽고 통과하지 않게.
func TestA188RankingContractIsReadFromTheSnapshot(t *testing.T) {
	c, err := loadRankingContract()
	if err != nil {
		t.Fatal(err)
	}
	if len(c.forbidden) != 2 || !c.forbidden["TOP_GAINERS"]["realtime"] || !c.forbidden["TOP_LOSERS"]["realtime"] ||
		len(c.forbidden["TOP_GAINERS"]) != 1 || len(c.forbidden["TOP_LOSERS"]) != 1 {
		t.Fatalf("forbidden = %v", c.forbidden)
	}
}

// 스냅숏 문장의 금지 줄 문형이 바뀌면 파서가 그 줄을 조용히 건너뛰지 않고 읽기 실패로 멈춤(gstack minor 4 반증).
func TestA188RankingContractRefusesAnUnparsedForbiddenLine(t *testing.T) {
	raw, err := os.ReadFile(filepath.FromSlash(openAPISnapshot))
	if err != nil {
		t.Fatal(err)
	}
	const known = "- `TOP_GAINERS` / `TOP_LOSERS` 는 `duration=realtime` 을 지원하지 않습니다 (400 `unsupported-ranking-duration`).\\n"
	const reworded = known + "- `MARKET_TRADING_VOLUME` 은 `duration=1d` 도 막힙니다 (400 `unsupported-ranking-duration`).\\n"
	if strings.Count(string(raw), known) != 1 {
		t.Fatalf("snapshot no longer holds the known forbidden line %q", known)
	}
	path := filepath.Join(t.TempDir(), "openapi.json")
	if err := os.WriteFile(path, []byte(strings.Replace(string(raw), known, reworded, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readRankingContract(path); err == nil || !strings.Contains(err.Error(), "2 description lines mention unsupported-ranking-duration but 1 match") {
		t.Fatalf("err = %v, want the mention/match count refusal", err)
	}
}

// 순위 표의 모든 항목이 계약 안에 있음: 순위·기간은 스냅숏 enum, 조합은 금지 목록 밖. 기본 항목은 a188 이전 값 그대로.
func TestA188RankingTableFitsTheContract(t *testing.T) {
	c, err := loadRankingContract()
	if err != nil {
		t.Fatal(err)
	}
	if got := rankings[defaultRanking]; got != (rankingSpec{word: "top", duration: "realtime"}) {
		t.Errorf("default ranking spec = %+v", got)
	}
	if got := rankings["TOP_GAINERS"]; got.word != "gainers" || got.duration != "1d" {
		t.Errorf("TOP_GAINERS spec = %+v, want gainers/1d (design D2')", got)
	}
	for name, spec := range rankings {
		if !c.types[name] || !c.durations[spec.duration] {
			t.Errorf("%s/%s is outside the snapshot enums", name, spec.duration)
		}
		if c.forbidden[name][spec.duration] {
			t.Errorf("%s with duration %s is refused by the official API (400 unsupported-ranking-duration)", name, spec.duration)
		}
	}
}

// rig 의 mock 이 금지 조합에 400 을 돌려줌 — 급상승을 realtime 으로 물으면 그 회차는 rankings gap 이고 판단 0.
func TestA188RigRefusesTheForbiddenRankingDuration(t *testing.T) {
	setRankingForTest(t, "TOP_GAINERS")
	rankingDuration = "realtime"
	rig := newTestRig(t)
	rig.official.setRanking(rankingRow{"AAA", "70000", "KRW"})
	if err := rig.probe.cycle(t.Context(), "KR", rig.session(), at(10, 0)); err != nil {
		t.Fatal(err)
	}
	contents := rig.contents(t)
	if len(contents.Judgments) != 0 {
		t.Fatalf("%d judgments despite the refused ranking request", len(contents.Judgments))
	}
	found := false
	for _, gap := range contents.Gaps {
		if gap.Stage == "rankings" && strings.Contains(gap.Reason, "400") {
			found = true
		}
	}
	if !found {
		t.Fatalf("no rankings gap with the 400 refusal: %+v", contents.Gaps)
	}
}
