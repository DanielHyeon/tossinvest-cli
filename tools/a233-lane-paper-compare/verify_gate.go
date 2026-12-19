package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// verify_gate.go 는 상태 검증의 유일한 판정 함수임(외부 리뷰 셋째 묶음 지적 2 — 사람 회신 2026-12-17 「검증을 진입 조건으로」).
// verify 명령(Verify) · run(runCommand 가 클라이언트를 열기 전 · Run 이 쓰기 전) · report 명령(reportCommand — r1i 셋째 지시)이 같은 함수를 부름.
// 읽기(readState)와 판정(judgeState)을 나눔 — report 는 한 번 읽은 바이트로 판정하고 그 바이트로 그림(사람 조건 1: 다시 읽지 않음). 두 시장 모든 단계를 첫 단계부터
// 저장된 inputs.json 으로 다시 계산해 signals.json · accounts.json 바이트를 대조함(시장과 무관하게 전체 — 사람 「파일 손상은 시장 자료와 다른 층」).
// 아무것도 고치지 않음(사람 「불일치는 고치지 않는다 — 자동 보정은 손상된 원장을 정상처럼 보이게 만든다」): 읽기와 순수 계산뿐.
// 지금 코드의 규칙 판은 여기서 만들지 않음 — run 만 자기가 만든 판(cur)을 넘김(verify · report 는 판을 만들지 않음, D10 111 「정정」).

// 멈춤 사유 글자(오류 문구에 글자 그대로 들어감 — 사람 「사유를 남긴다」).
const (
	stateUnreadable   = "state_unreadable"    // 단계 파일을 못 읽음 · 해석 실패 · 다시 계산 실패(어느 단계든)
	stateMismatch     = "state_mismatch"      // 다시 계산한 바이트가 저장본과 다름
	stateOtherEdition = "state_other_edition" // run 에서만: 갈린 단계에 찍힌 규칙 판이 지금 판과 다르거나 없음(옛 기록)
)

// stateDiffMax 는 불일치 목록의 줄 수 상한임 — 넘으면 「외 N건」(한 단계가 통째로 다르면 수천 줄이 되므로).
const stateDiffMax = 20

// stateDiffValueMax 는 불일치 목록 한 칸(저장값 · 다시 계산한 값)의 글자 상한임 — 넘으면 잘라 「…」.
const stateDiffValueMax = 120

// verifiedMarket 은 시장 하나의 검증 결과임: 쓴 단계(순서대로) · 마지막 단계까지 다시 계산한 원장(단계가 없으면 NewLedger()) ·
// 마지막 단계에 저장된 거래일 목록(day.trading_days — 공급자가 다음 실행의 목록에 합침, 단계가 없으면 nil) ·
// 마지막 단계의 창 확인 X(day.calendar_checked_from — 빈 값 = 이 칸 전 기록) · 창 확인 구멍(day.calendar_window_gaps) — 공급자가 이어 걷고 다시 대조함(r1j).
type verifiedMarket struct {
	refs   []stageRef
	ledger Ledger
	days   []string
	x      string
	gaps   []string
}

// heldStage 는 단계 하나를 한 번 읽은 바이트(inputs · signals · accounts 순)임. err 는 그 단계 읽기(readStage) 실패 — 그때 files 는 쓰지 않음.
type heldStage struct {
	ref   stageRef
	files [3][]byte
	err   error
}

// heldMarket 은 시장 하나의 읽은 단계들(쓴 순서)임. err 는 단계 목록(marketStages) 실패 — 그때 stages 는 비어 있음.
// 읽기 실패한 단계에서 그 시장 읽기를 멈춤(그 뒤 단계는 없음) — 판정 · 그리기 둘 다 그 단계에서 멈추므로 뒤는 쓰이지 않음.
type heldMarket struct {
	stages []heldStage
	err    error
}

// heldState 는 상태 루트(두 시장)를 한 번 읽은 값임 — 판정(judgeState)과 리포트 그리기(drawReport)가 이 바이트만 씀(다시 읽지 않음).
// root 는 경로 글자로만 씀(다른 판 기록일 때 제안하는 새 폴더 이름 — otherEditionRoot).
type heldState struct {
	root    string
	markets map[Market]heldMarket
}

