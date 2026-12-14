package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// rules_stamp.go 는 단계 기록 · run 출력 · 리포트 · verify 에 찍는 규칙 판임(R1 2부, 사람 결정 D10 111 「판 표기는 R1 로트에 넣습니다」).
// 판 = 판 글자(rulesMirrorEdition) + 코드가 rulesMirror() 로 만든 거울 바이트의 SHA-256. 판 글자만 찍지 않는 까닭: 규칙 상수를 바꾸고
// 판을 안 올린 기록이 옛 판 이름을 달고 나가는 것을 막음(D10 111 (ㄱ)). rules/ 파일은 읽지 않음 — 정본은 여전히 코드이고,
// 표류 시험(TestRulesFileMatchesCode)이 「파일 바이트 = 이 바이트」 를 지키므로 사람이 sha256sum 으로 기록과 파일을 맞대 볼 수 있음.
// 한계: 거울에 없는 값 · 로직 변경은 이 값에 안 잡힘(analysis/measurements/r1-unmirrored-numbers.txt).
// 판은 inputs.json 의 rules 칸에만 있고 accounts.json 의 inputs_sha256 은 그 칸을 뺀 입력 바이트만 덮음(state.go stageInputsHash, D10 118 A) —
// 판만 다르고 입력이 같으면 accounts.json 이 같고, 판 도장만 고친 inputs.json 은 verify 를 통과함(판 모양은 checkRulesStamp 가 봄).

// RulesStamp 는 inputs.json 의 규칙 판 기록임(없으면 옛 기록 — omitempty 로 그 바이트는 이 필드가 없던 때와 같음).
type RulesStamp struct {
	Edition string `json:"edition"`
	SHA256  string `json:"sha256"`
}

// stageRulesStamp 는 Run · run 출력이 판을 만드는 자리임(판을 만드는 곳은 Run · runCommand 뿐 — rules-dump 는 거울 바이트만 찍고, verify · report 는 기록된 판만 읽음) — 판을 만들 수 없을 때 단계를 쓰지 않는지 시험이 오류를 끼우는 seam(생산 값은 rulesStamp).
var stageRulesStamp = rulesStamp

// rulesStamp 는 지금 코드의 규칙 판을 만듦(거울 바이트를 메모리에서 만들어 해시 — 파일 읽기 0).
func rulesStamp() (RulesStamp, error) {
	b, err := rulesMirror()
	if err != nil {
		return RulesStamp{}, fmt.Errorf("a233: rules stamp: %w", err)
	}
	sum := sha256.Sum256(b)
	return RulesStamp{Edition: rulesMirrorEdition, SHA256: hex.EncodeToString(sum[:])}, nil
}

// label 은 사람이 읽는 판 표기임(판 글자 + sha256 앞 12자). 모양이 틀린 기록에서도 멈추지 않게 짧으면 있는 만큼만 씀.
func (s RulesStamp) label() string {
	h := s.SHA256
	if len(h) > 12 {
		h = h[:12]
	}
	return s.Edition + " (sha256 " + h + ")"
}

// rulesEditionMax 는 판 글자 길이 상한(바이트)임 — 판 글자는 리포트 · verify 문장 한 줄에 그대로 실리므로 짧게 묶음(D10 111 「정정」).
const rulesEditionMax = 32

// checkRulesStamp 는 기록된 판의 모양을 확인함(checkStageInput — run 쓰기 · verify 재계산이 같이 지남). 없으면(옛 기록) 통과.
// 판 글자는 0-9A-Za-z.- 만 받음 — 손으로 고친 판 글자의 줄바꿈 · 공백이 리포트 줄을 쪼개거나 다른 줄인 척하지 못하게. 가드마다 문구가 다름.
func checkRulesStamp(s *RulesStamp, m Market, day, stage string) error {
	if s == nil {
		return nil
	}
	switch {
	case s.Edition == "":
		return fmt.Errorf("a233: %s %s %s rules edition is empty", m, day, stage)
	case len(s.Edition) > rulesEditionMax:
		return fmt.Errorf("a233: %s %s %s rules edition has %d bytes, max %d", m, day, stage, len(s.Edition), rulesEditionMax)
	case strings.Trim(s.Edition, "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz.-") != "":
		return fmt.Errorf("a233: %s %s %s rules edition must be 0-9A-Za-z.- only", m, day, stage)
	case len(s.SHA256) != sha256.Size*2:
		return fmt.Errorf("a233: %s %s %s rules sha256 has %d chars, want %d", m, day, stage, len(s.SHA256), sha256.Size*2)
	case strings.Trim(s.SHA256, "0123456789abcdef") != "":
		return fmt.Errorf("a233: %s %s %s rules sha256 must be lowercase hex", m, day, stage)
	}
	return nil
}

// rulesStampNote 는 verify 가 갈린 단계에 찍힌 판을 오류 끝에 붙일 문장임(판 없거나 못 읽으면 빈 값).
// 지금 코드의 판과 견주지 않음 — verify 는 판을 만들지 않음(만들면 거울 트리를 거쳐 네트워크 파일 선언에 닿음, D10 111 「정정」).
// 판이 달라도 다시 계산한 바이트가 같으면 verify 는 통과함 — 이 문장은 갈린 까닭을 짚는 단서일 뿐 거절 사유가 아님.
func rulesStampNote(inRaw []byte) string {
	var in struct {
		Rules *RulesStamp `json:"rules"`
	}
	// 모양이 틀린 판은 옮겨 적지 않음 — 그 사유는 다시 계산 실패 문장(checkStageInput)에 이미 있음.
	if json.Unmarshal(inRaw, &in) != nil || in.Rules == nil || checkRulesStamp(in.Rules, "", "", "") != nil {
		return ""
	}
	return " — 이 단계에 찍힌 규칙 판 " + in.Rules.label()
}

// rulesReportLine 은 리포트 머리의 판 줄임: 읽은 단계의 판별 단계 수(판 글자 · sha 정렬)와 판 없는 단계 수.
// 묶음(판 없음도 한 묶음)이 둘 이상이면 줄 끝에 「섞임」 을 적음(조용히 넘어가지 않음). 리포트는 지금 코드의 판을 만들지 않음(D10 111 「정정」).
func rulesReportLine(stamps []*RulesStamp) string {
	count := map[RulesStamp]int{}
	none := 0
	for _, s := range stamps {
		if s == nil {
			none++
			continue
		}
		count[*s]++
	}
	keys := make([]RulesStamp, 0, len(count))
	for k := range count {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b RulesStamp) int {
		if c := strings.Compare(a.Edition, b.Edition); c != 0 {
			return c
		}
		return strings.Compare(a.SHA256, b.SHA256)
	})
	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s 단계 %d", k.label(), count[k]))
	}
	if none > 0 {
		parts = append(parts, fmt.Sprintf("판 기록 없음 단계 %d", none))
	}
	line := "규칙 판 — 기록: " + strings.Join(parts, " · ")
	if len(parts) > 1 {
		line += " — **섞임**"
	}
	return line
}
