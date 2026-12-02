package optimization_test

// a216 D2 · §4b — 적용 commit 직전 훅(BeforeCommit)의 자리 · 오류 구분 · 직렬화를 실제 Store(임시 DB)로 고정함.

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/clock"
	"github.com/JungHoonGhae/tossinvest-cli/internal/optimization"
)

// a216Preview 는 현재 버전을 base 로 공통 정책 preview 를 만듦(risk 키라 3초 대기 capability).
func a216Preview(t *testing.T, store *optimization.Store, option string) optimization.Preview {
	t.Helper()
	view, err := store.Read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	preview, err := store.Preview(context.Background(), optimization.PreviewRequest{
		BaseVersion: view.Snapshot.Version, Category: optimization.CategoryExitProtection,
		Changes: map[string]string{"exit.common-policy": option},
		Source:  optimization.SourceServerPreset, Reason: optimization.ReasonServerPreset,
	})
	if err != nil {
		t.Fatal(err)
	}
	return preview
}

func a216Version(t *testing.T, store *optimization.Store) uint64 {
	t.Helper()
	view, err := store.Read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return view.Snapshot.Version
}

// 훅은 적용 성공에서 정확히 한 번, 결과 스냅숏 desired 를 받음.
func TestA216HookRunsOnceWithTheResultSnapshot(t *testing.T) {
	clk := clock.NewFake(time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC))
	store := openStore(t, filepath.Join(t.TempDir(), "optimization.db"), clk, optimization.Evidence{})
	preview := a216Preview(t, store, "BALANCED")
	clk.Advance(3 * time.Second)
	var seen []string
	result, err := store.Apply(context.Background(), optimization.ApplyRequest{Capability: preview.Capability, Confirmed: true,
		BeforeCommit: func(next optimization.Snapshot) error {
			seen = append(seen, next.Desired["exit.common-policy"])
			return nil
		}})
	if err != nil || len(seen) != 1 || seen[0] != "BALANCED" || result.Snapshot.Desired["exit.common-policy"] != "BALANCED" {
		t.Fatalf("apply err=%v hook calls=%v result=%+v", err, seen, result.Snapshot.Desired)
	}
}

// 거절되는 적용(대기 전 · 미확인 · 만료)과 이미 적용된 capability 의 재전송(Replayed)은 훅에 닿지 않음.
func TestA216RefusedAndReplayedAppliesNeverReachTheHook(t *testing.T) {
	clk := clock.NewFake(time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC))
	store := openStore(t, filepath.Join(t.TempDir(), "optimization.db"), clk, optimization.Evidence{})
	calls := 0
	hook := func(optimization.Snapshot) error { calls++; return nil }
	preview := a216Preview(t, store, "BALANCED")
	if _, err := store.Apply(context.Background(), optimization.ApplyRequest{Capability: preview.Capability, Confirmed: true,
		BeforeCommit: hook}); !errors.Is(err, optimization.ErrCapabilityTooEarly) {
		t.Fatalf("too early err=%v", err)
	}
	clk.Advance(3 * time.Second)
	if _, err := store.Apply(context.Background(), optimization.ApplyRequest{Capability: preview.Capability,
		BeforeCommit: hook}); !errors.Is(err, optimization.ErrConfirmationRequired) {
		t.Fatalf("unconfirmed err=%v", err)
	}
	if calls != 0 {
		t.Fatalf("refused applies reached the hook %d time(s)", calls)
	}
	if _, err := store.Apply(context.Background(), optimization.ApplyRequest{Capability: preview.Capability, Confirmed: true,
		BeforeCommit: hook}); err != nil || calls != 1 {
		t.Fatalf("first apply err=%v calls=%d", err, calls)
	}
	replayed, err := store.Apply(context.Background(), optimization.ApplyRequest{Capability: preview.Capability, Confirmed: true,
		BeforeCommit: hook})
	if err != nil || !replayed.Replayed || calls != 1 {
		t.Fatalf("replay err=%v replayed=%v calls=%d — the replay must return before the hook", err, replayed.Replayed, calls)
	}
	expiring := a216Preview(t, store, "SAFE")
	clk.Advance(6 * time.Minute)
	if _, err := store.Apply(context.Background(), optimization.ApplyRequest{Capability: expiring.Capability, Confirmed: true,
		BeforeCommit: hook}); !errors.Is(err, optimization.ErrCapabilityExpired) || calls != 1 {
		t.Fatalf("expired err=%v calls=%d", err, calls)
	}
}