// readState 는 상태 루트의 두 시장 모든 단계를 한 번 읽음(상태 단계 파일만 — marketStages · readStage). 실패는 값 안에 남겨
// 판정 · 그리기가 지금과 같은 자리 · 같은 문구로 멈추게 함(읽는 순서와 판정 순서가 갈려도 사유가 바뀌지 않게).
func readState(root string) heldState {
	s := heldState{root: root, markets: map[Market]heldMarket{}}
	for _, m := range []Market{MarketKR, MarketUS} {
		refs, err := marketStages(root, m)
		hm := heldMarket{err: err}
		for _, ref := range refs {
			files, err := readStage(ref)
			hm.stages = append(hm.stages, heldStage{ref: ref, files: files, err: err})
			if err != nil {
				break
			}
		}
		s.markets[m] = hm
	}
	return s
}

// verifyState 는 상태 루트를 읽어(readState) 판정함(judgeState) — verify · run 이 부름(판정 · 문구는 judgeState 그대로).
func verifyState(root string, cur *RulesStamp) (map[Market]verifiedMarket, int, error) {
	return judgeState(readState(root), cur)
}

// judgeState 는 한 번 읽은 상태(두 시장)를 검증함 — 디스크를 다시 읽지 않음. 돌려주는 원장은 다시 계산한 값 — 이어 쓰는 쪽(Run)은 파일을
// 다시 읽지 않고 이것을 씀(검증한 바이트와 이어 쓰는 바이트 사이의 틈을 없앰). 단계 0 은 오류가 아님(run 첫 실행) — 「빈 검증은 통과가 아님」 은 Verify 가 봄.
// cur 는 run 이 만든 지금 판(그 밖은 nil): 갈린 단계의 판이 cur 와 다르거나 없으면 state_other_edition, 같으면 state_mismatch.
// 찍힌 판이 지금 판과 달라도 바이트가 같으면 통과함(판은 갈린 까닭을 가르는 데만 씀).
func judgeState(s heldState, cur *RulesStamp) (map[Market]verifiedMarket, int, error) {
	root := s.root
	out := map[Market]verifiedMarket{}
	n := 0
	for _, m := range []Market{MarketKR, MarketUS} {
		hm := s.markets[m]
		if hm.err != nil {
			return nil, n, fmt.Errorf("%s: %s: %w", stateUnreadable, m, hm.err)
		}
		prev := NewLedger()
		var lastIn []byte
		var refs []stageRef
		for _, st := range hm.stages {
			ref := st.ref
			refs = append(refs, ref)
			where := fmt.Sprintf("%s %s", m, ref.day)
			if st.err != nil {
				return nil, n, fmt.Errorf("%s: %s: %w", stateUnreadable, where, st.err)
			}
			stored := st.files
			// 저장된 signals.json · accounts.json 이 JSON 으로 안 읽히면 「손상」 이 아니라 「못 읽음」 — 바이트 대조 전에 가름.
			for i := 1; i < len(stateFiles); i++ {
				if !json.Valid(stored[i]) {
					return nil, n, fmt.Errorf("%s: %s %s/%s 해석 실패(JSON 아님)", stateUnreadable, where, ref.stage, stateFiles[i])
				}
			}
			got, next, err := computeStage(prev, m, ref.day, ref.stage, stored[0])
			// 갈렸을 때만 그 단계에 찍힌 규칙 판을 덧붙임 — 판이 달라도 바이트가 같으면 통과.
			if err != nil {
				// run 에서 그 단계에 찍힌 판이 지금 판과 다르거나 없으면 다른 판 기록(다시 계산이 지금 규칙으로 안 되는 것) — 같거나 verify 면 못 읽음.
				if tail, other := otherEditionTail(root, stored[0], cur); other {
					return nil, n, fmt.Errorf("%s: %s %s: 다시 계산 실패: %w%s", stateOtherEdition, where, ref.stage, err, tail)
				}
				return nil, n, fmt.Errorf("%s: %s %s: 다시 계산 실패: %w%s", stateUnreadable, where, ref.stage, err, rulesStampNote(stored[0]))
			}
			if err := stageDiffError(root, where, ref.stage, got, stored, cur); err != nil {
				return nil, n, err
			}
			prev, lastIn = next, stored[0]
			n++
		}
		vm := verifiedMarket{refs: refs, ledger: prev}
		if lastIn != nil {
			var in struct {
				Day struct {
					TradingDays []string `json:"trading_days"`
					X           string   `json:"calendar_checked_from"`
					Gaps        []string `json:"calendar_window_gaps"`
				} `json:"day"`
			}
			// 방어용 — 같은 바이트를 computeStage 가 이미 해석했음.
			if err := json.Unmarshal(lastIn, &in); err != nil {
				return nil, n, fmt.Errorf("%s: %s %s: %w", stateUnreadable, m, refs[len(refs)-1].name(), err)
			}
			vm.days, vm.x, vm.gaps = in.Day.TradingDays, in.Day.X, in.Day.Gaps
		}
		out[m] = vm
	}
	return out, n, nil
}

