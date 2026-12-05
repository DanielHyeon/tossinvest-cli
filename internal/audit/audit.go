// Package audit is the append-only record of operational setting changes.
//
// WORKFLOW §0.5: "운영 설정(위험 한도·레인 ON/OFF·운영 모드) 변경은 audit 로그로
// 추적 가능해야 한다", and engine-safety restates it for the automation gate:
// before-value, after-value, time, subject.
//
// # Why a file and not the journal database
//
// The journal is the order record and it refuses to open on a filesystem where
// fsync is not trustworthy — which is correct for orders and wrong for an audit
// trail, because the situation where you most want to know who changed a limit is
// the one where the engine refused to start. A plain append-only JSONL file has
// no such precondition, can be read with `tail`, and survives a journal that has
// to be moved or rebuilt.
//
// # What "append-only" means here
//
// Every write is O_APPEND plus an fsync, and nothing in this package can update
// or delete a line. Rewriting history is not an operation the type system offers.
// The file is 0600 because it names accounts and limits.
package audit

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/clock"
)

// FileName is the audit log's default name inside the data directory.
const FileName = "audit.log"

// Action names a category of change. They are stable strings: an operator greps
// for them and Phase 2's reporting reads them.
const (
	// ActionGateToggle is the automation gate being turned on or off.
	ActionGateToggle = "automation_gate.toggle"
	// ActionEngineAutostart is the separate process-lifecycle approval. It does
	// not grant order capability; it records whether console startup may attempt
	// to start the already-gated engine.
	ActionEngineAutostart = "engine.autostart"
	// ActionSoakAutostart is the same kind of record for the read-only capability
	// survey (change a101). It grants even less than the engine's: the survey
	// cannot reach a mutation at all. What it records is that this profile is one
	// where the survey should be running, so that a container replacement stops
	// silently discarding that intent along with the process.
	ActionSoakAutostart = "soak.autostart"
	// ActionLimitChange is a Guardian limit being changed.
	ActionLimitChange = "automation_gate.limit"
	// ActionGateRefused is a startup the interlock refused. Recorded because a
	// refused start with the gate on is exactly as interesting as a successful
	// one, and it is the only trace of an attempt that produced no engine.
	ActionGateRefused = "automation_gate.refused"
	// ActionGateAccepted is a startup the interlock allowed.
	ActionGateAccepted = "automation_gate.accepted"
	// ActionGateExitOnly 는 인터록이 낡은 capability attestation 으로 청산 전용 기동을 허락한 기동임(a199) — 수락도 거절도
	// 아닌 세 번째 결과. 남기지 않으면 「언제부터 청산 전용이었나」를 재구성할 수 없음.
	ActionGateExitOnly = "automation_gate.exit_only"
	// ActionAdoptionToggle is external-position adoption being turned on or off
	// (change adopt-external-positions, §0.5/§0.7).
	//
	// It is a separate action from the gate's toggle because it authorises a
	// different thing: the gate decides whether the engine may place orders
	// unattended at all, and this decides whether it starts placing them for
	// positions its owner bought by hand. An operator auditing "when did the
	// engine start managing my long-term holdings" has to be able to find that
	// answer without reading it out of a gate entry.
	ActionAdoptionToggle = "adoption.toggle"
	// ActionAdoptionSetting is a change to how adoption behaves once on: the
	// synthetic stop's width, or the exclusion list.
	ActionAdoptionSetting = "adoption.setting"
	// ActionTradingPolicy is one of the trading toggles moving (change
	// console-owns-the-operating-toggles).
	//
	// Its own action rather than a gate entry, for the reason ActionAdoptionToggle
	// is its own: it authorises a different thing. The gate decides whether the
	// engine runs a loop; this decides whether the orders those loops decide on
	// may leave the process. An operator asking "when did I allow this thing to
	// sell" must not have to read that out of a gate line.
	ActionTradingPolicy = "trading.policy"
	// ActionExitPolicy is an operator selecting the immutable common
	// take-profit/protection profile for newly managed positions.
	ActionExitPolicy = "exit_policy.common"
	// ActionNotificationSetting is a change to where critical alerts are sent
	// (change a074).
	//
	// Its own action for the reason ActionAdoptionToggle is its own: it authorises
	// a different thing. This decides whether the engine can tell a human that a
	// position is unprotected — and an engine that cannot is one whose critical
	// alerts pile up undelivered, which latches the entry gate. An operator asking
	// "when did my alerts stop arriving" must not have to read that out of a gate
	// line.
	//
	// The values it records are deliberately not the channel: see
	// engine.recordGateSettings and §0.8.
	ActionNotificationSetting = "notifications.setting"
	// ActionExitSourceAgeReport 는 청산 루프 체결 나이 보고 토글(engine.exit_source_age_report)의 변경임(a163 design D8).
	//
	// 자기 action 인 이유는 위 셋과 같음 — 허가하는 것이 다름. 이 스위치는 주문을 허가하지 않는 보고 스위치라 gate · notification
	// action 에 섞지 않음. 운영자가 「언제 체결 나이 보고를 켰나」 를 다른 줄에서 읽어 내지 않게 함.
	ActionExitSourceAgeReport = "exit.source_age_report"
	// ActionExternalOppositeBuyCancel 은 손절을 막는 외부 매수 취소 토글(engine.cancel_external_opposite_buy)의 변경임(a197 design D8).
	//
	// 자기 action 인 이유 — 이 스위치는 엔진이 사람의 매수 주문을 취소하도록 허가하므로 gate · 보고 action 과 섞지 않음.
	ActionExternalOppositeBuyCancel = "exit.external_opposite_buy_cancel"
	// ActionExitTrailingFloor 는 KR · US 추적 손절 하한 토글(engine.exit_trailing_floor)의 변경임(a218 design D6, US 는 a219 부터).
	// 값이 바뀐 기동에만 한 행 — 켜고 끄는 것은 사람의 결정이고 이 행이 그 근거임.
	ActionExitTrailingFloor = "exit.trailing_floor"
	// Remote console authentication events are separate from setting changes.
	ActionRemoteLogin       = "console.remote.login"
	ActionRemoteLoginFailed = "console.remote.login_failed"
	ActionRemoteRateLimited = "console.remote.rate_limited"
	ActionRemoteLogout      = "console.remote.logout"
)

