package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// state.go 는 상태 디렉터리임(design D8, tasks 3.8). 루트 아래 days/<시장>/<D>/ 에 단계마다 하위 디렉터리 fills/(체결 단계) ·
// signals/(신호 단계)를 한 번만 쓰고, 각 단계에 inputs.json(정규화된 그날 입력) · signals.json(후보 판정) · accounts.json(원장 · 체결 · 기록)을 둠.
// KR 은 15:45 회차가 fills/, 20:30 회차가 signals/ 를 쓰고, US 는 한 회차가 둘을 차례로 씀 — 배치는 두 시장이 같음.
// 원장은 시장마다 따로 이어짐(KR 사슬 · US 사슬): 하루 전진은 그 시장 몫만 바꾸므로 시장별로 나눠도 결과가 같고,
// 그래야 한 시장의 빠진 날을 다른 시장 진행과 무관하게 순서대로 메우고 검증할 수 있음.
// 이 계층은 이미 정규화된 입력(Supplier)을 받아 계산 · 저장만 함 — 공식 API 공급자는 supply_official.go, 명령 배선은 run_cmd.go.

const stageSignals = "signals" // 신호 단계 디렉터리 이름(체결 단계는 StageFills = "fills")

// maxFillDays 는 한 번에 메우는 빠진 거래일 상한임(design D8). 넘으면 메우지 않고 오류 — 조용히 건너뛰지 않음.
const maxFillDays = 10

// stateFiles 는 단계 디렉터리의 파일 이름(쓰는 순서 = 이 순서)임.
var stateFiles = [3]string{"inputs.json", "signals.json", "accounts.json"}

var errStageExists = errors.New("a233: state stage already written")

// SourceRecord 는 조회 응답 하나의 출처 기록임(design D8 「각 응답 SHA-256 + 조회 시각 + 엔드포인트 이름」).
// Endpoint 는 이름만 받음 — URL · 질의 문자열 · 연락처 모양은 거절함(OpenDART 키는 질의 문자열로 가고 EDGAR 연락처는 User-Agent 로 감, D2).
type SourceRecord struct {
	Endpoint  string `json:"endpoint"`
	FetchedAt string `json:"fetched_at"`
	SHA256    string `json:"sha256"`
}

// StageInput 은 한 단계의 정규화된 입력(inputs.json)임. Fills 는 체결 단계에만 있음.
// 아래 다섯 기록 중 shares_missing 만 공식 공급자(supply_official.go)가 채우고 나머지는 공급자(공시 해석 로트)가 아직 없음 — nil(JSON null)은 「기록 없음」, 빈 목록은 「기록됨 · 0건」이라
// 리포트가 둘을 다르게 적음(0 으로 채우지 않음, D10 35 · 43 · 44). 계산(하루 전진)은 이 다섯을 읽지 않고 리포트만 읽음.
type StageInput struct {
	Stage             string         `json:"stage"`
	Day               DayInput       `json:"day"`
	Fills             *MinuteFills   `json:"fills,omitempty"`
	Sources           []SourceRecord `json:"sources"`
	FinResults        []FinResult    `json:"fin_results"`        // 레인 B 재무 필터 결과(적용 불가 목록 · 항목별 기여)
	SharesMissing     []string       `json:"shares_missing"`     // 발행주식수 결측 종목(시총 순위에서 뺌, D10 35)
	SharesSubstituted []string       `json:"shares_substituted"` // 유통주식수 없음 → 발행주식수로 「대체」한 종목(D10 43)
	Earnings          []EarnRecord   `json:"earnings"`           // US 실적 추정 구간 기록(추정 오류)
	Form4             []Form4Result  `json:"form4"`              // US Form 4 클러스터 기록(판정과 무관)
	// LaneAScores 는 레인 A 공시 조립 기록임(가격을 통과해 공시를 받은 후보만 — 채점 결과 · 결측 사유, assemble_lanea.go). 리포트만 읽음.
	// nil(JSON null) = 기록 없음(체결 단계 · 조립기 없음), 빈 목록 = 기록됨 · 0건(가격 통과 후보 없음) — 위 다섯 기록과 같은 관례.
	LaneAScores []LaneAScore `json:"lane_a_scores"`
	// LaneBRecords 는 레인 B 공시 조립 기록임(보유 종목 + 가격 통과 후보 — 결측 사유 · 적정가 · 논리 손절과 그 근거, assemble_laneb.go). 리포트만 읽음.
	// LaneBCalls 는 그 단계 레인 B 공시 호출 수의 나눔(사람 결정 D10 75 「보유분과 후보분을 나눠」). 둘 다 레인 B 조립기가 돈 KR 신호 단계에만 있고
	// omitempty 라 그 밖 단계의 inputs.json 바이트는 이 필드가 없던 때와 같음.
	LaneBRecords []LaneBRecord `json:"lane_b_records,omitempty"`
	LaneBCalls   *LaneBCalls   `json:"lane_b_calls,omitempty"`
	// LaneALogic 은 레인 A 논리 손절 판정 기록임(L1 — 계좌 A 보유 종목 ∪ 가격 통과 후보, 후보 순서, assemble_lanea_logic.go). 리포트만 읽음.
	// 레인 A 조립기가 돈 단계는 Day.LaneALogicStop 이 켜짐 — 「기록 있음」 은 그 표지로 가름(이 목록은 omitempty 라 0건이면 없음과 같은 모양).
	LaneALogic []LaneALogicRecord `json:"lane_a_logic_stops,omitempty"`
	// Universe 는 신호 단계가 쓴 후보군임(design D12 — 주 1회 갱신은 그 주 첫 단계의 이 기록을 다음 실행이 다시 읽음).
	// 체결 단계와 공급자 없는 시험 입력에서는 nil 이고 omitempty 라 그때 inputs.json 바이트는 이 필드가 없던 때와 같음.
	Universe *UniverseRecord `json:"universe,omitempty"`
	// Rules 는 이 단계를 쓴 코드의 규칙 판임(rules_stamp.go, D10 111). 공급자가 아니라 Run 이 한 곳에서 채움(공급자가 실어 줘도 덮어씀).
	// nil = 판 표기 전의 옛 기록 — omitempty 라 그 inputs.json 바이트는 이 필드가 없던 때와 같음. accounts.json 의 inputs_sha256 은 이 멤버를 뺀
	// 입력 바이트만 덮음(stageInputsHash, D10 118 A — 판은 해시 옆 칸 · 판만 다르고 입력이 같으면 해시가 같음).
	Rules *RulesStamp `json:"rules,omitempty"`
}