// stageDiffError 는 한 단계의 다시 계산한 파일(got)과 저장본(stored)이 다르면 멈춤 오류를 만듦(같으면 nil).
// 첫 줄은 처음 갈린 파일 · 처음 갈린 곳(firstDiff)과 찍힌 판 단서, 그 뒤 줄들은 그 단계의 불일치 목록(항목 · 저장값 · 다시 계산한 값).
func stageDiffError(root, where, stage string, got, stored [3][]byte, cur *RulesStamp) error {
	first := 0
	for i := 1; i < len(stateFiles); i++ {
		if !bytes.Equal(got[i], stored[i]) {
			first = i
			break
		}
	}
	if first == 0 {
		return nil
	}
	var rows []string
	for i := first; i < len(stateFiles); i++ {
		if !bytes.Equal(got[i], stored[i]) {
			rows = append(rows, jsonDiffRows(stateFiles[i], stored[i], got[i])...)
		}
	}
	head := fmt.Sprintf("%s %s/%s 이 다시 계산한 값과 다름 — 처음 갈린 곳: %s", where, stage, stateFiles[first], firstDiff(first, got[first], stored[first]))
	reason, tail := stateMismatch, rulesStampNote(stored[0])
	if t, other := otherEditionTail(root, stored[0], cur); other {
		reason, tail = stateOtherEdition, t
	}
	return fmt.Errorf("%s: %s%s\n%s", reason, head, tail, diffListText(rows))
}

// otherEditionTail 은 run(cur != nil)에서 그 단계에 찍힌 규칙 판이 지금 판과 다르거나 없을 때 오류 끝에 붙일 문장임(두 판 · 해시 · 제안 폴더).
// verify(cur nil) · 같은 판 · inputs.json 을 못 읽음 · 판 모양이 틀림이면 ("", false) — 그때는 손상(state_mismatch · state_unreadable)으로 둠.
func otherEditionTail(root string, inRaw []byte, cur *RulesStamp) (string, bool) {
	if cur == nil {
		return "", false
	}
	var in struct {
		Rules *RulesStamp `json:"rules"`
	}
	if json.Unmarshal(inRaw, &in) != nil || (in.Rules != nil && checkRulesStamp(in.Rules, "", "", "") != nil) {
		return "", false
	}
	wasText := "없음(판 기록 전 옛 기록)"
	if was := in.Rules; was != nil {
		if *was == *cur {
			return "", false
		}
		wasText = was.Edition + " (sha256 " + was.SHA256 + ")"
	}
	return fmt.Sprintf(" — 이 단계를 쓴 규칙 판 %s · 지금 판 %s (sha256 %s) — 이어 가려면 새 상태 폴더에서 다시 시작: --state %s",
		wasText, cur.Edition, cur.SHA256, otherEditionRoot(root, *cur)), true
}

// otherEditionRoot 는 다른 판 단계를 만났을 때 제안하는 새 상태 폴더임: 지금 상태 루트 옆, 이름 = 루트 이름 + "-rules-" + 지금 판 글자.
// 도구는 이 폴더를 만들거나 옮기지 않음 — 사람이 읽고 고르게 출력만 함(사람 「조용히 새 폴더를 만들고 넘어가면 아무도 모른다」).
func otherEditionRoot(root string, cur RulesStamp) string {
	clean := filepath.Clean(root)
	return filepath.Join(filepath.Dir(clean), filepath.Base(clean)+"-rules-"+cur.Edition)
}