// 훅 오류 → ErrExternalCommitFailed, rollback(버전 불변).
func TestA216HookErrorRollsBackAsExternalCommitFailed(t *testing.T) {
	clk := clock.NewFake(time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC))
	store := openStore(t, filepath.Join(t.TempDir(), "optimization.db"), clk, optimization.Evidence{})
	before := a216Version(t, store)
	preview := a216Preview(t, store, "BALANCED")
	clk.Advance(3 * time.Second)
	cause := errors.New("config disk full")
	_, err := store.Apply(context.Background(), optimization.ApplyRequest{Capability: preview.Capability, Confirmed: true,
		BeforeCommit: func(optimization.Snapshot) error { return cause }})
	if !errors.Is(err, optimization.ErrExternalCommitFailed) || !errors.Is(err, cause) {
		t.Fatalf("hook failure err=%v, want ErrExternalCommitFailed wrapping the cause", err)
	}
	if errors.Is(err, optimization.ErrCommitAfterExternal) {
		t.Fatalf("hook failure was reported as a commit failure: %v", err)
	}
	if got := a216Version(t, store); got != before {
		t.Fatalf("version moved %d → %d after the hook failed", before, got)
	}
}

// 3b: 훅 성공 뒤 commit 실패(훅 안에서 요청 ctx 취소로 주입) → ErrCommitAfterExternal, 이력 불변.
func TestA216CommitFailureAfterTheHookIsCommitAfterExternal(t *testing.T) {
	clk := clock.NewFake(time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC))
	store := openStore(t, filepath.Join(t.TempDir(), "optimization.db"), clk, optimization.Evidence{})
	before := a216Version(t, store)
	preview := a216Preview(t, store, "BALANCED")
	clk.Advance(3 * time.Second)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, err := store.Apply(ctx, optimization.ApplyRequest{Capability: preview.Capability, Confirmed: true,
		BeforeCommit: func(optimization.Snapshot) error { cancel(); return nil }})
	if !errors.Is(err, optimization.ErrCommitAfterExternal) || errors.Is(err, optimization.ErrExternalCommitFailed) {
		t.Fatalf("commit after hook err=%v, want ErrCommitAfterExternal only", err)
	}
	if got := a216Version(t, store); got != before {
		t.Fatalf("version moved %d → %d although the commit failed", before, got)
	}
}

// 5b(결정적): 훅이 도는 동안 둘째 연결 풀의 다른 적용은 쓰기 잠금에 막혀 충돌로 끝나고 그 훅은 0 회.
// 훅이 CAS UPDATE(첫 쓰기) 앞에서 돌면 둘째 적용이 먼저 잠금을 잡아 성공하므로 이 시험이 실패함.
func TestA216HookRunsInsideTheWriteLock(t *testing.T) {
	clk := clock.NewFake(time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC))
	path := filepath.Join(t.TempDir(), "optimization.db")
	one := openStore(t, path, clk, optimization.Evidence{})
	two, err := optimization.Open(context.Background(), optimization.Options{
		Path: path, Registry: testRegistry(t), Clock: clk, Actor: "operator:test", BusyTimeout: 50 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = two.Close() })
	first := a216Preview(t, one, "BALANCED")
	second := a216Preview(t, two, "SAFE")
	clk.Advance(3 * time.Second)
	innerCalls := 0
	var innerErr error
	outerCalls := 0
	_, err = one.Apply(context.Background(), optimization.ApplyRequest{Capability: first.Capability, Confirmed: true,
		BeforeCommit: func(optimization.Snapshot) error {
			outerCalls++
			_, innerErr = two.Apply(context.Background(), optimization.ApplyRequest{Capability: second.Capability, Confirmed: true,
				BeforeCommit: func(optimization.Snapshot) error { innerCalls++; return nil }})
			return nil
		}})
	if err != nil || outerCalls != 1 {
		t.Fatalf("outer apply err=%v hook calls=%d", err, outerCalls)
	}
	if !errors.Is(innerErr, optimization.ErrVersionConflict) || innerCalls != 0 {
		t.Fatalf("inner apply err=%v hook calls=%d, want ErrVersionConflict and 0", innerErr, innerCalls)
	}
	if got := a216Version(t, one); got != 2 {
		t.Fatalf("version=%d, want 2 (one winner)", got)
	}
}