// universeBasis 는 후보군 순위 근거 문장임 — 사람 원문(design D10 68) 그대로, inputs.json 과 리포트에 같은 값을 실음.
// 리포트도 읽으므로 공식 클라이언트를 import 하는 universe.go 가 아니라 상태 계층에 둠(offline_reach_test).
const universeBasis = "순위 = 발행주식수 × 조회 시점 현재가, 시총 값은 D일 종가로 재계산"

// UniverseRecord 는 신호 단계 inputs.json 의 후보군 기록임(짜는 코드는 universe.go — 타입은 verify · report 가 읽는 상태 계층이라 여기 둠). Built 는 이 후보군을 받아 만든 단계의 날짜 — 그 주의 다음 실행은
// 이 기록을 그대로 다시 쓰고(design D12 주 1회 갱신) Built 는 그대로 둠.
type UniverseRecord struct {
	Status             string           `json:"status"`
	Reason             string           `json:"reason,omitempty"`
	Built              string           `json:"built"`
	FetchedAt          string           `json:"fetched_at"` // 실제로 받아 짠 시각(주입 시계, RFC3339 UTC) — 다시 쓴 날도 원래 값 그대로(design D12)
	Basis              string           `json:"basis"`
	Listed             int              `json:"listed"`              // 종목 목록 행 수(시장 목록 합)
	Members            []UniverseMember `json:"members"`             // 순위 순(순위 값 내림차순, 같으면 종목 코드 오름차순)
	DetailsUnconfirmed []string         `json:"details_unconfirmed"` // 상세(발행주식수) 행을 못 받음 — 확인 불가
	PriceUnconfirmed   []string         `json:"price_unconfirmed"`   // 현재가를 못 받음 — 순위에서 뺌, 확인 불가
}

