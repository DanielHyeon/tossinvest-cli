package main

// disclosure_w2d_test.go 는 W2d(design 「D12 추가 4」, tasks 3.19)의 공시 세션 · 레인 A 조립 규칙을 고정함:
//   - 메우기의 캐시 읽기에서 「원문 없음」(backfill_no_original, 결정적)은 파일이 없을 때(ENOENT)와 열었는데 캐시 형식이 아닐 때(일반 파일 아님 ·
//     해석 불가 · 이름 불일치)뿐. 그 밖의 열기 오류(EACCES · ELOOP 등)는 일시 실패 — 판정 문서 · 시장 전체 표면 단계 미기록, Form 4(기록만)는
//     그 종목 Form 4 만 form4_cache_unreadable 로 두고 단계는 씀. 앞으로 도는 단계는 지금처럼 못 읽는 원문 = 없는 것(다시 받아 덮어씀).
//   - review §29 Manager 생존 변이 A8(US 출처 순서) · A10(보유 판정의 후보 자리).
// 실호출 0 — 요청은 discMem(메모리 가짜 전송)이 받음. I/O 오류는 권한 없는 파일(chmod 000)로 만듦 — root 면 건너뜀.

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// skipIfRoot 는 root 실행에서 건너뜀 — root 는 권한 없는 파일도 열어 EACCES 를 만들 수 없음.
func skipIfRoot(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root reads mode 000 files — EACCES cannot be produced")
	}
}

// discCacheUnreadable 는 err 가 「메우기 캐시 원문을 못 읽음」(일시 — 한도 아님)인지임.
func discCacheUnreadable(err error) bool {
	var de *discError
	return errors.As(err, &de) && de.Reason == "cache_unreadable" && discTransient(err) && !discLimit(err)
}

// rewriteEntry 는 캐시 파일 하나의 항목을 고쳐 다시 씀(이름 · 해시 · 시각 검사 갈래를 만들려고).
func rewriteEntry(t *testing.T, p string, fix func(*discCacheEntry)) {
	t.Helper()
	raw, err := os.ReadFile(p)
	var e discCacheEntry
	if err != nil || json.Unmarshal(raw, &e) != nil {
		t.Fatalf("read cache entry %s: %v", filepath.Base(p), err)
	}
	fix(&e)
	if raw, err = json.Marshal(e); err != nil || os.WriteFile(p, raw, 0o600) != nil {
		t.Fatalf("rewrite cache entry %s: %v", filepath.Base(p), err)
	}
}