// diffListText 는 불일치 목록 문단임(상한 stateDiffMax 줄, 넘으면 「외 N건」). 뒤 단계는 견주지 않는다는 것을 같이 적음.
func diffListText(rows []string) string {
	var b strings.Builder
	b.WriteString("  불일치 목록(처음 갈린 단계만 — 뒤 단계는 견주지 않음: 앞 단계가 갈리면 뒤 단계의 비교는 뜻이 없음):")
	for i, r := range rows {
		if i == stateDiffMax {
			fmt.Fprintf(&b, "\n  - … 외 %d건", len(rows)-stateDiffMax)
			break
		}
		b.WriteString("\n  - " + r)
	}
	if len(rows) == 0 {
		b.WriteString("\n  - (JSON 값은 같고 직렬화 바이트만 다름)")
	}
	return b.String()
}

// jsonDiffRows 는 저장본과 다시 계산한 값을 JSON 값으로 견줘 다른 잎마다 한 줄(「파일 경로: 저장값 … · 다시 계산한 값 …」)을 냄.
// 어느 쪽이든 JSON 으로 못 읽으면 파일 전체를 한 줄로(저장본이 손상된 경우). 순서는 경로 순(객체 키는 정렬, 배열은 번호 순).
func jsonDiffRows(file string, stored, got []byte) []string {
	var a, b any
	da, db := json.NewDecoder(bytes.NewReader(stored)), json.NewDecoder(bytes.NewReader(got))
	da.UseNumber()
	db.UseNumber()
	if da.Decode(&a) != nil || db.Decode(&b) != nil {
		return []string{diffRow(file, "", short(stored), short(got))}
	}
	var rows []string
	jsonDiffWalk(file, "", a, b, &rows)
	return rows
}

// absent 는 한쪽에만 있는 자리의 표기임.
const absent = "(없음)"

func jsonDiffWalk(file, path string, a, b any, rows *[]string) {
	switch x := a.(type) {
	case map[string]any:
		if y, ok := b.(map[string]any); ok {
			keys := make([]string, 0, len(x)+len(y))
			for k := range x {
				keys = append(keys, k)
			}
			for k := range y {
				if _, dup := x[k]; !dup {
					keys = append(keys, k)
				}
			}
			sort.Strings(keys)
			for _, k := range keys {
				va, oka := x[k]
				vb, okb := y[k]
				p := path + "." + k
				switch {
				case !oka:
					*rows = append(*rows, diffRow(file, p, absent, enc(vb)))
				case !okb:
					*rows = append(*rows, diffRow(file, p, enc(va), absent))
				default:
					jsonDiffWalk(file, p, va, vb, rows)
				}
			}
			return
		}
	case []any:
		if y, ok := b.([]any); ok {
			for i := range max(len(x), len(y)) {
				p := fmt.Sprintf("%s[%d]", path, i)
				switch {
				case i >= len(x):
					*rows = append(*rows, diffRow(file, p, absent, enc(y[i])))
				case i >= len(y):
					*rows = append(*rows, diffRow(file, p, enc(x[i]), absent))
				default:
					jsonDiffWalk(file, p, x[i], y[i], rows)
				}
			}
			return
		}
	}
	if ea, eb := enc(a), enc(b); ea != eb {
		*rows = append(*rows, diffRow(file, path, ea, eb))
	}
}

// diffRow 는 불일치 목록 한 줄임 — 순서는 「항목 · 저장값 · 다시 계산한 값」(사람 회신 그대로).
func diffRow(file, path, stored, got string) string {
	if path == "" {
		path = "(전체)"
	}
	return fmt.Sprintf("%s %s: 저장값 %s · 다시 계산한 값 %s", file, strings.TrimPrefix(path, "."), stored, got)
}

func enc(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "(표기 불가)"
	}
	return short(b)
}

// short 는 한 칸 표기를 stateDiffValueMax 글자로 자르고 줄바꿈을 없앰(오류 문구가 다른 줄인 척하지 못하게).
func short(b []byte) string {
	s := strings.Join(strings.Fields(string(b)), " ")
	if r := []rune(s); len(r) > stateDiffValueMax {
		return string(r[:stateDiffValueMax]) + "…"
	}
	return s
}