// LaneAScore 는 레인 A 후보 하나의 공시 조립 기록임(타입은 리포트가 읽는 상태 계층이라 여기 둠 — 만드는 코드는 assemble_lanea.go).
// Missing 이 빈 목록이면 항목 2 · 3 · 4 · 6 과 업종을 다 채운 「평가」, 아니면 그 사유들(정렬)로 「결측」.
type LaneAScore struct {
	Symbol   string       `json:"symbol"`
	Latest   string       `json:"latest,omitempty"` // 단계 날짜까지 접수된 최신 정기보고서(「연도 종류」)
	Sector   *string      `json:"sector"`
	DPSBasis string       `json:"dps_basis,omitempty"`
	Score    *ScoreResult `json:"score"` // nil = 채점까지 못 감(법인코드 · CIK 없음, 최신 보고서 없음 등)
	Missing  []string     `json:"missing"`
	// USEarnings 는 US 실적 구간 판정의 까닭임(US 만, assemble_us.go): earnings_window_estimate · earnings_prior_year_8k_missing(둘 다 매수 안 함) ·
	// outside_window(구간 밖) · future_calendar_unconfirmed · submissions_coverage · cik_absent · submissions_<사유> · trading_days_short(방어용)(모두 nil → 보류). KR 은 빈 값.
	USEarnings string `json:"us_earnings,omitempty"`
	// InputNotes 는 US 채점 입력의 근거 기록임(사람 승인 2026-12-23, D10 164 — 만드는 코드는 assemble_lanea_notes.go).
	// 없으면 omitempty 로 그 바이트는 이 필드가 없던 때와 같음(옛 기록 · KR).
	InputNotes []LaneAInputNote `json:"input_notes,omitempty"`
}

// LaneAInputNote 는 US 판정 입력 하나의 근거 기록임 — 채점(LaneAScore.InputNotes)과 논리 손절(LaneALogicRecord.InputNotes)이 같이 씀. 세 가지를 적음:
// ① 1순위가 아닌 개념으로 읽었거나 유도한 값(Basis — 개념 이름 또는 산식) ② 옛 허용 폭 ± 7일 밖에서 받아들인 흐름 값의 실제 기간(Days)
// ③ 공시 형식 오류의 세부 사유(Detail — 이때 Field 는 문서 이름이고 Period 는 빈 값).
type LaneAInputNote struct {
	Period string `json:"period,omitempty"` // 보고서 「연도 종류」
	Field  string `json:"field"`
	Basis  string `json:"basis,omitempty"`
	Days   int    `json:"duration_days,omitempty"`
	Detail string `json:"detail,omitempty"` // 해석기 문구(필드 이름 · 행 위치만 — 본문 값 없음, discSchema)
}

// LaneBRecord 는 레인 B 종목 하나의 공시 조립 기록임(만드는 코드는 assemble_laneb.go). Missing 이 빈 목록이면 공시 필드를 다 채움.
type LaneBRecord struct {
	Symbol    string      `json:"symbol"`
	Held      bool        `json:"held,omitempty"`   // 레인 B 열린 포지션 — 가격 선판정과 무관하게 받음(D10 75)
	Latest    string      `json:"latest,omitempty"` // 단계 날짜까지 접수된 최신 정기보고서(「연도 종류」)
	Missing   []string    `json:"missing"`
	Valuation []ValRecord `json:"valuation,omitempty"` // 정밀식 · 간이식(관측가 = D 종가)
	// LogicStop 은 CandidateB.LogicStop 과 같은 값임(nil = 판정 불가, 정의는 logicstop.go — D10 82). LogicStopFiling 은 사유의 근거 접수번호,
	// LogicStopRatio 는 사유가 전환사채일 때 그 건의 권면총액 ÷ 자본총계. CB 는 확인한 12개월 발행결정 건별 비율(사유와 무관하게 남김).
	LogicStop       *string       `json:"logic_stop"`
	LogicStopFiling string        `json:"logic_stop_filing,omitempty"`
	LogicStopRatio  string        `json:"logic_stop_ratio,omitempty"`
	CB              []LogicStopCB `json:"convertible_bonds,omitempty"`
	// CBCovered 는 상세 없이 정정 · 추가본(대괄호 머리 행)에 덮여 확인된 발행결정 목록 행 수임(r1e5 확인 단위 규칙 — 관측만, 판정에 안 씀).
	// 전 단위가 확인된 종목만 셈(미확인 종목은 0). 0 이면 안 찍힘 — 옛 기록 바이트 불변.
	CBCovered int `json:"cvbd_covered_by_amendment,omitempty"`
	// UpsideNonPositive 는 보유 종목의 다시 계산한 정밀식 상승여력이 0 이하인 날 그 값임(D10 82 (사) — 사유로만 기록, 주문 없음). 그 밖은 빈 값.
	UpsideNonPositive string `json:"upside_nonpositive,omitempty"`
	// Audit 는 논리 손절 ③ 의 감사의견(최근 사업보고서 당기 — 판정 갈래 · 걸린 낱말 · 원문 문장 · 접수번호, D10 84). 못 읽었으면 nil(까닭은 Missing).
	Audit *LogicStopAudit `json:"audit,omitempty"`
	// Dividend 는 배당 달력 항목임 — 공시에 배당락일 · 기준일이 없어 늘 미반영(disclosure_dividend.go, 0 으로 채우지 않음).
	Dividend *DividendCalendarEntry `json:"dividend,omitempty"`
}

