package journal

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/clock"
)

// openTestJournal opens a journal in an isolated temp directory with the
// filesystem guard satisfied by an injected prober. Every test in this package
// goes through it so no test ever touches the developer's real data directory.
func openTestJournal(t *testing.T) *Journal {
	t.Helper()
	return openTestJournalAt(t, filepath.Join(t.TempDir(), "journal.db"))
}

func openTestJournalAt(t *testing.T, path string) *Journal {
	t.Helper()
	j, err := Open(context.Background(), Options{
		Path:     path,
		Clock:    clock.NewFake(time.Date(2026, 3, 30, 0, 30, 0, 0, time.UTC)),
		FSProber: FixedFSProber(FSInfo{Name: "ext4", Magic: MagicExt}),
	})
	if err != nil {
		t.Fatalf("Open(%s): %v", path, err)
	}
	t.Cleanup(func() {
		if err := j.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return j
}

// TestOpenAppliesDurabilityPragmas pins the connection settings the durability
// requirement depends on. A silently-missing pragma would make every later
// crash-safety claim false.
func TestOpenAppliesDurabilityPragmas(t *testing.T) {
	j := openTestJournal(t)
	ctx := context.Background()

	var journalMode string
	if err := j.db.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journalMode); err != nil {
		t.Fatal(err)
	}
	if !strings.EqualFold(journalMode, "wal") {
		t.Errorf("journal_mode = %q, want wal", journalMode)
	}

	var synchronous int
	if err := j.db.QueryRowContext(ctx, "PRAGMA synchronous").Scan(&synchronous); err != nil {
		t.Fatal(err)
	}
	if synchronous != 2 { // 2 = FULL
		t.Errorf("synchronous = %d, want 2 (FULL)", synchronous)
	}

	var foreignKeys int
	if err := j.db.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&foreignKeys); err != nil {
		t.Fatal(err)
	}
	if foreignKeys != 1 {
		t.Errorf("foreign_keys = %d, want 1", foreignKeys)
	}
}

