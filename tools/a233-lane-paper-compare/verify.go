package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// verify.go 는 재현 검증임(design D8 「재현」): 저장된 inputs.json 만으로 시장마다 첫 단계부터 원장을 다시 이어 계산해
// signals.json · accounts.json 이 저장본과 바이트 동일한지 봄. 외부 호출 · 시계 읽기 0(상태 디렉터리 읽기와 순수 계산뿐).
// 다시 계산한 원장으로 다음 단계를 이으므로 중간 날 삭제 · 날 뒤바뀜은 다음 단계 계산이나 날짜 대조에서 걸림.
// 한계: 마지막 날을 통째로 지우면 그 뒤에 참조하는 단계가 없어 잡지 못함.

// Verify 는 검증한 단계 수를 돌려주거나 처음 갈린 날 · 파일 · 계좌를 담은 오류를 돌려줌. 단계가 하나도 없으면 오류(빈 검증은 통과가 아님).
func Verify(root string) (int, error) {
	n := 0
	for _, m := range []Market{MarketKR, MarketUS} {
		refs, err := marketStages(root, m)
		if err != nil {
			return n, fmt.Errorf("verify: %w", err)
		}
		prev := NewLedger()
		for _, ref := range refs {
			where := fmt.Sprintf("%s %s", m, ref.day)
			stored, err := readStage(ref)
			if err != nil {
				return n, fmt.Errorf("verify: %s: %w", where, err)
			}
			got, next, err := computeStage(prev, m, ref.day, ref.stage, stored[0])
			// 갈렸을 때만 그 단계에 찍힌 규칙 판을 덧붙임(D10 111 「정정」 — 지금 코드의 판은 만들지 않음) — 판이 달라도 바이트가 같으면 통과.
			if err != nil {
				return n, fmt.Errorf("verify: %s %s: 다시 계산 실패: %w%s", where, ref.stage, err, rulesStampNote(stored[0]))
			}
			for i := 1; i < len(stateFiles); i++ {
				if !bytes.Equal(got[i], stored[i]) {
					return n, fmt.Errorf("verify: %s %s/%s 이 다시 계산한 값과 다름 — 처음 갈린 곳: %s%s", where, ref.stage, stateFiles[i], firstDiff(i, got[i], stored[i]), rulesStampNote(stored[0]))
				}
			}
			prev = next
			n++
		}
	}
	if n == 0 {
		return 0, errors.New("verify: 검증할 상태 단계가 없음")
	}
	return n, nil
}

// firstDiff 는 accounts.json 이면 처음 갈린 자리(입력 해시 · 계좌 · 진행 · 기록)를, signals.json 이면 처음 갈린 후보 번호를 말함.
func firstDiff(file int, got, stored []byte) string {
	if file == 1 {
		var a, b []json.RawMessage
		if json.Unmarshal(got, &a) != nil || json.Unmarshal(stored, &b) != nil {
			return "signals.json 해석 실패"
		}
		for i := range min(len(a), len(b)) {
			if !bytes.Equal(a[i], b[i]) {
				return fmt.Sprintf("후보 %d", i)
			}
		}
		return fmt.Sprintf("후보 수 %d ≠ %d", len(a), len(b))
	}
	var a, b StageAccounts
	if json.Unmarshal(got, &a) != nil || json.Unmarshal(stored, &b) != nil {
		return "accounts.json 해석 실패"
	}
	if a.InputsSHA256 != b.InputsSHA256 {
		return "inputs.json(sha256 — 입력이 바뀜)"
	}
	same := func(x, y any) bool {
		bx, _ := json.Marshal(x)
		by, _ := json.Marshal(y)
		return bytes.Equal(bx, by)
	}
	for i := range max(len(a.Ledger.Accounts), len(b.Ledger.Accounts)) {
		if i >= len(a.Ledger.Accounts) || i >= len(b.Ledger.Accounts) {
			return "계좌 수"
		}
		id := a.Ledger.Accounts[i].ID
		if !same(a.Ledger.Accounts[i], b.Ledger.Accounts[i]) || !same(a.Trades[id], b.Trades[id]) {
			return "계좌 " + id
		}
	}
	if !same(a.Trades, b.Trades) {
		return "체결 기록(계좌 밖 키)"
	}
	if !same(a.Ledger.Progress, b.Ledger.Progress) {
		return "진행 상태"
	}
	if !same(a.Events, b.Events) {
		return "기록(events)"
	}
	return "직렬화 바이트"
}
