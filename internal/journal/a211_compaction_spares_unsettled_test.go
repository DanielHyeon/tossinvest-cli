package journal

// a211 — 정비는 확정되지 않은 attempt 에 묶인 닫힌 포지션 행을 남김(design D1 · D2, 시험 D4 T1 · T2 · T3 · T9 · T10).
// 공유 헬퍼 insertAttempt(RECORDED 고정)는 건드리지 않고, 상태를 고르는 헬퍼를 이 파일에 따로 둠(design D4).

import (
	"context"
	"fmt"
	"reflect"
	"regexp"
	"testing"
)

// a211InsertAttempt 는 주문 번호 없는 PLACE attempt 하나를 원하는 상태로 직접 씀 — 상태 열에 CHECK 가 없으므로 모르는 문자열 · 빈 문자열도 들어감.
func a211InsertAttempt(t *testing.T, j *Journal, id, intentID, state string, no int) {
	t.Helper()
	if _, err := j.db.Exec(`INSERT INTO mutation_attempts (id, intent_id, kind, state, attempt_no, fingerprint, recorded_at)
		VALUES (?, ?, 'PLACE', ?, ?, 'fp', '2026-03-30T00:31:00Z')`, id, intentID, state, no); err != nil {
		t.Fatalf("insert attempt %s (%q): %v", id, state, err)
	}
}

// a211Case 는 닫힌 포지션 하나의 무장 행과 그 intent 의 attempt 상태들임. intent=false 면 intent 행 · attempt 모두 없음.
type a211Case struct {
	tag    string
	intent bool
	states []string
	orders []string // states 와 같은 순서의 브로커 주문 번호 — 빈 값 · 범위 밖은 번호 없음(같은 intent 에 번호 있는 것 · 없는 것을 섞으려고 attempt 별로 줌)
	target bool     // 정비가 비워야 하면 true(손으로 정한 정답 — 술어 SQL 을 쓰지 않음)
}

type a211Fixture struct {
	j    *Journal
	rows map[string]int64 // tag → 무장 행 id
	want map[int64]bool   // 무장 행 id → 대상 여부
}

