package journal

// a218 design D5 · 시험 19 · 21 — 눌림 기록 동반 표(v38)와 전용 핸들.

import (
	"context"
	"database/sql"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func a218Mark(gen int64, bp int, observed string) GivebackMark {
	return GivebackMark{PositionID: "p-a218", InstanceSeq: 1, LifecycleGeneration: gen, ThresholdBP: bp,
		HighWater: "72500", ObservedPrice: observed, ObservedAt: time.Date(2026, 12, 3, 1, 0, 0, 0, time.UTC)}
}

func a218OpenMarks(t *testing.T, j *Journal) *GivebackMarks {
	t.Helper()
	marks, err := OpenGivebackMarks(context.Background(), j.Path())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = marks.Close() })
	return marks
}

func a218MarkRows(t *testing.T, j *Journal) []string {
	t.Helper()
	rows, err := j.db.Query(`SELECT lifecycle_generation, threshold_bp, observed_price FROM exit_giveback_marks
		ORDER BY lifecycle_generation, threshold_bp`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var gen, bp int
		var observed string
		if err := rows.Scan(&gen, &bp, &observed); err != nil {
			t.Fatal(err)
		}
		out = append(out, strconv.Itoa(gen)+"/"+strconv.Itoa(bp)+"/"+observed)
	}
	return out
}