// Entry is one recorded change.
//
// Old and New are strings rather than `any` so that a record written today reads
// identically in five years: a float that JSON round-trips through a different
// precision is a diff nobody can explain, and the audit log's whole value is that
// its lines mean exactly one thing.
type Entry struct {
	At      time.Time `json:"at"`
	Subject string    `json:"subject"`
	Action  string    `json:"action"`
	Setting string    `json:"setting"`
	Old     string    `json:"old"`
	New     string    `json:"new"`
	Detail  string    `json:"detail,omitempty"`
}

// Log is an open audit log.
type Log struct {
	path string
	clk  clock.Clock
	subj string

	mu sync.Mutex
}

// Options configures Open.
type Options struct {
	// Path is the log file. Empty is an error: the caller decides where it lives,
	// because the engine and the CLI resolve their data directories differently.
	Path string
	// Clock stamps entries. Defaults to clock.System().
	Clock clock.Clock
	// Subject names who is making the changes. Empty resolves the OS user.
	Subject string
}

// Open prepares the log, creating the directory and the file if needed.
func Open(opts Options) (*Log, error) {
	path := strings.TrimSpace(opts.Path)
	if path == "" {
		return nil, errors.New("audit: a log path is required")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("audit: creating %s: %w", filepath.Dir(path), err)
	}
	clk := opts.Clock
	if clk == nil {
		clk = clock.System()
	}
	subject := strings.TrimSpace(opts.Subject)
	if subject == "" {
		subject = osSubject()
	}
	return &Log{path: path, clk: clk, subj: subject}, nil
}

// Path returns the log file path.
func (l *Log) Path() string { return l.path }

