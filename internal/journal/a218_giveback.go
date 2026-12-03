package journal

// a218 design D5 — 추적 하한 뒤의 눌림 첫 통과 기록(정보성 동반 표, 스키마 v38).
//
// # 단일 writer 불변식의 예외(journal.go:170-174 의 「single-writer … one connection」)
//
// 그 불변식은 판정 · 체결 쓰기의 직렬화(BEGIN IMMEDIATE → commit → submit)를 위한 것임. 눌림 기록은 그 밖의 쓰기 하나뿐이고 판정 ·
// 발의에 아무 영향이 없으므로, 판정 연결을 쓰지 않고 같은 저널 파일에 **전용 핸들**을 따로 엶:
//   - SetMaxOpenConns(1) · 같은 _txlock=immediate · busy_timeout = 50 ms — 다른 쓰기가 잠금을 쥐면 50 ms 만 기다리고 그 주기를 버림.
//     (context 기한은 SQLite busy 대기를 끊지 못함 — analysis/experiments/d5_busy_deadline_probe.*, 250 ms 기한이 4.5 s 뒤에 돌아옴.)
//   - 판정 연결의 busy_timeout(5 s)은 그대로 — 연결 단위 PRAGMA 를 바꾸지 않음(되돌림이 빠지면 판정 tx 가 경합마다 실패하므로 기각).
//   - 잠금은 INSERT 몇 줄 동안만 쥠(그동안 판정 tx 는 기존 busy 5 s 안에서 기다림). tx 는 defer 롤백 — 패닉 중에도 잠금이 풀림.
// 핸들 수명은 엔진 저널과 같음(엔진 Context 가 토글이 참일 때만 열고 Close 에서 닫음).

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// GivebackBusyTimeout 은 눌림 기록 전용 핸들의 busy 대기 상한임(design D5 — 손절 루프가 기록 때문에 기다리지 않게).
const GivebackBusyTimeout = 50 * time.Millisecond

// schemaV38 은 눌림 첫 통과 표를 더함. 기존 표 · 색인 무편집. 「처음 지남」 은 PK 가 보장함 — 재편입(READOPT)은 같은 instance_seq 에서
// lifecycle_generation 만 올리므로 그것까지 키에 넣음(r1 P2-3). 쓰기는 그 PK 충돌만 DO NOTHING. 롤백 이미지(v37 이하)는 이 저널을 ErrSchemaTooNew 로 거부함(백업 복원 필요).
const schemaV38 = `
CREATE TABLE exit_giveback_marks (
	position_id          TEXT NOT NULL,
	instance_seq         INTEGER NOT NULL,
	lifecycle_generation INTEGER NOT NULL CHECK (lifecycle_generation >= 1),
	threshold_bp         INTEGER NOT NULL CHECK (threshold_bp IN (50,100,150,200)),
	high_water           TEXT NOT NULL,
	observed_price       TEXT NOT NULL,
	observed_at          TEXT NOT NULL,
	PRIMARY KEY (position_id, instance_seq, lifecycle_generation, threshold_bp)
) STRICT;
`

// GivebackMark 는 눌림 임계 하나의 첫 통과임 — 그때의 고점(watermark)과 관측가 · 관측 시각.
type GivebackMark struct {
	PositionID          string
	InstanceSeq         int64
	LifecycleGeneration int64
	ThresholdBP         int
	HighWater           string
	ObservedPrice       string
	ObservedAt          time.Time
}

// GivebackMarks 는 눌림 기록 전용 핸들임(파일 머리의 단일 writer 예외).
type GivebackMarks struct {
	db *sql.DB
	// beforeCommit 은 시험이 커밋 직전 패닉 · 오류를 끼우는 자리임(생산 nil).
	beforeCommit func()
}

// OpenGivebackMarks 는 저널 파일에 전용 핸들을 엶(연결 하나, busy 50 ms). 저널이 이미 연 파일만 대상 — 스키마를 만들거나 옮기지 않음.
func OpenGivebackMarks(ctx context.Context, path string) (*GivebackMarks, error) {
	db, err := sql.Open("sqlite", dsn(path, GivebackBusyTimeout))
	if err != nil {
		return nil, fmt.Errorf("journal: opening the give-back handle: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("journal: connecting the give-back handle: %w", err)
	}
	return &GivebackMarks{db: db}, nil
}

// Record 는 이번 주기의 눌림 첫 통과를 한 tx 로 씀. 이미 있는 임계(PK 충돌)만 건너뛰어 처음 값을 유지하고, CHECK 위반 같은 다른 제약
// 오류는 오류로 돌려줌(구현 리뷰 r1 P3-3 — INSERT OR IGNORE 는 CHECK 위반도 조용히 버림). 실패면 아무것도 안 남음.
func (g *GivebackMarks) Record(ctx context.Context, marks []GivebackMark) error {
	tx, err := g.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("journal: recording give-back marks: %w", err)
	}
	committed := false
	defer func() {
		// 오류 · 패닉 어느 쪽이든 커밋 안 된 tx 는 여기서 롤백 — 잠금이 남으면 판정 tx 가 busy 5 s 를 기다림.
		if !committed {
			_ = tx.Rollback()
		}
	}()
	for _, m := range marks {
		if _, err := tx.ExecContext(ctx, `INSERT INTO exit_giveback_marks
			(position_id, instance_seq, lifecycle_generation, threshold_bp, high_water, observed_price, observed_at)
			VALUES (?,?,?,?,?,?,?)
			ON CONFLICT(position_id, instance_seq, lifecycle_generation, threshold_bp) DO NOTHING`, m.PositionID, m.InstanceSeq, m.LifecycleGeneration, m.ThresholdBP, m.HighWater,
			m.ObservedPrice, RFC3339(m.ObservedAt)); err != nil {
			return fmt.Errorf("journal: recording give-back marks: %w", err)
		}
	}
	if g.beforeCommit != nil {
		g.beforeCommit()
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("journal: recording give-back marks: %w", err)
	}
	committed = true
	return nil
}

// GivebackFailureClass 는 기록 실패의 종류를 고정 낱말로 돌려줌(gstack 리뷰 P3-1 — 실패 줄의 진단 필드, 가격 · 수량 · 계좌 원문 없음):
// canceled(ctx 취소 · 기한) · busy(다른 연결이 잠금을 쥠 — 50 ms 대기 뒤 포기) · check(제약 위반 — 임계 밖 값 등) · io(그 밖 전부 —
// 닫힌 핸들 · 디스크 · 읽기 전용). 드라이버 오류는 문구로만 가름(modernc sqlite 의 표준 문구 — 코드 의존을 들이지 않음).
func GivebackFailureClass(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return "canceled"
	}
	text := err.Error()
	switch {
	case strings.Contains(text, "SQLITE_BUSY"), strings.Contains(text, "database is locked"), strings.Contains(text, "SQLITE_LOCKED"):
		return "busy"
	case strings.Contains(text, "constraint failed"):
		return "check"
	default:
		return "io"
	}
}

// Close 는 전용 핸들을 닫음.
func (g *GivebackMarks) Close() error { return g.db.Close() }