// LaneBCalls 는 레인 B 공시 HTTP 호출 수임(캐시 적중은 0). 보유 = 레인 B 열린 포지션 종목 문서(같은 문서를 후보도 쓰면 보유분으로 셈 — 보유를 먼저 받음),
// 후보 = 가격 통과 신규 후보 문서, 비교 기업 = 업종 평균 표본(D10 65), 시장 = 전환사채 목록 등 시장 전체 문서.
type LaneBCalls struct {
	Held       int `json:"held"`
	Candidates int `json:"candidates"`
	Peers      int `json:"peers"`
	Market     int `json:"market"`
}

// 전환사채 발행결정 확인의 결측 사유 글자(조립 assemble_laneb.go 가 쓰고 리포트가 셈 — 리포트가 조립 파일에 기대지 않게 상태 계층에 둠).
// cvbdDetailIncomplete = 확인 단위 규칙(cvbdUnits)이 미확인, cvbdHeldUnconfirmed = 보류 행의 접수번호에 상세 없음(D10 128 (라) — 따로 셈).
const (
	cvbdDetailIncomplete = "cvbd_detail_incomplete"
	cvbdHeldUnconfirmed  = "cvbd_held_unconfirmed"
)

// discFormatReasons 는 「응답 형식 오류」로 치는 결정적 공시 실패 사유임(D10 71 범위 — 비 JSON · 모양 불일치 · 표본 밖 모양 · 본문 상한).
// 013 · 보고서 없음 · 값 결측 · 법인코드 · CIK 없음 · 4xx · 단계 날짜 뒤 접수는 「공시 없음」이라 넣지 않음(input_missing 그대로).
// 값은 disclosure_http.go 의 discReasonNotJSON · Schema · Unmeasured · TooLarge 와 같음 — 리포트(오프라인 경로)가 네트워크 파일 선언에 닿지 않게
// 상태 계층에 문자열로 두고, 같음은 TestDiscFormatReasonsMatchClient 가 고정함.
var discFormatReasons = []string{"not_json", "schema", "unmeasured_shape", "body_too_large"}

// discBackfillMiss 는 결측 사유 하나(<문서>_<사유>)가 메우기 원문 없음인지임 — 후보 표지(apply)와 리포트 건수가 같은 판정을 씀.
func discBackfillMiss(why string) bool { return strings.HasSuffix(why, "_"+disclosureGapBackfill) }

// discFormatMiss 는 결측 사유 하나(<문서>_<사유>)가 응답 형식 오류인지임 — 후보 표지(apply)와 리포트 건수가 같은 판정을 씀.
func discFormatMiss(why string) bool {
	return slices.ContainsFunc(discFormatReasons, func(r string) bool { return strings.HasSuffix(why, "_"+r) })
}

// UniverseMember 는 후보 하나임. SharesOutstanding 은 StockDetails 원문 그대로(양의 10진 문자열).
type UniverseMember struct {
	Symbol            string `json:"symbol"`
	SharesOutstanding string `json:"shares_outstanding"`
}

// StageAccounts 는 accounts.json 임. InputsSHA256 은 같은 단계 inputs.json 바이트에서 규칙 판 멤버(rules)만 뺀 바이트의 해시(stageInputsHash —
// 판 없는 옛 기록은 받은 바이트 그대로) — rules 밖을 한 바이트라도 바꾸면 다시 계산한 accounts.json 이 저장본과 달라져 verify 가 잡음(결과에 안 닿는 값을 바꿔도).
// 판 도장만 바꾼 inputs.json 은 해시가 같아 verify 가 통과시킴(D10 118 A — 판 모양은 checkRulesStamp 가 따로 봄).
type StageAccounts struct {
	InputsSHA256 string             `json:"inputs_sha256"`
	Ledger       Ledger             `json:"ledger"`
	Trades       map[string][]Trade `json:"trades"`
	Events       []Event            `json:"events"`
}

// Supplier 는 시장 하나의 (날짜, 단계) 입력을 줌. prev 는 그 단계 직전 원장(Run 이 들고 있는 것 그대로)임 —
// 공급자는 보유 · 대기 주문 종목을 이것으로 알아 그 종목의 일봉 · 1분봉을 받음(빠지면 computeStage 가 하드 오류).
// 공급자가 디스크의 accounts.json 을 따로 다시 읽지 않게 함 — 판정한 원장과 공급자가 본 원장이 갈리지 않게(design D12).
type Supplier func(prev Ledger, day, stage string) (StageInput, error)

// stateTrace 는 쓰기 순서(fsync · rename) 관찰점임 — 시험만 넣고 생산에서는 nil.
var stateTrace func(op, path string)