// 시험 21 — v37 → v38 은 동반 표 하나만 더함(기존 표 정의 · 행 무변), 빈 표.
func TestA218MigrationV37ToV38AddsOnlyTheMarksTable(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "journal.db")
	old := openJournalAtSchema(t, path, 37)
	if _, err := old.db.Exec(`INSERT INTO positions (id, account_ref, market, symbol, instance_seq, state, quantity, avg_price)
		VALUES ('p-old','acct-1','kr','005930',1,'OPEN','10','70000')`); err != nil {
		t.Fatal(err)
	}
	definition := func(j *Journal, table string) string {
		var sqlText string
		if err := j.db.QueryRow(`SELECT sql FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&sqlText); err != nil {
			t.Fatalf("%s definition: %v", table, err)
		}
		return sqlText
	}
	before := map[string]string{}
	for _, table := range []string{"exit_states", "exit_events", "positions"} {
		before[table] = definition(old, table)
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	j := openJournalAtSchema(t, path, 38)
	defer j.Close()
	if version, err := j.SchemaVersion(ctx); err != nil || version != 38 || SchemaVersion != 38 {
		t.Fatalf("version=%d const=%d err=%v", version, SchemaVersion, err)
	}
	for table, sqlText := range before {
		if definition(j, table) != sqlText {
			t.Fatalf("v38 changed the %s definition", table)
		}
	}
	var positions, marks int
	if err := j.db.QueryRow(`SELECT count(*) FROM positions`).Scan(&positions); err != nil || positions != 1 {
		t.Fatalf("positions = %d err=%v", positions, err)
	}
	if err := j.db.QueryRow(`SELECT count(*) FROM exit_giveback_marks`).Scan(&marks); err != nil || marks != 0 {
		t.Fatalf("marks = %d err=%v", marks, err)
	}
	if def := definition(j, "exit_giveback_marks"); !strings.Contains(def,
		"PRIMARY KEY (position_id, instance_seq, lifecycle_generation, threshold_bp)") || !strings.Contains(def, "IN (50,100,150,200)") {
		t.Fatalf("marks table definition = %s", def)
	}
}

// 시험 19 — 임계별 첫 통과 한 행(PK 충돌 DO NOTHING — 처음 값 유지), 새 lifecycle_generation 은 새 행, 임계 밖 값은 tx 전체 거부.
func TestA218GivebackMarksKeepTheFirstCrossingPerGeneration(t *testing.T) {
	ctx := context.Background()
	j := openTestJournal(t)
	marks := a218OpenMarks(t, j)
	if err := marks.Record(ctx, []GivebackMark{a218Mark(1, 50, "72100"), a218Mark(1, 100, "71700")}); err != nil {
		t.Fatal(err)
	}
	if err := marks.Record(ctx, []GivebackMark{a218Mark(1, 50, "72000"), a218Mark(2, 50, "72050")}); err != nil {
		t.Fatal(err)
	}
	// 구현 리뷰 r1 P3-3: PK 충돌만 DO NOTHING — 임계 밖 값(CHECK 위반)은 오류이고 그 tx 의 다른 행도 안 남음.
	if err := marks.Record(ctx, []GivebackMark{a218Mark(3, 50, "1"), a218Mark(3, 75, "1")}); err == nil {
		t.Fatal("a threshold outside 50 · 100 · 150 · 200 was accepted")
	}
	want := "1/50/72100,1/100/71700,2/50/72050"
	if got := strings.Join(a218MarkRows(t, j), ","); got != want {
		t.Fatalf("rows = %s, want %s", got, want)
	}
}

// 시험 19 — 다른 연결이 쓰기 잠금을 쥔 동안 기록은 50 ms 대기 뒤 바로 포기(판정 busy 5 s 를 기다리지 않음), 판정 연결은 5 s 그대로.
func TestA218GivebackWriterGivesUpQuicklyOnABusyJournal(t *testing.T) {
	ctx := context.Background()
	j := openTestJournal(t)
	marks := a218OpenMarks(t, j)
	holder, err := sql.Open("sqlite", dsn(j.Path(), DefaultBusyTimeout))
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close()
	tx, err := holder.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(`INSERT INTO exit_giveback_marks VALUES ('p-hold',1,1,50,'2','1','t0')`); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	err = marks.Record(ctx, []GivebackMark{a218Mark(1, 50, "72100")})
	took := time.Since(start)
	_ = tx.Rollback()
	if err == nil || took > 500*time.Millisecond {
		t.Fatalf("busy write returned err=%v after %v, want a busy refusal well under the judgement's 5 s wait", err, took)
	}
	var judged, dedicated int
	if err := j.db.QueryRow(`PRAGMA busy_timeout`).Scan(&judged); err != nil || judged != 5000 {
		t.Fatalf("judgement connection busy_timeout = %d err=%v, want 5000", judged, err)
	}
	if err := marks.db.QueryRow(`PRAGMA busy_timeout`).Scan(&dedicated); err != nil || dedicated != 50 {
		t.Fatalf("dedicated busy_timeout = %d err=%v, want 50", dedicated, err)
	}
	if rows := a218MarkRows(t, j); len(rows) != 0 {
		t.Fatalf("the refused write left rows: %v", rows)
	}
}

// 시험 19 — 쓰기 중 패닉이어도 defer 롤백이 잠금을 풀어 판정 연결의 다음 쓰기가 바로 됨, 행 0.
func TestA218GivebackPanicRollsBackAndReleasesTheLock(t *testing.T) {
	ctx := context.Background()
	j := openTestJournal(t)
	marks := a218OpenMarks(t, j)
	marks.beforeCommit = func() { panic("a218 injected") }
	func() {
		defer func() { _ = recover() }()
		_ = marks.Record(ctx, []GivebackMark{a218Mark(1, 50, "72100")})
	}()
	start := time.Now()
	if _, err := j.db.ExecContext(ctx, `INSERT INTO exit_giveback_marks VALUES ('p-next',1,1,50,'2','1','t0')`); err != nil || time.Since(start) > time.Second {
		t.Fatalf("judgement-side write after the panic: err=%v after %v", err, time.Since(start))
	}
	if rows := a218MarkRows(t, j); len(rows) != 1 || rows[0] != "1/50/1" {
		t.Fatalf("rows = %v, want only the next write", rows)
	}
}

// gstack 리뷰 P3-1 — 실패 종류 분류(로그 진단 필드): 취소 · busy · 제약 위반 · 그 밖.
func TestA218GivebackFailureClass(t *testing.T) {
	ctx := context.Background()
	j := openTestJournal(t)
	marks := a218OpenMarks(t, j)
	check := marks.Record(ctx, []GivebackMark{a218Mark(1, 75, "1")})
	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()
	canceled := marks.Record(canceledCtx, []GivebackMark{a218Mark(1, 50, "1")})
	holder, err := sql.Open("sqlite", dsn(j.Path(), DefaultBusyTimeout))
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close()
	tx, err := holder.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	busy := marks.Record(ctx, []GivebackMark{a218Mark(1, 100, "1")})
	_ = tx.Rollback()
	_ = marks.Close()
	closed := marks.Record(ctx, []GivebackMark{a218Mark(1, 150, "1")})
	for _, tc := range []struct {
		err  error
		want string
	}{{check, "check"}, {canceled, "canceled"}, {busy, "busy"}, {closed, "io"}, {nil, ""}} {
		if got := GivebackFailureClass(tc.err); got != tc.want {
			t.Errorf("class(%v) = %q, want %q", tc.err, got, tc.want)
		}
	}
}
