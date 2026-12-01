package main

// a211 — `--apply` 는 저널을 열기 전에 시작 audit 줄을, 돌아가는 모든 경로에서 끝 audit 줄을 씀(design D3, 시험 D4 T6).

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/JungHoonGhae/tossinvest-cli/internal/audit"
)

// a211AuditEntries 는 디렉터리의 audit 줄 전부임(오래된 것부터).
func a211AuditEntries(t *testing.T, dir string) []audit.Entry {
	t.Helper()
	log, err := audit.Open(audit.Options{Path: filepath.Join(dir, audit.FileName)})
	if err != nil {
		t.Fatal(err)
	}
	entries, err := log.Entries()
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

// a211CheckStartLine 은 시작 줄 모양을 봄: 이 정비의 action · 운영자 · 승인 · note, Summary(New) 빈 값, outcome=started.
func a211CheckStartLine(t *testing.T, e audit.Entry) {
	t.Helper()
	if e.Action != auditActionExitEvidenceCompact || e.Subject != "op" || e.New != "" ||
		!strings.Contains(e.Detail, "approval=ticket-1") || !strings.Contains(e.Detail, "note=engine stopped") ||
		!strings.HasSuffix(e.Detail, "outcome=started") {
		t.Fatalf("start line = %+v, want the compaction action by op, an empty summary, the approval and note, outcome=started", e)
	}
}

// T6 — 성공한 적용은 audit 두 줄: 시작(Summary 빈 값 · outcome=started) → 끝(결과 수치 · 백업 경로 · outcome=ok).
func TestA211ApplyWritesAStartAndAnEndAuditLine(t *testing.T) {
	dir := t.TempDir()
	path := a206SeedJournal(t, dir)
	if out, err := a206Run(t, dir, a206ApplyArgs...); err != nil {
		t.Fatalf("apply: %v\n%s", err, out)
	}
	backups, _ := filepath.Glob(path + ".pre-a206-*.bak")
	if len(backups) != 1 {
		t.Fatalf("backups = %v, want exactly one", backups)
	}
	entries := a211AuditEntries(t, dir)
	if len(entries) != 2 {
		t.Fatalf("audit has %d lines, want 2 (start, end): %+v", len(entries), entries)
	}
	a211CheckStartLine(t, entries[0])
	end := entries[1]
	for _, want := range []*regexp.Regexp{
		regexp.MustCompile(`(^| )targets=1( |$)`), regexp.MustCompile(`(^| )emptied=1( |$)`),
		regexp.MustCompile(`(^| )rows_after=1( |$)`), regexp.MustCompile(`(^| )file_bytes_after=[1-9][0-9]*( |$)`),
	} {
		if !want.MatchString(end.New) {
			t.Errorf("end line summary %q does not match %s", end.New, want)
		}
	}
	if end.Action != auditActionExitEvidenceCompact || !strings.Contains(end.Detail, "backup="+backups[0]) ||
		!strings.HasSuffix(end.Detail, "outcome=ok") {
		t.Fatalf("end line = %+v, want the compaction action naming the backup with outcome=ok", end)
	}
}