func trace(op, path string) {
	if stateTrace != nil {
		stateTrace(op, path)
	}
}

// stageRef 는 디스크에 쓴 단계 하나임.
type stageRef struct {
	day, stage, dir string
}

func (r stageRef) name() string { return r.day + " " + r.stage }

// marketStages 는 시장 m 의 쓴 단계를 (날짜, fills → signals) 순서로 돌려줌.
// 날 디렉터리 안의 점으로 시작하는 항목(쓰다 죽은 임시 디렉터리)은 상태가 아니므로 건너뜀 — 그래서 잔재가 「이미 있음」으로 속이거나 읽히지 않음.
// 깨진 모양(심링크 · 모르는 항목 · fills 없는 signals · 마지막 날이 아닌데 signals 없음)은 오류.
func marketStages(root string, m Market) ([]stageRef, error) {
	mdir := filepath.Join(root, "days", string(m))
	// days/ · days/<시장>/ 이 심링크면 상태 밖을 읽고 쓰게 되므로 오류(Lstat — 링크를 따라가지 않음).
	for _, d := range []string{filepath.Dir(mdir), mdir} {
		fi, err := os.Lstat(d)
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		if !fi.IsDir() {
			return nil, fmt.Errorf("a233: state %s is not a plain directory", d)
		}
	}
	days, err := os.ReadDir(mdir)
	if err != nil {
		return nil, err
	}
	var out []stageRef
	for _, de := range days {
		if de.Type()&fs.ModeSymlink != 0 || !de.IsDir() {
			return nil, fmt.Errorf("a233: state %s/%s is not a directory", m, de.Name())
		}
		if err := checkDay(de.Name()); err != nil {
			return nil, fmt.Errorf("a233: state %s/%s: %w", m, de.Name(), err)
		}
		ddir := filepath.Join(mdir, de.Name())
		ents, err := os.ReadDir(ddir)
		if err != nil {
			return nil, err
		}
		has := map[string]bool{}
		for _, e := range ents {
			switch {
			case strings.HasPrefix(e.Name(), "."):
				continue
			case e.Name() != StageFills && e.Name() != stageSignals:
				return nil, fmt.Errorf("a233: state %s %s: unknown entry %q", m, de.Name(), e.Name())
			case e.Type()&fs.ModeSymlink != 0 || !e.IsDir():
				return nil, fmt.Errorf("a233: state %s %s %s/ is not a directory", m, de.Name(), e.Name())
			}
			has[e.Name()] = true
		}
		if has[stageSignals] && !has[StageFills] {
			return nil, fmt.Errorf("a233: state %s %s has signals/ without fills/", m, de.Name())
		}
		if len(out) > 0 && out[len(out)-1].stage == StageFills && has[StageFills] {
			prev := out[len(out)-1]
			return nil, fmt.Errorf("a233: state %s %s has no signals/ but a later day %s exists", m, prev.day, de.Name())
		}
		for _, st := range []string{StageFills, stageSignals} {
			if has[st] {
				out = append(out, stageRef{day: de.Name(), stage: st, dir: filepath.Join(ddir, st)})
			}
		}
	}
	return out, nil
}

// readStage 는 단계 디렉터리의 세 파일을 읽음. 없는 파일은 그 이름을 대고 오류.
func readStage(ref stageRef) ([3][]byte, error) {
	var out [3][]byte
	for i, name := range stateFiles {
		p := filepath.Join(ref.dir, name)
		// 일반 파일만 상태로 읽음 — 심링크 · FIFO 같은 것은 상태 밖을 가리키거나 읽기가 멎으므로 오류.
		if fi, err := os.Lstat(p); err == nil && !fi.Mode().IsRegular() {
			return out, fmt.Errorf("a233: state %s/%s is not a regular file", ref.stage, name)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return out, fmt.Errorf("a233: state %s/%s: %w", ref.stage, name, err)
		}
		out[i] = b
	}
	return out, nil
}

