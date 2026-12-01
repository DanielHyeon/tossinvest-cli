package main

// a211 — 저널 열기 seam(open)으로 시작 줄의 순서와 실패 경로의 끝 줄을 잼(design D3 · D4 T7 · T8).

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/audit"
	"github.com/JungHoonGhae/tossinvest-cli/internal/enginelock"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
)

// a211Run 은 a206Run 과 같되 deps 를 시험이 바꿀 수 있음(open seam 가로채기).
func a211Run(t *testing.T, dir string, edit func(*exitEvidenceCompactDeps), args ...string) (string, error) {
	t.Helper()
	a206Clock.Advance(time.Second)
	deps := productionExitEvidenceCompactDeps()
	deps.clock = a206Clock
	edit(&deps)
	cmd := newEngineExitEvidenceCompactCmdWithDeps(&rootOptions{configDir: dir}, deps)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.ExecuteContext(context.Background())
	return out.String(), err
}

// a211DirState 는 디렉터리의 파일 이름 → 내용 해시임(-wal · -shm 포함). 잠금 파일과, 쓰기 불가를 만들려고 audit 자리에 둔
// 디렉터리는 뺌 — a206DirState 는 디렉터리를 파일로 읽다 멈추므로 따로 둠.
func a211DirState(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, e := range entries {
		if e.Name() == enginelock.LockFileName || (e.Name() == audit.FileName && e.IsDir()) {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(raw)
		out[e.Name()] = hex.EncodeToString(sum[:])
	}
	return out
}

// a211CountingOpen 은 생산 열기를 감싸 호출 수를 셈.
func a211CountingOpen(calls *int) func(*exitEvidenceCompactDeps) {
	return func(d *exitEvidenceCompactDeps) {
		inner := d.open
		d.open = func(ctx context.Context, o journal.Options) (*journal.Journal, error) {
			*calls++
			return inner(ctx, o)
		}
	}
}

// T7 — 시작 줄을 못 쓰면(audit 자리에 디렉터리) 저널을 열지 않고 거절: open 호출 0, 저널 · -wal · -shm 바이트 그대로, 백업 0.
func TestA211ApplyRefusesWhenTheStartLineCannotBeWritten(t *testing.T) {
	dir := t.TempDir()
	path := a206SeedJournal(t, dir)
	if err := os.Mkdir(filepath.Join(dir, audit.FileName), 0o700); err != nil {
		t.Fatal(err)
	}
	before := a211DirState(t, dir)
	opens := 0
	out, err := a211Run(t, dir, a211CountingOpen(&opens), a206ApplyArgs...)
	if err == nil || !strings.Contains(err.Error(), "refused, nothing was changed") ||
		!strings.Contains(err.Error(), "recording the start audit line") {
		t.Fatalf("apply with an unwritable audit log: err = %v\n%s — want the start-line refusal that changed nothing", err, out)
	}
	if opens != 0 {
		t.Fatalf("the journal was opened %d time(s) before the start line was written", opens)
	}
	if after := a211DirState(t, dir); !mapsEqual(before, after) {
		t.Fatalf("a refused apply changed the directory:\nbefore %v\nafter  %v", before, after)
	}
	if backups, _ := filepath.Glob(path + ".pre-a206-*.bak"); len(backups) != 0 {
		t.Fatalf("a refused apply left backups %v", backups)
	}
}

// T8(백업 전) — 시작 줄 뒤 저널 열기가 실패해도 끝 줄(outcome=failed: …)이 남고, 백업 · 저널 변화는 없음.
func TestA211APreBackupFailureStillWritesTheEndLine(t *testing.T) {
	dir := t.TempDir()
	path := a206SeedJournal(t, dir)
	journalBefore := a211DirState(t, dir)[journal.DBFileName]
	injected := errors.New("a211 injected open failure")
	_, err := a211Run(t, dir, func(d *exitEvidenceCompactDeps) {
		d.open = func(context.Context, journal.Options) (*journal.Journal, error) { return nil, injected }
	}, a206ApplyArgs...)
	if !errors.Is(err, injected) {
		t.Fatalf("err = %v, want the open failure", err)
	}
	entries := a211AuditEntries(t, dir)
	if len(entries) != 2 {
		t.Fatalf("audit has %d lines, want 2 (start, end): %+v", len(entries), entries)
	}
	a211CheckStartLine(t, entries[0])
	if end := entries[1]; !strings.Contains(end.Detail, "backup=;") ||
		!strings.Contains(end.Detail, "outcome=failed: ") || !strings.Contains(end.Detail, injected.Error()) {
		t.Fatalf("end line = %+v, want an empty backup and outcome=failed naming the open failure", end)
	}
	if backups, _ := filepath.Glob(path + ".pre-a206-*.bak"); len(backups) != 0 {
		t.Fatalf("a pre-backup failure left backups %v", backups)
	}
	if got := a211DirState(t, dir)[journal.DBFileName]; got != journalBefore {
		t.Fatal("a pre-backup failure changed the journal bytes")
	}
}

// T8(백업 뒤) — 다른 연결이 읽기 트랜잭션을 쥔 채 적용하면 VACUUM 뒤 checkpoint 가 busy 로 실패함. 그래도 끝 줄
// (outcome=failed: … · 백업 경로)이 남음. 읽는 연결은 open seam 안에서 생산 열기 직후에 염 — 명령이 저널을 쥔 동안만 살아 있게 함.
func TestA211ABusyCheckpointAfterTheBackupStillWritesTheEndLine(t *testing.T) {
	dir := t.TempDir()
	path := a206SeedJournal(t, dir)
	_, err := a211Run(t, dir, func(d *exitEvidenceCompactDeps) {
		d.open = func(ctx context.Context, o journal.Options) (*journal.Journal, error) {
			o.BusyTimeout = 50 * time.Millisecond // checkpoint 의 대기를 짧게 — 판정은 같음
			j, err := journal.Open(ctx, o)
			if err != nil {
				return nil, err
			}
			reader, err := sql.Open("sqlite", "file:"+o.Path)
			if err != nil {
				t.Fatal(err)
			}
			tx, err := reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
			if err != nil {
				t.Fatal(err)
			}
			var n int
			if err := tx.QueryRow(`SELECT count(*) FROM exit_events`).Scan(&n); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = tx.Rollback(); _ = reader.Close() })
			return j, nil
		}
	}, a206ApplyArgs...)
	if err == nil || !strings.Contains(err.Error(), "blocked by another open reader") {
		t.Fatalf("err = %v, want the busy checkpoint failure", err)
	}
	backups, _ := filepath.Glob(path + ".pre-a206-*.bak")
	if len(backups) != 1 {
		t.Fatalf("backups = %v, want the one made before the failure", backups)
	}
	entries := a211AuditEntries(t, dir)
	if len(entries) != 2 {
		t.Fatalf("audit has %d lines, want 2 (start, end): %+v", len(entries), entries)
	}
	a211CheckStartLine(t, entries[0])
	if end := entries[1]; !strings.Contains(end.Detail, "backup="+backups[0]+";") ||
		!strings.Contains(end.Detail, "outcome=failed: ") || !strings.Contains(end.Detail, "blocked by another open reader") {
		t.Fatalf("end line = %+v, want the backup path and outcome=failed naming the busy checkpoint", end)
	}
}