// newA211Fixture 는 case 마다 포지션 하나를 열어 무장 행 하나를 쓰고, intent · attempt 를 붙인 뒤 닫음(CLOSED · completed=1).
// 무장 행 말고 그 포지션의 다른 행(OPENED)은 증거가 비어 있어 대상 · 비교 어느 쪽에도 들지 않음.
func newA211Fixture(t *testing.T, cases []a211Case) a211Fixture {
	t.Helper()
	j := exitFixture(t)
	f := a211Fixture{j: j, rows: map[string]int64{}, want: map[int64]bool{}}
	for i, c := range cases {
		pos := a206Position(t, j, "a211-"+c.tag, fmt.Sprintf("9%05d", i+1))
		intentID := "exit-a211-" + c.tag
		if _, _, err := a207Arm(t, j, pos, "obs-a211-"+c.tag, "67900", intentID); err != nil {
			t.Fatalf("arming %s: %v", c.tag, err)
		}
		if c.intent {
			insertIntent(t, j, intentID)
			for n, state := range c.states {
				attemptID := fmt.Sprintf("attempt-a211-%s-%d", c.tag, n+1)
				a211InsertAttempt(t, j, attemptID, intentID, state, n+1)
				if n < len(c.orders) && c.orders[n] != "" {
					if _, err := j.db.Exec(`UPDATE mutation_attempts SET broker_order_id=? WHERE id=?`,
						c.orders[n], attemptID); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
		a206Close(t, j, pos)
		id := a207RowOf(t, j, intentID).id
		f.rows[c.tag], f.want[id] = id, c.target
	}
	return f
}

// a211Control 은 정비가 실제로 돌았음을 보이는 대조 행임 — intent 행이 없는 닫힌 포지션 행은 a206 처럼 대상(실측 26,022 행의 모양).
var a211Control = a211Case{tag: "control-no-intent", target: true}

// a211Plan 은 읽기 전용 연결의 dry-run 집계임.
func a211Plan(t *testing.T, j *Journal) ExitEvidenceCompaction {
	t.Helper()
	ro, err := OpenReadOnly(context.Background(), ReadOnlyOptions{Path: j.Path()})
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	plan, err := ro.ExitEvidenceCompactionPlan(context.Background())
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	return plan
}

// a211CompactAndCheck 는 정비를 적용하고, 대상이 아닌 무장 행은 증거 바이트 그대로 · 대상 행은 20 열 모두 NULL 인지 봄.
func a211CompactAndCheck(t *testing.T, f a211Fixture) {
	t.Helper()
	targets := 0
	for _, target := range f.want {
		if target {
			targets++
		}
	}
	before := a206Evidence(t, f.j.db)
	report, err := f.j.CompactClosedExitEvidence(context.Background())
	if err != nil {
		t.Fatalf("CompactClosedExitEvidence: %v", err)
	}
	after := a206Evidence(t, f.j.db)
	for tag, id := range f.rows {
		if a206AllNull(before[id]) {
			t.Fatalf("fixture: row %s (%d) has no evidence before the compaction", tag, id)
		}
		switch {
		case f.want[id] && !a206AllNull(after[id]):
			t.Errorf("row %s: want it emptied (settled attempts only, no order), evidence kept", tag)
		case !f.want[id] && !reflect.DeepEqual(after[id], before[id]):
			t.Errorf("row %s: an unsettled, unknown or missing attempt may still become CONFIRMED, but its evidence was emptied", tag)
		}
	}
	if report.Targets != int64(targets) || report.Emptied != int64(targets) {
		t.Errorf("report targets=%d emptied=%d, want %d (only the rows whose attempts are all settled)",
			report.Targets, report.Emptied, targets)
	}
}

// T1 — 확정될 수 있는 상태 다섯 각각, 주문 번호 없는 attempt 에 묶인 닫힌 포지션 행은 대상이 아님.
func TestA211UnsettledAttemptsKeepTheirEvidence(t *testing.T) {
	cases := []a211Case{a211Control}
	for _, state := range []AttemptState{StateRecorded, StateDispatchStarted, StateAcked, StateInDoubt, StateUnresolvedInDoubt} {
		cases = append(cases, a211Case{tag: string(state), intent: true, states: []string{string(state)}})
	}
	a211CompactAndCheck(t, newA211Fixture(t, cases))
}

// T2 — 한 intent 에 해소(FAILED_CONFIRMED)와 미해소(UNRESOLVED_IN_DOUBT)가 섞이면 하나라도 미해소라서 남김.
func TestA211AMixedIntentWithAnUnsettledAttemptIsKept(t *testing.T) {
	a211CompactAndCheck(t, newA211Fixture(t, []a211Case{a211Control,
		{tag: "mixed", intent: true, states: []string{string(StateFailedConfirmed), string(StateUnresolvedInDoubt)}},
	}))
}

// T3 — 모르는 상태 문자열과 빈 문자열은 해소로 보지 않음(허용 목록 — 모르는 것은 남김).
func TestA211UnknownAttemptStatesAreKept(t *testing.T) {
	a211CompactAndCheck(t, newA211Fixture(t, []a211Case{a211Control,
		{tag: "future", intent: true, states: []string{"FUTURE_STATE"}},
		{tag: "empty", intent: true, states: []string{""}},
	}))
}

// T10 — intent 행은 있는데 attempt 가 0 이면 남김(발의 중일 수 있음). 생산 코드는 Prepare 한 트랜잭션에서 둘을 같이 쓰므로
// 이 모양을 못 만듦 — 그래서 원시 INSERT 픽스처임(design D2 (나), 방어 조건).
func TestA211AnIntentWithoutAttemptsIsKept(t *testing.T) {
	a211CompactAndCheck(t, newA211Fixture(t, []a211Case{a211Control,
		{tag: "no-attempt", intent: true},
	}))
}

// T9 — dry-run 집계도 같은 술어를 씀: T1 · T2 · T3 · T10 의 행을 대상으로 세지 않음.
func TestA211DryRunDoesNotCountSparedRows(t *testing.T) {
	cases := []a211Case{a211Control,
		{tag: "mixed", intent: true, states: []string{string(StateFailedConfirmed), string(StateUnresolvedInDoubt)}},
		{tag: "future", intent: true, states: []string{"FUTURE_STATE"}},
		{tag: "empty", intent: true, states: []string{""}},
		{tag: "no-attempt", intent: true},
	}
	for _, state := range []AttemptState{StateRecorded, StateDispatchStarted, StateAcked, StateInDoubt, StateUnresolvedInDoubt} {
		cases = append(cases, a211Case{tag: string(state), intent: true, states: []string{string(state)}})
	}
	f := newA211Fixture(t, cases)
	if plan := a211Plan(t, f.j); plan.Targets != 1 {
		t.Fatalf("dry-run targets = %d, want 1 (the control row only)", plan.Targets)
	}
}

// T4 — 회귀: 해소 상태만(주문 번호 없는 CONFIRMED · NOT_DISPATCHED · FAILED_CONFIRMED, 섞인 둘 포함)이면 여전히 대상이고,
// intent 행이 없는 행(대조 행)도 대상임 — 술어가 대상을 줄이기만 하되 정비의 목적은 남음.
func TestA211SettledAttemptsWithoutAnOrderAreStillCompacted(t *testing.T) {
	cases := []a211Case{a211Control,
		{tag: "settled-mix", intent: true, states: []string{string(StateFailedConfirmed), string(StateNotDispatched)}, target: true},
	}
	for _, state := range []AttemptState{StateConfirmed, StateNotDispatched, StateFailedConfirmed} {
		cases = append(cases, a211Case{tag: string(state), intent: true, states: []string{string(state)}, target: true})
	}
	f := newA211Fixture(t, cases)
	if plan := a211Plan(t, f.j); plan.Targets != int64(len(cases)) {
		t.Fatalf("dry-run targets = %d, want %d", plan.Targets, len(cases))
	}
	a211CompactAndCheck(t, f)
}

// T5 — 구조: 술어 SQL 의 해소 상태 리터럴 집합이 attempt 전이 표에서 나가는 간선이 없는(nil) 상태 집합과 같음.
// 전이 표에 상태가 늘거나 간선이 바뀌거나, 리터럴을 손으로 고치면 여기서 어긋남이 드러남(UNRESOLVED_IN_DOUBT 는 간선이 있어 빠짐).
func TestA211SettledStateLiteralsMatchTheTransitionTable(t *testing.T) {
	lists := regexp.MustCompile(`m\.state NOT IN \(([^)]*)\)`).FindAllStringSubmatch(a206TargetSQL, -1)
	if len(lists) != 1 {
		t.Fatalf("a206TargetSQL has %d `m.state NOT IN (...)` lists, want exactly 1", len(lists))
	}
	literals := map[string]bool{}
	for _, lit := range regexp.MustCompile(`'([^']*)'`).FindAllStringSubmatch(lists[0][1], -1) {
		literals[lit[1]] = true
	}
	settled := map[string]bool{}
	for state, next := range transitionTable {
		if next == nil {
			settled[string(state)] = true
		}
	}
	if !reflect.DeepEqual(literals, settled) {
		t.Fatalf("settled literals %v, transition table states without an edge %v — they must be the same set", literals, settled)
	}
	if literals[string(StateUnresolvedInDoubt)] {
		t.Fatal("UNRESOLVED_IN_DOUBT can still become CONFIRMED and must not be listed as settled")
	}
}

// 브로커 절 — 해소 상태라도 주문 번호를 가진 attempt 가 하나라도 있는 intent 의 행은 콘솔 orders 가 연결하므로 남김(번호 있는 attempt
// 하나만인 경우와, 번호 없는 해소 attempt 와 섞인 경우 둘 다).
// a206 L 픽스처는 같은 intent 에 RECORDED attempt 를 함께 두어 상태 절이 먼저 걸리므로, 브로커 절 하나만 지키는 시험이 따로 필요함
// (gstack 1회차 지적 1 — 그 절을 지워도 다른 시험이 모두 통과했음).
func TestA211ASettledAttemptWithABrokerOrderKeepsItsEvidence(t *testing.T) {
	f := newA211Fixture(t, []a211Case{a211Control,
		{tag: "confirmed-order", intent: true, states: []string{string(StateConfirmed)}, orders: []string{"broker-a211-c"}},
		{tag: "failed-order", intent: true, states: []string{string(StateFailedConfirmed)}, orders: []string{"broker-a211-f"}},
		{tag: "not-dispatched-order", intent: true, states: []string{string(StateNotDispatched)}, orders: []string{"broker-a211-n"}},
		// 섞인 intent — 번호 있는 CONFIRMED 하나 + 번호 없는 해소 attempt 하나. 「모든 attempt 가 번호를 가짐」 같은 집계형 절은 이 행을
		// 대상으로 잘못 넣음(gstack 2회차 · 변이 M12).
		{tag: "mixed-order", intent: true, states: []string{string(StateConfirmed), string(StateNotDispatched)},
			orders: []string{"broker-a211-m", ""}},
	})
	if plan := a211Plan(t, f.j); plan.Targets != 1 {
		t.Fatalf("dry-run targets = %d, want 1 (the control row only — rows with a broker order are linked)", plan.Targets)
	}
	a211CompactAndCheck(t, f)
}