// Record appends one entry. At and Subject are filled in when empty.
//
// The fsync is not optional: an audit line that is still in the page cache when
// the machine loses power is an audit line that never existed, and the change it
// describes may well have reached the broker.
func (l *Log) Record(e Entry) error {
	if l == nil {
		return nil
	}
	// a131: 문자열 칸의 계좌 텍스트만 치환(행위·시각 그대로, 설정 이름·값·상세·주체는 계좌만 `[account]` — 정리 명령과 같은 함수).
	e = RedactEntry(e)
	if e.At.IsZero() {
		e.At = l.clk.Now().UTC()
	} else {
		e.At = e.At.UTC()
	}
	if strings.TrimSpace(e.Subject) == "" {
		e.Subject = l.subj
	}

	line, err := json.Marshal(e)
	if err != nil {
		return fmt.Errorf("audit: encoding an entry: %w", err)
	}
	line = append(line, '\n')

	l.mu.Lock()
	defer l.mu.Unlock()

	f, err := os.OpenFile(l.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("audit: opening %s: %w", l.path, err)
	}
	defer f.Close()

	if _, err := f.Write(line); err != nil {
		return fmt.Errorf("audit: appending to %s: %w", l.path, err)
	}
	if err := f.Sync(); err != nil {
		return fmt.Errorf("audit: flushing %s: %w", l.path, err)
	}
	return nil
}

// RecordChange appends an entry only when the value actually changed.
//
// It reports whether it wrote. Recording an unchanged setting on every startup
// would bury the one line that matters under thousands that do not, and an audit
// log nobody can read is not an audit log.
func (l *Log) RecordChange(action, setting, newValue, detail string) (bool, error) {
	if l == nil {
		return false, nil
	}
	previous, found, err := l.Latest(setting)
	if err != nil {
		return false, err
	}
	old := ""
	if found {
		old = previous.New
	}
	if found && old == newValue {
		return false, nil
	}
	return true, l.Record(Entry{
		Action:  action,
		Setting: setting,
		Old:     old,
		New:     newValue,
		Detail:  detail,
	})
}

// RecordAction appends an entry unconditionally.
//
// It is the counterpart to RecordChange for events rather than settings. A
// setting has a previous value worth deduplicating against; an action — an
// operator releasing a risk reservation, say — happened, and a second identical
// one is a second event, not a repeat of the first. Collapsing those would hide
// exactly the pattern (the same override, twice, minutes apart) that a reviewer
// is looking for.
func (l *Log) RecordAction(action, setting, value, detail string) error {
	if l == nil {
		return nil
	}
	return l.Record(Entry{
		Action:  action,
		Setting: setting,
		New:     value,
		Detail:  detail,
	})
}

// Latest returns the most recent entry for a setting.
func (l *Log) Latest(setting string) (Entry, bool, error) {
	entries, err := l.Entries()
	if err != nil {
		return Entry{}, false, err
	}
	for i := len(entries) - 1; i >= 0; i-- {
		if entries[i].Setting == setting {
			return entries[i], true, nil
		}
	}
	return Entry{}, false, nil
}

// Entries reads the whole log, oldest first.
//
// A line that will not parse is skipped rather than failing the read: a truncated
// final line after a power loss must not make the preceding history unreadable.
func (l *Log) Entries() ([]Entry, error) {
	f, err := os.Open(l.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("audit: reading %s: %w", l.path, err)
	}
	defer f.Close()

	var out []Entry
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var e Entry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			continue
		}
		out = append(out, e)
	}
	if err := scanner.Err(); err != nil {
		return out, fmt.Errorf("audit: scanning %s: %w", l.path, err)
	}
	return out, nil
}

// osSubject identifies the operating-system user, so an unattended change still
// carries a name.
func osSubject() string {
	if u, err := user.Current(); err == nil && strings.TrimSpace(u.Username) != "" {
		return u.Username
	}
	if name := strings.TrimSpace(os.Getenv("USER")); name != "" {
		return name
	}
	return "unknown"
}