// D3-5 — open seam 이 비면 배선 미완으로 거절함(잠금 · 저널 · audit 에 닿기 전).
func TestA211IncompleteWiringWithoutOpenIsRefused(t *testing.T) {
	dir := t.TempDir()
	a206SeedJournal(t, dir)
	before := a211DirState(t, dir)
	_, err := a211Run(t, dir, func(d *exitEvidenceCompactDeps) { d.open = nil }, a206ApplyArgs...)
	if err == nil || !strings.Contains(err.Error(), "wiring is incomplete") {
		t.Fatalf("err = %v, want the incomplete-wiring refusal", err)
	}
	if after := a211DirState(t, dir); !mapsEqual(before, after) {
		t.Fatal("a refused run changed the directory")
	}
}

// 끝 줄을 못 쓰면(시작 줄 뒤 audit 자리가 디렉터리로 바뀜) 정비 결과는 그대로 서고 명령은 그 실패를 오류로 보고함(design D3-4).
// audit 에는 시작 줄만 남음 — runbook 5 의 「짝 없는 시작 줄 = 도중에 죽음 또는 끝 줄 쓰기 실패」의 뒤쪽 갈래.
func TestA211AnUnwritableEndLineIsReportedAsAnError(t *testing.T) {
	dir := t.TempDir()
	a206SeedJournal(t, dir)
	auditPath := filepath.Join(dir, audit.FileName)
	var saved []byte
	_, err := a211Run(t, dir, func(d *exitEvidenceCompactDeps) {
		inner := d.open
		d.open = func(ctx context.Context, o journal.Options) (*journal.Journal, error) {
			raw, err := os.ReadFile(auditPath) // 시작 줄은 이미 있음
			if err != nil {
				t.Fatal(err)
			}
			saved = raw
			if err := os.Remove(auditPath); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(auditPath, 0o700); err != nil {
				t.Fatal(err)
			}
			return inner(ctx, o)
		}
	}, a206ApplyArgs...)
	if err == nil || !strings.Contains(err.Error(), "recording the end audit line") {
		t.Fatalf("err = %v, want the end-line failure", err)
	}
	if !strings.Contains(string(saved), "outcome=started") {
		t.Fatalf("the start line was not written before the journal was opened: %q", saved)
	}
}