// TestSchemaTablesAndColumns is the schema contract Phase 2's ledger import will
// read: stable primary keys, immutable intent fields, a preserved MutationAttempt
// history and lineage edges.
func TestSchemaTablesAndColumns(t *testing.T) {
	j := openTestJournal(t)
	ctx := context.Background()

	wantTables := []string{
		"alert_outbox",
		"attempt_transitions",
		"campaign_commands",
		"campaign_events",
		"campaign_legs",
		"campaign_order_watermarks",
		"decisions",
		// Schema v8 (add-net-rr-measurement, design D1): the entry verdict
		// observation. Analysis-only and self-contained — it is in this list
		// because the list is every table, not because the ledger import reads it.
		"entry_decision_observations",
		"execution_corrections",
		"exit_events",
		// Schema v38 (a218 D5): 추적 하한 뒤 눌림 첫 통과 기록 — 정보성 동반 표, 판정 tx 밖에서만 씀.
		"exit_giveback_marks",
		"exit_snapshot_quarantines",
		"exit_states",
		"fill_events",
		"fill_snapshots",
		"flatten_sagas",
		"flatten_steps",
		"intents",
		"legacy_fill_event_bindings",
		"lineage_edges",
		"mutation_attempts",
		"operating_modes",
		"position_adjustments",
		"position_adoptions",
		"position_campaign_claims",
		"position_campaigns",
		"position_policy_events",
		"position_policy_lifecycles",
		// a217 (v37): REAPPLY 감사 동반 표 — 기존 position_policy_events 무편집(design M7).
		"position_policy_reapply_events",
		"position_projection_versions",
		"positions",
		"protection_mutation_attempts",
		"protection_sagas",
		"reconcile_states",
		"risk_bucket_broker_zero_observations",
		// a066 5.5 (v35): 잠금 REAFFIRM 사건 · 운영자 해제 기록. append-only.
		"risk_bucket_entry_loss_lock_events",
		"risk_bucket_entry_loss_lock_releases",
		// a066 5.5 (v33): horizon×market 진입 손실 잠금 이력. append-only.
		"risk_bucket_entry_loss_locks",
		"risk_bucket_events",
		"risk_bucket_fill_actual_evidence",
		"risk_bucket_fill_allocations",
		"risk_bucket_fill_allocations_v22",
		"risk_bucket_fills",
		"risk_bucket_fills_v22",
		"risk_bucket_final_decisions",
		// a066 5.5 (v35): RISK_OVERAGE latch 운영자 해제 기록. append-only.
		"risk_bucket_latch_releases",
		"risk_bucket_order_reservations",
		"risk_bucket_orders",
		"risk_bucket_orders_v22",
		"risk_bucket_owner_release_receipts",
		"risk_bucket_owners",
		"risk_bucket_policies",
		// a066 5.6.1 (v34): 예약 가격 정책 record — (key, record digest) 불변.
		"risk_bucket_policy_records",
		"risk_bucket_reservations",
		"risk_bucket_scope_latches",
		"risk_bucket_snapshots",
		"risk_bucket_state_snapshots",
		"risk_reservations",
		"schema_meta",
		"scoped_execution_corrections",
		"scoped_fill_snapshots",
		"scoped_lineage_edges",
		"spent_nonces",
		"strategy_attempt_lineage",
		"strategy_attempt_refusals",
		"strategy_decision_lineage",
		"strategy_dispatch_leases",
		"strategy_dispatch_market_authorities",
		"strategy_dispatch_outcomes",
		"strategy_dispatch_owner_current",
		"strategy_dispatch_owner_epochs",
		"strategy_execution_lineage",
		"strategy_first_leg_bindings",
		// a112 5.3.3: 레인의 신규 진입 잠금과 그 복구. 둘 다 append-only 이고
		// 복구는 엄격히 더 큰 서명 활성화 세대를 요구한다.
		"strategy_lane_latch_recoveries",
		"strategy_lane_latches",
		"strategy_weekly_first_leg_bindings",
		"strategy_weekly_market_reservations",
		"strategy_weekly_reservation_lifecycle_receipts",
		"strategy_weekly_reservation_receipts",
		"strategy_weekly_reservation_scopes",
		"trade_outcomes",
	}
	rows, err := j.db.QueryContext(ctx,
		`SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	var gotTables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		gotTables = append(gotTables, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	rows.Close()
	if strings.Join(gotTables, ",") != strings.Join(wantTables, ",") {
		t.Fatalf("tables = %v, want %v", gotTables, wantTables)
	}

	wantColumns := map[string][]string{
		"position_campaigns": {
			"account_ref", "actual_position_generation", "created_at", "decision_id",
			"effective_stop", "entry_blocked", "evidence_digest", "expected_position_generation",
			"expected_position_version", "id", "lane_id", "lane_version", "market",
			"prospective_token", "state", "stop_candidate", "stop_candidate_observed_at",
			"stop_candidate_policy", "stop_candidate_source", "stop_candidate_valid", "stop_observed_at",
			"stop_policy", "stop_selected_from", "stop_source", "symbol", "updated_at", "version",
		},
		"position_campaign_claims": {
			"account_ref", "actual_position_generation", "campaign_id", "created_at", "market",
			"position_generation", "position_version", "prospective_token", "symbol", "updated_at", "version",
		},
		"position_projection_versions": {
			"account_ref", "generation", "market", "position_id", "state", "symbol", "updated_at", "version",
		},
		"campaign_legs": {
			"campaign_id", "created_at", "filled_quantity", "intent_id", "plan_id", "requested_quantity",
			"residual_quantity", "sequence", "state", "updated_at", "version",
		},
		"campaign_order_watermarks": {
			"account_ref", "attempt_id", "campaign_id", "carry_baseline", "created_at", "cumulative_filled", "decision_id",
			"intent_id", "last_observation_id", "leg_sequence", "lineage_ambiguous", "market", "order_id",
			"predecessor_order_id", "remaining_quantity", "requested_cap", "side", "symbol", "terminal", "trading_day", "updated_at",
		},
		"campaign_commands": {
			"campaign_id", "command_key", "command_kind", "recorded_at", "request_digest",
			"result_error", "result_sequence", "result_version",
		},
		"campaign_events": {
			"attempt_id", "campaign_id", "campaign_state", "campaign_version", "carry_baseline",
			"command_key", "command_kind", "cumulative_quantity", "delta_quantity", "effective_stop",
			"entry_blocked", "event_kind", "expected_position_generation", "intent_id", "leg_filled_quantity",
			"leg_requested_quantity", "leg_residual_quantity", "leg_sequence", "leg_state", "order_id",
			"order_lineage_ambiguous", "order_remaining_quantity", "order_terminal", "plan_id", "position_generation", "predecessor_order_id", "projection_digest", "prospective_token",
			"recorded_at", "request_digest", "requested_cap", "sequence", "stop_observed_at",
			"stop_policy", "stop_source",
		},
		"intents": {
			"account_ref", "created_at", "currency", "fingerprint", "id", "market",
			"notes", "order_type", "price", "quantity", "side", "source", "symbol",
			"time_in_force", "trading_day",
		},
		// Schema v5 (extend-execution-contract task 0.1) extends the attempt with
		// its decision, the idempotency key it claimed and the exact bytes a
		// replay may resend.
		"mutation_attempts": {
			"account_ref", "attempt_no", "broker_order_id", "client_order_id",
			"decision_id", "detail", "dispatch_started_at", "fingerprint",
			"generation", "id", "intent_id", "kind", "last_replay_at", "reason_code",
			"recorded_at", "replay_count", "safety_class", "serializer_version",
			"settled_at", "state", "target_order_id", "wire_body",
		},
		"attempt_transitions": {
			"at", "attempt_id", "detail", "from_state", "id", "reason_code", "to_state",
		},
		"lineage_edges": {
			"attempt_id", "child_order_id", "created_at", "id", "intent_id",
			"parent_filled_quantity", "parent_order_id", "relation",
			"requested_quantity",
		},
		"scoped_lineage_edges": {
			"account_ref", "attempt_id", "child_order_id", "created_at", "id", "intent_id",
			"market", "parent_filled_quantity", "parent_order_id", "relation",
			"requested_quantity", "side", "symbol", "trading_day",
		},
		// Schema v2 (task 3.2): the cumulative-snapshot fill ledger.
		// filled_amount is v5: without a previous amount, an amount-only
		// execution correction cannot be detected.
		"fill_snapshots": {
			"account_ref", "average_price", "broker_visible_at", "committed_at", "detail",
			"fail_closed", "filled_amount", "filled_quantity", "market", "observed_at",
			"order_id", "quantity", "reason_code", "side", "state", "symbol", "terminal",
			"trading_day",
		},
		"scoped_fill_snapshots": {
			"account_ref", "average_price", "broker_visible_at", "committed_at", "detail",
			"fail_closed", "filled_amount", "filled_quantity", "market", "observed_at",
			"order_id", "quantity", "reason_code", "side", "state", "symbol", "terminal",
			"trading_day",
		},
		"fill_events": {
			"account_ref", "average_price", "broker_visible_at", "committed_at",
			"cumulative_quantity", "delta_quantity", "id", "market", "order_id", "side",
			"symbol", "trading_day",
		},
		"legacy_fill_event_bindings": {
			"account_ref", "fill_event_id", "market", "order_id", "side", "symbol",
			"trading_day",
		},
		// Schema v4 (task 4.4): the flatten saga's durable plan.
		"flatten_sagas": {
			"account_ref", "detail", "dry_run", "finished_at", "id", "operator",
			"phase", "reason", "started_at", "updated_at",
		},
		"flatten_steps": {
			"attempt_id", "created_at", "currency", "detail", "id", "intent_id",
			"kind", "market", "price", "quantity", "reason_code", "saga_id", "side",
			"state", "symbol", "target_order_id", "updated_at",
		},
		// Schema v3 (task 4.3): the durable alert outbox.
		// The four claim_* columns arrive with schema v31 (a099): the delivery
		// lease that decides which of two senders owns a row.
		"alert_outbox": {
			"acknowledged_at", "acknowledged_by", "attempts", "body",
			"claim_expires_at", "claim_token", "claimed_at", "claimed_by",
			"created_at", "delivered_at", "event_key", "event_type", "id",
			"last_attempt_at", "last_error", "payload", "severity", "state", "title",
		},
		// Schema v5 (extend-execution-contract task 0.1): the decision contract,
		// what it reserved, what it consumed, and the two records that keep the
		// broker's picture and ours reconcilable. design.md D9 is the normative
		// table; execution_contract_test.go pins the constraints.
		"decisions": {
			"account_ref", "client_order_id", "expires_at", "generation", "id",
			"issued_at", "limits_json", "nonce", "preimage_kind", "risk_hash",
			"risk_preimage", "safety_class", "strategy_binding_version",
		},
		"risk_reservations": {
			"account_ref", "amount", "attempt_id", "currency", "decision_id", "id",
			"kind", "release_reason", "released_at", "snapshot_as_of", "state",
			"trading_day",
		},
		"spent_nonces": {
			"consumed_at", "decision_id", "nonce",
		},
		"reconcile_states": {
			"account_ref", "broker_zero_observation_digest", "broker_zero_observation_id", "cause",
			"entered_at", "evidence", "id", "release_cause", "released_at", "scope_market", "symbol",
		},
		"risk_bucket_broker_zero_observations": {
			"account_ref", "actual_position_generation", "broker_as_of", "broker_quantity", "build_version",
			"capability_version", "market", "observation_id", "official_source", "payload_digest",
			"position_adjustment_digest", "position_adjustment_id", "position_id", "position_version",
			"reconcile_state_id", "record_digest", "recorded_at", "source_version", "symbol",
		},
		"risk_bucket_owner_release_receipts": {
			"account_ref", "actual_generation", "campaign_id", "campaign_version", "market", "observation_digest",
			"observation_id", "position_id", "position_version", "predecessor_event_sequence",
			"predecessor_state_digest", "prospective_generation", "reconcile_state_id", "release_digest",
			"release_event_id", "release_payload", "released_at", "symbol",
		},
		"strategy_dispatch_owner_epochs": {
			"acquired_at", "fencing_token", "owner_epoch", "owner_instance",
		},
		"strategy_dispatch_owner_current": {
			"acquired_at", "fencing_token", "owner_epoch", "owner_instance", "owner_key", "revision",
		},
		"strategy_dispatch_market_authorities": {
			"account_ref", "activation_digest", "activation_generation", "authority_id", "build_digest",
			"calendar_generation", "guardian_digest", "guardian_generation", "market", "protection_digest",
			"protection_generation", "protection_serial", "reconciliation_generation", "record_digest", "revision",
			"risk_policy_digest", "risk_policy_generation", "symbol", "updated_at",
		},
		"strategy_dispatch_leases": {
			"account_ref", "authority_digest", "authority_revision", "broker_order_id", "campaign_id", "candidate_id",
			"created_at", "disposition", "evidence_digest", "expires_at", "fencing_token", "guardian_decision_id",
			"issued_at", "lane_id", "lane_version", "lease_digest", "lease_id", "leg_id", "market", "operation_id",
			"outcome_code", "outcome_observed_at", "owner_epoch", "query_digest", "refusal_code", "revision",
			"risk_reservation_id", "router_id", "router_version", "state", "symbol", "transport_started_at", "updated_at",
		},
		"strategy_dispatch_outcomes": {
			"broker_order_id", "expected_revision", "from_disposition", "from_state", "lease_id", "next_revision",
			"observed_at", "operation_identity", "outcome_id", "query_digest", "record_digest", "to_disposition",
			"to_state", "transition_code",
		},
		"strategy_first_leg_bindings": {
			"account_ref", "aggregate_reservation_id", "attempt_id", "campaign_id", "candidate_id",
			"created_at", "decision_id", "entry_decision_identity", "evidence_digest", "lane_id",
			"lane_version", "leg_plan_id", "leg_sequence", "market", "prospective_token", "q_final",
			"record_digest", "request_digest", "router_id", "router_version", "symbol",
		},
		"execution_corrections": {
			"account_ref", "cumulative_qty", "id", "new_avg_price",
			"new_filled_amount", "observed_at", "order_id", "prev_avg_price",
			"prev_filled_amount",
		},
		"scoped_execution_corrections": {
			"account_ref", "cumulative_qty", "id", "market", "new_avg_price",
			"new_filled_amount", "observed_at", "order_id", "prev_avg_price",
			"prev_filled_amount", "side", "symbol", "trading_day",
		},
		// Schema v7 (adopt-external-positions design A1): the adoption record and
		// the one nullable column that points at it. `adoption_id` is listed here
		// because a golden column list is how a set-once column stops being
		// quietly widened — adding a second reference column would show up as a
		// diff in this literal.
		"position_adoptions": {
			"cost_basis", "cost_basis_src", "exit_policy_id", "id", "market", "observed_at",
			"observed_price", "preimage_digest", "quantity", "symbol", "synthetic_stop",
		},
		"positions": {
			"account_ref", "adoption_id", "avg_price", "closed_at", "entry_decision_id",
			"id", "instance_seq", "market", "opened_at", "quantity", "state", "symbol",
		},
		"protection_sagas": {
			"account_ref", "attempt_id", "broker_id", "client_order_id", "generation",
			"last_event_fingerprint", "last_event_kind", "market", "pending_quantity",
			"pending_trigger", "previous_broker_id", "profile", "quantity", "reconcile_reason",
			"revision", "saga_id", "state", "symbol", "trigger", "updated_at",
		},
		"protection_mutation_attempts": {
			"attempt_id", "canonical_body", "created_at", "generation", "kind", "result_broker_id",
			"saga_id", "serializer_version", "state", "target_broker_id", "updated_at",
		},
	}
	for table, want := range wantColumns {
		got := tableColumns(t, j, table)
		sort.Strings(got)
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("%s columns =\n  %v\nwant\n  %v", table, got, want)
		}
	}
}

func tableColumns(t *testing.T, j *Journal, table string) []string {
	t.Helper()
	rows, err := j.db.QueryContext(context.Background(),
		"SELECT name FROM pragma_table_info(?)", table)
	if err != nil {
		t.Fatalf("pragma_table_info(%s): %v", table, err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		out = append(out, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 {
		t.Fatalf("table %s has no columns (missing table?)", table)
	}
	return out
}

// TestSchemaVersionRecorded verifies the version field and its mirror row.
func TestSchemaVersionRecorded(t *testing.T) {
	j := openTestJournal(t)
	ctx := context.Background()

	got, err := j.SchemaVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got != SchemaVersion {
		t.Fatalf("SchemaVersion() = %d, want %d", got, SchemaVersion)
	}

	var mirrored string
	if err := j.db.QueryRowContext(ctx,
		"SELECT value FROM schema_meta WHERE key = 'schema_version'").Scan(&mirrored); err != nil {
		t.Fatalf("schema_meta mirror row: %v", err)
	}
	if want := strconv.Itoa(SchemaVersion); mirrored != want {
		t.Fatalf("schema_meta.schema_version = %q, want %q", mirrored, want)
	}

	var createdAt string
	if err := j.db.QueryRowContext(ctx,
		"SELECT value FROM schema_meta WHERE key = 'created_at'").Scan(&createdAt); err != nil {
		t.Fatalf("created_at row: %v", err)
	}
	// The injected clock, not time.Now(), stamps the record.
	if createdAt != "2026-03-30T00:30:00Z" {
		t.Fatalf("created_at = %q, want the injected clock's instant", createdAt)
	}
}

// TestOpenIsIdempotent proves reopening an existing journal neither re-runs the
// migration destructively nor loses data.
func TestOpenIsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.db")
	first := openTestJournalAt(t, path)
	ctx := context.Background()

	insertIntent(t, first, "intent-1")
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	second := openTestJournalAt(t, path)
	var count int
	if err := second.db.QueryRowContext(ctx, "SELECT count(*) FROM intents").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("intents after reopen = %d, want 1", count)
	}
	v, err := second.SchemaVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if v != SchemaVersion {
		t.Fatalf("schema version after reopen = %d, want %d", v, SchemaVersion)
	}
}

// TestOpenRefusesNewerSchema is the forward-compatibility guard: a journal written
// by a newer TossOS must not be silently used by an older binary that would
// misread it.
func TestOpenRefusesNewerSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.db")
	j := openTestJournalAt(t, path)
	if _, err := j.db.ExecContext(context.Background(), "PRAGMA user_version = 99"); err != nil {
		t.Fatal(err)
	}
	if err := j.Close(); err != nil {
		t.Fatal(err)
	}

	_, err := Open(context.Background(), Options{
		Path:     path,
		FSProber: FixedFSProber(FSInfo{Name: "ext4", Magic: MagicExt}),
	})
	if !errors.Is(err, ErrSchemaTooNew) {
		t.Fatalf("Open on a newer schema: want ErrSchemaTooNew, got %v", err)
	}
	if err != nil && !strings.Contains(err.Error(), "99") {
		t.Errorf("refusal should name the found version: %v", err)
	}
}

// TestOpenRefusesForbiddenFilesystem proves the guard runs before any file is
// created: a rejected mount must leave nothing behind.
func TestOpenRefusesForbiddenFilesystem(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	path := filepath.Join(dir, "journal.db")

	_, err := Open(context.Background(), Options{
		Path:     path,
		FSProber: FixedFSProber(FSInfo{Name: "fuse/fuseblk", Magic: MagicFUSE}),
	})
	if !errors.Is(err, ErrFilesystemNotAllowed) {
		t.Fatalf("want ErrFilesystemNotAllowed, got %v", err)
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Fatalf("journal file must not be created on a refused filesystem (stat: %v)", statErr)
	}
	if _, statErr := os.Stat(dir); !os.IsNotExist(statErr) {
		t.Fatalf("data directory must not be created on a refused filesystem (stat: %v)", statErr)
	}
}

// TestOpenCreatesPrivateDataDir keeps the journal out of other users' reach: it
// holds the full order history of a live account.
func TestOpenCreatesPrivateDataDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data", "tossos")
	j := openTestJournalAt(t, filepath.Join(dir, "journal.db"))
	if j.Path() != filepath.Join(dir, "journal.db") {
		t.Fatalf("Path() = %q", j.Path())
	}

	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o700 {
		t.Fatalf("data dir permissions = %o, want 700", perm)
	}
	dbInfo, err := os.Stat(j.Path())
	if err != nil {
		t.Fatal(err)
	}
	if perm := dbInfo.Mode().Perm(); perm&0o077 != 0 {
		t.Fatalf("journal file permissions = %o, want no group/other access", perm)
	}
}

// TestOpenUsesDefaultPathFromEnv wires the env resolution into Open so the engine
// does not have to compute the path itself.
func TestOpenUsesDefaultPathFromEnv(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(EnvDataDir, dir)
	t.Setenv(EnvXDGDataHome, "")

	j, err := Open(context.Background(), Options{
		FSProber: FixedFSProber(FSInfo{Name: "ext4", Magic: MagicExt}),
	})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer j.Close()

	if want := filepath.Join(dir, DBFileName); j.Path() != want {
		t.Fatalf("Path() = %q, want %q", j.Path(), want)
	}
}

// TestForeignKeysRejectOrphanAttempt proves referential integrity is enforced, so
// an attempt can never exist without the immutable intent it came from.
func TestForeignKeysRejectOrphanAttempt(t *testing.T) {
	j := openTestJournal(t)
	_, err := j.db.ExecContext(context.Background(),
		`INSERT INTO mutation_attempts
		   (id, intent_id, kind, state, attempt_no, fingerprint, recorded_at)
		 VALUES ('a-1', 'missing-intent', 'PLACE', 'RECORDED', 1, 'fp', '2026-03-30T00:30:00Z')`)
	if err == nil {
		t.Fatal("insert with an unknown intent_id must violate the foreign key")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "foreign key") {
		t.Fatalf("want a foreign-key error, got %v", err)
	}
}

// TestStrictTablesRejectWrongType proves the STRICT table modifier is active.
//
// STRICT still performs lossless conversions (an INTEGER 10 into a TEXT column
// becomes '10'), so what it actually buys us is that no column is typeless and a
// value that cannot be converted is refused instead of stored as-is — here, text
// in the INTEGER attempt counter.
func TestStrictTablesRejectWrongType(t *testing.T) {
	j := openTestJournal(t)
	insertIntent(t, j, "intent-1")

	_, err := j.db.ExecContext(context.Background(),
		`INSERT INTO mutation_attempts
		   (id, intent_id, kind, state, attempt_no, fingerprint, recorded_at)
		 VALUES ('a-bad', 'intent-1', 'PLACE', 'RECORDED', 'many', 'fp', '2026-03-30T00:30:00Z')`)
	if err == nil {
		t.Fatal("STRICT table must reject a TEXT value in an INTEGER column")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "datatype mismatch") &&
		!strings.Contains(strings.ToLower(err.Error()), "cannot store") {
		t.Fatalf("want a STRICT datatype error, got %v", err)
	}
}

// TestLineageEdgeUniqueness keeps a replace relation recorded exactly once even if
// a resolution pass re-derives it.
func TestLineageEdgeUniqueness(t *testing.T) {
	j := openTestJournal(t)
	ctx := context.Background()
	insertIntent(t, j, "intent-1")
	insertAttempt(t, j, "attempt-1", "intent-1")

	insert := func() error {
		_, err := j.db.ExecContext(ctx,
			`INSERT INTO lineage_edges
			   (parent_order_id, child_order_id, relation, parent_filled_quantity,
			    requested_quantity, intent_id, attempt_id, created_at)
			 VALUES ('order-1', 'order-2', 'replaces', '3', '7', 'intent-1', 'attempt-1',
			         '2026-03-30T00:30:00Z')`)
		return err
	}
	if err := insert(); err != nil {
		t.Fatalf("first lineage edge: %v", err)
	}
	if err := insert(); err == nil {
		t.Fatal("duplicate (parent, child, relation) must violate the unique index")
	}
}

// TestSchemaIndexes verifies the lookup paths the IN_DOUBT resolution and fill
// detection loops depend on exist, so a resolution pass cannot degrade into a full
// table scan on a large journal.
func TestSchemaIndexes(t *testing.T) {
	j := openTestJournal(t)
	rows, err := j.db.QueryContext(context.Background(),
		`SELECT name FROM sqlite_master WHERE type='index' AND (name LIKE 'idx_%' OR name LIKE 'uq_%') ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	got := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		got[name] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"idx_campaign_order_identity",
		"idx_campaign_order_one_successor",
		"idx_campaign_order_scope_identity",
		"idx_position_campaign_active_scope",
		"idx_position_campaign_scope",
		"idx_intents_fingerprint",
		"idx_intents_symbol_day",
		"idx_attempts_state",
		"idx_attempts_intent",
		"idx_attempts_broker_order",
		"idx_exit_events_proposed_intent",
		"idx_transitions_attempt",
		"idx_lineage_child",
		"idx_lineage_parent",
		"idx_scoped_lineage_child",
		"idx_scoped_lineage_parent",
		"idx_fill_snapshots_symbol",
		"idx_fill_snapshots_terminal",
		"idx_fill_snapshots_scope",
		"idx_scoped_fill_snapshots_order",
		"idx_scoped_fill_snapshots_symbol",
		"idx_fill_events_order",
		"idx_fill_events_scope",
		"idx_fill_events_symbol",
		"idx_legacy_fill_event_bindings_order",
		"idx_scoped_corrections_order",
		// Schema v5: the decision contract's lookup paths — expiry sweeps,
		// per-account reservation sums, the restart sweep for orphaned holds and
		// the correction history of one order.
		"idx_decisions_account",
		"idx_decisions_expires",
		"idx_reservations_decision",
		"idx_reservations_attempt",
		"idx_reservations_held",
		"idx_spent_nonces_consumed",
		"idx_reconcile_account",
		"idx_reconcile_active_account_wide",
		"idx_reconcile_active_legacy_symbol",
		"idx_reconcile_active_market_symbol",
		"idx_corrections_order",
		"idx_strategy_dispatch_authority_market",
		"idx_strategy_dispatch_lease_market_state",
		"idx_strategy_dispatch_lease_owner",
		"idx_strategy_dispatch_lease_recovery",
		"idx_strategy_dispatch_outcome_lease",
		"uq_strategy_dispatch_account_broker_order",
	} {
		if !got[want] {
			t.Errorf("missing index %s (have %v)", want, keysOf(got))
		}
	}
}