// TestDiscBackfillCacheReadFailureKinds 는 메우기 세션의 캐시 읽기 실패 분류를 고정함 — 정기보고서(단계 날짜 이름)와 기업개황(고정 이름) 둘 다:
//   - 권한 없음(EACCES) · 심링크(O_NOFOLLOW → ELOOP)는 일시 실패(cache_unreadable) — HTTP 0, 출처 기록 0, 오류 문구에 캐시 경로 없음.
//   - 해석 불가 · 디렉터리(일반 파일 아님) · 다른 이름 · 해시 불일치 · 시각 모양 불일치 · 읽기 상한 초과는 「원문 없음」(결정적, 지금 동작).
//   - 같은 자리를 앞으로 도는 단계가 읽으면 없는 것으로 보고 다시 받음(동작 불변).
func TestDiscBackfillCacheReadFailureKinds(t *testing.T) {
	skipIfRoot(t)
	ctx := context.Background()
	docs := []struct {
		name, file string
		read       func(s *discSession) error
	}{
		{discDocFnltt, "opendart_fnltt_00126380_2026_11014_d2026-11-16.json", func(s *discSession) error {
			_, _, err := s.dartFinancials(ctx, dartSamsungCorp, 2026, dartReprtQ3, krDay)
			return err
		}},
		{discDocCompany, "opendart_company_00126380.json", func(s *discSession) error {
			_, _, err := s.dartCompany(ctx, dartSamsungCorp, krDay)
			return err
		}},
	}
	mangle := []struct {
		name      string
		transient bool
		do        func(t *testing.T, p string)
	}{
		{"mode 000", true, func(t *testing.T, p string) {
			if err := os.Chmod(p, 0); err != nil {
				t.Fatal(err)
			}
		}},
		{"symlink", true, func(t *testing.T, p string) {
			if err := os.Rename(p, p+".real"); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(p+".real", p); err != nil {
				t.Fatal(err)
			}
		}},
		{"not json", false, func(t *testing.T, p string) {
			if err := os.WriteFile(p, []byte("not a cache entry"), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		{"directory", false, func(t *testing.T, p string) {
			if err := os.Remove(p); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(p, 0o700); err != nil {
				t.Fatal(err)
			}
		}},
		{"other name", false, func(t *testing.T, p string) {
			raw, err := os.ReadFile(filepath.Join(filepath.Dir(p), "opendart_corpcode_d2026-11-16.json"))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, raw, 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		{"hash mismatch", false, func(t *testing.T, p string) {
			rewriteEntry(t, p, func(e *discCacheEntry) { e.SHA256 = strings.Repeat("0", 64) })
		}},
		{"bad fetched_at", false, func(t *testing.T, p string) {
			rewriteEntry(t, p, func(e *discCacheEntry) { e.FetchedAt = "2026-11-16" })
		}},
		{"over the read cap", false, func(t *testing.T, p string) {
			// 듬성 파일(sparse)로 상한 + 1 바이트 — 디스크는 거의 안 씀, 읽기는 상한 + 1 까지만.
			if err := os.Truncate(p, discCacheMaxFile+1); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, d := range docs {
		for _, m := range mangle {
			if m.name == "over the read cap" && d.name != discDocFnltt {
				continue // 상한 갈래는 문서 종류와 무관 — 한 번만 잼(상한 + 1 바이트를 메모리로 읽는 비용 · gstack 리뷰 testing)
			}
			t.Run(d.name+" "+m.name, func(t *testing.T) {
				dir := t.TempDir()
				mem := &discMem{resp: samsungDocs(t).resp}
				fwd := testDiscSession(t, MarketKR, dir, 10, mem, discTestAt)
				if _, err := fwd.dartCorpCodes(ctx, krDay); err != nil {
					t.Fatal(err)
				}
				if err := d.read(fwd); err != nil {
					t.Fatal(err)
				}
				p := filepath.Join(dir, d.file)
				m.do(t, p)
				calls := mem.total()
				bf := testDiscSession(t, MarketKR, dir, 10, mem, discTestAt.Add(72*time.Hour))
				bf.backfill = true
				err := d.read(bf)
				switch {
				case m.transient && !discCacheUnreadable(err):
					t.Errorf("err %v, want cache_unreadable (transient — the stage is not written)", err)
				case !m.transient && !discBackfillErr(t, d.name, err):
					t.Errorf("err %v, want %s_backfill_no_original (deterministic)", err, d.name)
				}
				if err != nil && strings.Contains(err.Error(), dir) {
					t.Errorf("error %q carries the cache path", err)
				}
				if mem.total() != calls || len(bf.take()) != 0 {
					t.Errorf("backfill: %d HTTP attempts, sources recorded — want 0 and none", mem.total()-calls)
				}
				if m.name == "directory" {
					return // 앞으로 도는 단계는 디렉터리 자리에 rename 하지 못함 — 이 자리의 덮어쓰기는 이 로트 밖(지금 동작 그대로)
				}
				// 앞으로 도는 단계: 못 읽는 원문 = 없는 것 → 다시 받아 덮어씀.
				if err := d.read(testDiscSession(t, MarketKR, dir, 10, mem, discTestAt)); err != nil || mem.total() != calls+1 {
					t.Errorf("forward re-read: err %v calls %d, want the document fetched again", err, mem.total()-calls)
				}
			})
		}
	}
}

// TestAssembleLaneABackfillUnreadableCache 는 메우기 조립에서 캐시 읽기 일시 실패의 대우를 고정함:
//   - KR 정기보고서 · 시장 전체 표(corpCode), US 시장 전체 표(티커 표)의 원문을 못 읽으면 오류(단계 미기록) — 「원문 없음」 결측으로 굳지 않음.
//   - US Form 4 원문을 못 읽으면 그 종목 Form 4 만 form4_cache_unreadable(기록만 — design D12 추가 3), 후보 · 점수는 원문을 다 읽은 메우기와 같음.
func TestAssembleLaneABackfillUnreadableCache(t *testing.T) {
	skipIfRoot(t)
	ctx := context.Background()
	t.Run("KR", func(t *testing.T) {
		for _, file := range []string{"opendart_fnltt_00126380_2026_11014_d2026-11-16.json", "opendart_corpcode_d2026-11-16.json"} {
			dir := t.TempDir()
			mem := &discMem{resp: samsungDocs(t).resp}
			fwd := StageInput{Stage: stageSignals, Day: laneAKRWorld(t, krDay)}
			if err := (laneADisc{}).Assemble(ctx, testDiscSession(t, MarketKR, dir, 100, mem, discTestAt), &fwd); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(filepath.Join(dir, file), 0); err != nil {
				t.Fatal(err)
			}
			calls := mem.total()
			in := StageInput{Stage: stageSignals, Day: laneAKRWorld(t, krDay)}
			s := testDiscSession(t, MarketKR, dir, 100, mem, discTestAt.AddDate(0, 0, 3))
			s.backfill = true
			if err := (laneADisc{}).Assemble(ctx, s, &in); !discCacheUnreadable(err) {
				t.Errorf("%s unreadable: err %v, want cache_unreadable (stage not written)", file, err)
			}
			if mem.total() != calls {
				t.Errorf("%s: backfill made %d HTTP attempts", file, mem.total()-calls)
			}
		}
	})
	t.Run("US", func(t *testing.T) {
		dir := t.TempDir()
		mem := &discMem{resp: usAAPLDocs(t, nil)}
		fwd := usAAPLWorld(t, "2026-12-07")
		s, _ := usSession(t, dir, mem, usFutureSynth, nil)
		if err := (laneADisc{}).Assemble(ctx, s, &fwd); err != nil {
			t.Fatal(err)
		}
		calls := mem.total()
		bf := func() (StageInput, error) {
			in := usAAPLWorld(t, "2026-12-07")
			s, _ := usSession(t, dir, mem, usFutureSynth, nil)
			s.backfill = true
			return in, (laneADisc{}).Assemble(ctx, s, &in)
		}
		if err := os.Chmod(filepath.Join(dir, "edgar_form4_0001140361-26-046868.json"), 0); err != nil {
			t.Fatal(err)
		}
		in, err := bf()
		if err != nil {
			t.Fatalf("unreadable Form 4 original dropped the stage: %v", err)
		}
		if f := form4Of(t, in, "AAPL"); f.Status != Form4StatusUnavailable || f.Reason != "form4_cache_unreadable" || f.Cluster != nil {
			t.Errorf("form 4 %+v, want form4_cache_unreadable", f)
		}
		if jsonOf(t, candOf(t, in, "AAPL")) != jsonOf(t, candOf(t, fwd, "AAPL")) || jsonOf(t, scoreOf(t, in, "AAPL")) != jsonOf(t, scoreOf(t, fwd, "AAPL")) {
			t.Error("an unreadable Form 4 original changed the candidate or its score")
		}
		if err := os.Chmod(filepath.Join(dir, "edgar_tickers_d2026-12-07.json"), 0); err != nil {
			t.Fatal(err)
		}
		if _, err := bf(); !discCacheUnreadable(err) {
			t.Errorf("unreadable tickers table: err %v, want cache_unreadable (stage not written)", err)
		}
		if mem.total() != calls {
			t.Errorf("backfill made %d HTTP attempts", mem.total()-calls)
		}
	})
}

// TestAssembleLaneAUSSourcesOrder 는 review §29 생존 변이 A8: 한도에 안 닿은 US 단계의 출처 기록 순서가 표 → 종목마다 판정 문서(submissions ·
// companyfacts) → 그 종목 Form 4 임을 고정함(받는 순서가 판정 문서 전부 → Form 4 여도 기록은 W2b 와 같은 바이트).
func TestAssembleLaneAUSSourcesOrder(t *testing.T) {
	in := usAAPLWorld(t, "2026-12-07")
	s, _ := usSession(t, t.TempDir(), &discMem{resp: usAAPLDocs(t, nil)}, usFutureSynth, nil)
	if err := (laneADisc{}).Assemble(context.Background(), s, &in); err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for _, src := range in.Sources {
		kinds = append(kinds, strings.Split(src.Endpoint, "_")[1])
	}
	want := []string{discDocTickers, discDocSubmissions, discDocCompanyFacts, discDocForm4, discDocForm4, discDocForm4, discDocForm4, discDocForm4}
	if !slices.Equal(kinds, want) {
		t.Errorf("source order %v, want %v", kinds, want)
	}
}

// TestLaneAFetchOrderHeldByCandidateSlot 는 review §29 생존 변이 A10: 보유 판정은 후보 자리(cands[pass[k]])로 함을 고정함 —
// 가격 탈락 후보가 보유 종목 앞에 있어 통과 자리 번호 k 와 후보 자리가 갈리는 입력. 통과 자리 번호로 판정하면 엉뚱한 종목이 「보유 먼저」 가 됨.
func TestLaneAFetchOrderHeldByCandidateSlot(t *testing.T) {
	cands := []CandidateA{{Symbol: "DROP"}, {Symbol: "NEW"}, {Symbol: "HELD"}}
	if got := laneAFetchOrder(cands, []int{1, 2}, []string{"HELD"}); !slices.Equal(got, []int{1, 0}) {
		t.Errorf("fetch order %v, want [1 0] (HELD first)", got)
	}
}