// encodeJSON 은 상태 파일의 유일한 직렬화임(구조체 필드 순서 · 맵 키 정렬로 결정적).
func encodeJSON(v any) ([]byte, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// checkStageInput 은 공급된 입력이 그 시장 · 날짜 · 단계의 것인지와 출처 기록 모양을 확인함.
// 엔드포인트 오류 문구에는 값을 싣지 않음(키 · 연락처가 섞였을 수 있음).
func checkStageInput(in StageInput, m Market, day, stage string) error {
	if in.Stage != stage || in.Day.Market != m || in.Day.Date != day {
		return fmt.Errorf("a233: stage input is %s %s %s, want %s %s %s", in.Day.Market, in.Day.Date, in.Stage, m, day, stage)
	}
	switch {
	case stage == StageFills && in.Fills == nil:
		return fmt.Errorf("a233: %s %s fills input has no minute fills", m, day)
	case stage == stageSignals && in.Fills != nil:
		return fmt.Errorf("a233: %s %s signals input carries minute fills", m, day)
	}
	for i, s := range in.Sources {
		if s.Endpoint == "" || strings.ContainsAny(s.Endpoint, "?=@ \t\r\n") || strings.Contains(s.Endpoint, "://") {
			return fmt.Errorf("a233: %s %s %s source %d endpoint must be a bare name (no URL, query or contact)", m, day, stage, i)
		}
	}
	// 공시 결측 표지는 허용 목록 값만 — 손으로 고친 inputs.json 의 임의 문자열이 신호 사유로 찍히지 않게(총괄 지시 2). run 쓰기 · verify 재계산이 함께 지남.
	for _, c := range in.Day.CandidatesA {
		if c.DisclosureGap != "" && !slices.Contains(disclosureGapReasons, c.DisclosureGap) {
			return fmt.Errorf("a233: %s %s %s candidate %s disclosure_gap %q not allowed", m, day, stage, c.Symbol, c.DisclosureGap)
		}
	}
	for _, c := range in.Day.CandidatesB { // 레인 B 도 같은 허용 목록(D10 71 · 72)
		if c.DisclosureGap != "" && !slices.Contains(disclosureGapReasons, c.DisclosureGap) {
			return fmt.Errorf("a233: %s %s %s lane B candidate %s disclosure_gap %q not allowed", m, day, stage, c.Symbol, c.DisclosureGap)
		}
	}
	// 규칙 판 모양(D10 111 (ㄷ)) — 손으로 고친 inputs.json 의 판이 리포트 · verify 문장에 그대로 찍히지 않게. 판 없는 옛 기록은 통과.
	return checkRulesStamp(in.Rules, m, day, stage)
}

// computeStage 는 이전 원장과 inputs.json 바이트로 단계 하나를 계산해 세 파일 바이트와 새 원장을 냄. Run 과 Verify 가 같은 함수를 씀.
func computeStage(prev Ledger, m Market, day, stage string, inRaw []byte) ([3][]byte, Ledger, error) {
	var files [3][]byte
	var in StageInput
	if err := json.Unmarshal(inRaw, &in); err != nil {
		return files, Ledger{}, fmt.Errorf("a233: %s %s %s/inputs.json: %w", m, day, stage, err)
	}
	if err := checkStageInput(in, m, day, stage); err != nil {
		return files, Ledger{}, err
	}
	var next Ledger
	var log DayLog
	var err error
	if stage == StageFills {
		next, log, err = FillPhase(prev, in.Day, *in.Fills)
	} else {
		next, log, err = SignalPhase(prev, in.Day)
	}
	if err != nil {
		return files, Ledger{}, err
	}
	sigs := log.Signals
	if sigs == nil {
		sigs = []CandidateSignal{}
	}
	sum, err := stageInputsHash(inRaw, in, m, day, stage)
	if err != nil {
		return files, Ledger{}, err
	}
	files[0] = inRaw
	if files[1], err = encodeJSON(sigs); err != nil {
		return files, Ledger{}, err
	}
	if files[2], err = encodeJSON(StageAccounts{InputsSHA256: hex.EncodeToString(sum[:]), Ledger: next, Trades: log.Trades, Events: log.Events}); err != nil {
		return files, Ledger{}, err
	}
	return files, next, nil
}

// stageInputsHash 는 accounts.json 의 inputs_sha256 임 — inputs.json 바이트에서 규칙 판 멤버(rules)만 뺀 바이트의 SHA-256(D10 118).
// 해시는 입력만 덮고 판은 그 옆 칸(inputs.json 의 rules)에 따로 둠: 판만 다르고 입력이 같으면 해시 · accounts.json 이 같음.
// 판 없는 옛 기록은 받은 바이트 그대로 해시함(다시 인코딩하지 않음 — 결과에 안 닿는 바이트를 바꿔도 verify 가 잡게).
// 판은 Run 이 쓰는 모양(마지막 멤버 `,"rules":{…}` 뒤에 `}` · 줄바꿈)일 때만 바이트 단위로 뺌 — 다른 자리 · 두 번 · 공백이 끼면 거절.
// in 은 inRaw 를 읽은 값이고 판 모양(checkRulesStamp)은 이미 지난 상태임(computeStage).
func stageInputsHash(inRaw []byte, in StageInput, m Market, day, stage string) ([sha256.Size]byte, error) {
	if in.Rules == nil {
		return sha256.Sum256(inRaw), nil
	}
	member, err := json.Marshal(in.Rules)
	if err != nil {
		return [sha256.Size]byte{}, err
	}
	// Run 이 쓰는 꼬리: encodeJSON(StageInput) 의 마지막 멤버가 rules 이고 그 뒤 닫는 괄호 · 줄바꿈.
	tail := slices.Concat([]byte(`,"rules":`), member, []byte("}\n"))
	if !bytes.HasSuffix(inRaw, tail) {
		return [sha256.Size]byte{}, fmt.Errorf("a233: %s %s %s rules stamp is not the run-written last member", m, day, stage)
	}
	rest := slices.Concat(inRaw[:len(inRaw)-len(tail)], []byte("}\n"))
	// 뺀 뒤에도 rules 가 남으면(두 번 적힘 — json 은 마지막 것만 읽음) 거절함.
	var again struct {
		Rules json.RawMessage `json:"rules"`
	}
	if err := json.Unmarshal(rest, &again); err != nil || again.Rules != nil {
		return [sha256.Size]byte{}, fmt.Errorf("a233: %s %s %s rules stamp appears more than once", m, day, stage)
	}
	return sha256.Sum256(rest), nil
}

// syncDir 은 디렉터리 항목(생성 · rename)을 디스크에 고정함.
func syncDir(dir string) error {
	f, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := f.Sync(); err != nil {
		return err
	}
	trace("fsync-dir", dir)
	return nil
}

// writeStage 는 단계 하나를 한 번만 씀: 이미 있으면(디렉터리 · 끊긴 심링크 · 빈 디렉터리 무엇이든) errStageExists.
// 순서: 날 디렉터리 안 새 임시 디렉터리에 세 파일을 O_EXCL 로 만들고 각각 fsync → 임시 디렉터리 fsync → rename 으로 공개 →
// 날 · 시장 · days 디렉터리 fsync. rename 은 비어 있지 않은 디렉터리 · 심링크를 덮지 못하므로 경합에도 남의 상태를 덮지 않음.
// 중간에 죽으면 점으로 시작하는 임시 디렉터리만 남고 marketStages 가 그것을 상태로 보지 않음.
func writeStage(root string, m Market, day, stage string, files [3][]byte) error {
	dayDir := filepath.Join(root, "days", string(m), day)
	if err := os.MkdirAll(dayDir, 0o700); err != nil {
		return err
	}
	if fi, err := os.Lstat(dayDir); err != nil || !fi.IsDir() {
		return fmt.Errorf("a233: state %s %s is not a plain directory", m, day)
	}
	final := filepath.Join(dayDir, stage)
	if _, err := os.Lstat(final); err == nil {
		return fmt.Errorf("%w: %s %s %s", errStageExists, m, day, stage)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	tmp, err := os.MkdirTemp(dayDir, "."+stage+".tmp-")
	if err != nil {
		return err
	}
	if err := writeFilesSynced(tmp, files); err != nil {
		os.RemoveAll(tmp)
		return err
	}
	if err := os.Rename(tmp, final); err != nil {
		os.RemoveAll(tmp)
		return fmt.Errorf("a233: publish %s %s %s: %w", m, day, stage, err)
	}
	trace("rename", final)
	for _, d := range []string{dayDir, filepath.Dir(dayDir), filepath.Dir(filepath.Dir(dayDir))} {
		if err := syncDir(d); err != nil {
			return err
		}
	}
	return nil
}

// writeFilesSynced 는 임시 디렉터리에 세 파일을 새로 만들어(O_EXCL — 이미 있거나 심링크면 실패) 쓰고 fsync 한 뒤 디렉터리를 fsync 함.
func writeFilesSynced(dir string, files [3][]byte) error {
	for i, name := range stateFiles {
		p := filepath.Join(dir, name)
		f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return err
		}
		_, werr := f.Write(files[i])
		if werr == nil {
			werr = f.Sync()
		}
		if cerr := f.Close(); werr == nil {
			werr = cerr
		}
		if werr != nil {
			return werr
		}
		trace("fsync", p)
	}
	return syncDir(dir)
}

// readLedger 는 단계의 accounts.json 원장을 읽음(다음 단계의 이전 상태).
func readLedger(ref stageRef) (Ledger, error) {
	b, err := os.ReadFile(filepath.Join(ref.dir, stateFiles[2]))
	if err != nil {
		return Ledger{}, err
	}
	var acc StageAccounts
	if err := json.Unmarshal(b, &acc); err != nil {
		return Ledger{}, fmt.Errorf("a233: state %s accounts.json: %w", ref.name(), err)
	}
	return acc.Ledger, nil
}

// Run 은 시장 m 의 (day, stage) 단계를 계산해 씀. 체결 단계는 마지막으로 쓴 단계 다음부터 빠진 단계를 순서대로 먼저 메움
// (날마다 fills → signals, 빠진 날 최대 maxFillDays — 반쯤 쓴 날도 셈). 신호 단계는 같은 날 체결 단계 바로 뒤에만 씀(메우지 않음).
// 이미 쓴 단계 · 지난 단계는 errStageExists 로 거부하고 아무것도 바꾸지 않음. 한 단계라도 계산이 실패하면 그 단계부터는 쓰지 않음
// (원장 미전진 — 확정 못 한 날에는 매수 주문이 남지 않음). 거래일 순서는 tradingDays(DayInput.TradingDays 와 같은 목록)에서 옴.
func Run(root string, m Market, day, stage string, tradingDays []string, sup Supplier) error {
	if _, ok := markets[m]; !ok {
		return fmt.Errorf("a233: unknown market %q", m)
	}
	if stage != StageFills && stage != stageSignals {
		return fmt.Errorf("a233: unknown stage %q", stage)
	}
	if err := earnCheckDays(tradingDays); err != nil {
		return err
	}
	if !slices.Contains(tradingDays, day) {
		return fmt.Errorf("a233: %s %s is not in the trading-day list", m, day)
	}
	// 규칙 판은 실행 한 번에 한 번 만들어 이번에 쓰는 모든 단계(메우기 포함)에 같은 값을 실음(D10 111 (ㄴ)).
	// 만들 수 없으면 검증 · 공급자를 부르기 전에 멈춤 — 판 없는 새 기록을 남기지 않음(원장 미전진, (ㄷ)).
	stamp, err := stageRulesStamp()
	if err != nil {
		return err
	}
	// 진입 조건(외부 리뷰 지적 2): 두 시장 모든 단계를 다시 계산해 저장본과 대조 — 하나라도 다르면 아무것도 쓰지 않음.
	// 이어 쓸 원장은 검증이 다시 계산한 값(파일을 다시 읽지 않음 — 검증한 바이트와 이어 쓰는 바이트 사이의 틈을 없앰).
	vs, _, err := verifyState(root, &stamp)
	if err != nil {
		return fmt.Errorf("a233: run refused — %w", err)
	}
	trace("verified", root)
	refs := vs[m].refs
	var seq []stageRef
	for _, d := range tradingDays {
		seq = append(seq, stageRef{day: d, stage: StageFills}, stageRef{day: d, stage: stageSignals})
	}
	pos := func(day, stage string) int {
		return slices.IndexFunc(seq, func(r stageRef) bool { return r.day == day && r.stage == stage })
	}
	tgt := pos(day, stage)
	last, start := -1, tgt
	if len(refs) > 0 {
		lr := refs[len(refs)-1]
		if last = pos(lr.day, lr.stage); last < 0 {
			return fmt.Errorf("a233: %s last written day %s is not in the trading-day list", m, lr.day)
		}
		start = last + 1
	}
	switch {
	case tgt <= last:
		return fmt.Errorf("%w: %s %s %s (last written %s)", errStageExists, m, day, stage, refs[len(refs)-1].name())
	case stage == stageSignals && last != tgt-1:
		return fmt.Errorf("a233: %s %s signals needs that day's fills written just before", m, day)
	}
	todo := seq[start : tgt+1]
	missing := map[string]bool{}
	for _, r := range todo {
		if r.day != day {
			missing[r.day] = true
		}
	}
	if len(missing) > maxFillDays {
		return fmt.Errorf("a233: %s has %d missing trading days before %s (max %d) — not filling", m, len(missing), day, maxFillDays)
	}
	prev := vs[m].ledger
	for _, r := range todo {
		in, err := sup(prev, r.day, r.stage)
		if err != nil {
			return fmt.Errorf("a233: %s %s %s input: %w", m, r.day, r.stage, err)
		}
		in.Rules = &stamp // 공급자가 실어 준 값이 있어도 덮어씀 — 판은 이 자리 한 곳에서만 정함
		raw, err := encodeJSON(in)
		if err != nil {
			return err
		}
		files, next, err := computeStage(prev, m, r.day, r.stage, raw)
		if err != nil {
			return err
		}
		if err := writeStage(root, m, r.day, r.stage, files); err != nil {
			return err
		}
		prev = next
	}
	return nil
}