func keysOf(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// insertIntent inserts a minimal valid intent row directly, so schema-level tests
// do not depend on the write API added by the durability task.
func insertIntent(t *testing.T, j *Journal, id string) {
	t.Helper()
	_, err := j.db.ExecContext(context.Background(),
		`INSERT INTO intents
		   (id, created_at, market, trading_day, account_ref, symbol, side, order_type,
		    time_in_force, quantity, price, currency, source, fingerprint, notes)
		 VALUES (?, '2026-03-30T00:30:00Z', 'us', '2026-03-30', 'acct-1', 'AAPL', 'BUY',
		         'LIMIT', 'DAY', '10', '200.5', 'USD', 'engine', 'fp-1', '')`, id)
	if err != nil {
		t.Fatalf("insert intent %s: %v", id, err)
	}
}

func insertAttempt(t *testing.T, j *Journal, id, intentID string) {
	t.Helper()
	_, err := j.db.ExecContext(context.Background(),
		`INSERT INTO mutation_attempts
		   (id, intent_id, kind, state, attempt_no, fingerprint, recorded_at)
		 VALUES (?, ?, 'PLACE', 'RECORDED', 1, 'fp-1', '2026-03-30T00:30:00Z')`, id, intentID)
	if err != nil {
		t.Fatalf("insert attempt %s: %v", id, err)
	}
}
