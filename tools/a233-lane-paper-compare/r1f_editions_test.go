package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

// r1f_editions_test.go 는 r1f(판 올림 2026-12-14 → 2026-12-15, 사람 결정 D10 111 (ㅂ) · D10 125 (바))의 시험임:
// 지난 판 거울 파일은 옛 기록의 판 도장(sha256)이 가리키는 바이트라 지우거나 제자리에서 고치면 사람이 sha256sum 으로 맞대 볼 수 없음.
// 표류 시험(TestRulesFileMatchesCode)은 지금 판 파일만 견주므로, 지난 판 파일의 바이트는 여기서 sha256 전문으로 고정함.

// rulesPastEditions 는 지난 판 → 그 파일 바이트의 sha256 전문임(docs/a233-rules-editions.md 판 표와 같은 값).
// 판을 올리면 바로 앞 판(올리기 전의 rulesMirrorEdition)을 이 표에 더함 — 안 더하면 아래 시험의 「표에 없는 파일」 이 실패함.
var rulesPastEditions = map[string]string{
	"2026-12-13":  "391b1e9ac53721ac238d28da26523d0a220a91a146b721558f81dcb430ef2d1e",
	"2026-12-14":  "cc5e15be82ce1d6fe21fcf9af132b68e6fc4ddcb2e2fc65a347640f9ddefac1d",
	"2026-12-15":  "d42dbbc5b5724afb5a90394e4cee3a0a1b5dcb19f203037b681fa8410bcb2b52", // r1k(판 올림 2026-12-15 → 2026-12-20)에서 더함
	"2026-12-20":  "f280bc9d4fb2dc3e839e47df18219b421d3367f1a8818887f917777acc47e00d", // r1l(판 올림 2026-12-20 → 2026-12-20b)에서 더함
	"2026-12-20b": "58b60f2a0219f93ea5d14e0727e60ea3773f21d069524be720f9274c4670fe62", // 리뷰 넷 수리(판 올림 2026-12-20b → 2026-12-21, D10 144)에서 더함
	"2026-12-21":  "b6e2f0c92d4f02e616be28c36eea588710b3df9b6d3728251aef2d99dd8201ef", // KR 접수일 보수 규칙(판 올림 2026-12-21 → 2026-12-21b, D10 151)에서 더함
	"2026-12-21b": "cda07ce2571d6ca522a02c3743fb609ce6b4be510e7b9197634c1357e56863ad", // EDGAR 채점 입력 규칙(판 올림 2026-12-21b → 2026-12-23, D10 164)에서 더함
	"2026-12-23":  "240059ced1c4d0da260816b9ea335456d7cf9078ff779888a15599a4445dac91", // 개념 섞임 · 기간 차이 결측(판 올림 2026-12-23 → 2026-12-23b, D10 165)에서 더함
	"2026-12-23b": "231dc1e0c201e8f692315349f778ea06efc83c275fe4640170a198c70016ce4d", // EDGAR cik 형 수리(판 올림 2026-12-23b → 2026-12-25, D10 178)에서 더함
	"2026-12-25":  "3fb418467d05de94b7b8d294371f3a6f5bb2716bf7f61090198115cd7367e2c6", // US 갭 프록시 교체(판 올림 2026-12-25 → 2026-12-25b, D10 180)에서 더함
}

// TestRulesPastEditionFilesKept 는 ① 지금 판이 지난 판 표에 없음(판을 안 올렸거나 옛 판으로 되돌린 것을 잡음) ② 지난 판 파일마다
// 바이트가 표의 sha256 그대로임(지움 · 제자리 고침을 잡음) ③ rules/ 폴더의 파일은 지난 판들 + 지금 판 하나뿐임(판을 올리고 표에
// 앞 판을 안 더한 것 · 판 이름 없는 파일을 잡음)을 고정함.
func TestRulesPastEditionFilesKept(t *testing.T) {
	if _, ok := rulesPastEditions[rulesMirrorEdition]; ok {
		t.Errorf("지금 판 %s 이 지난 판 표에 있음 — 판을 올리지 않았거나 옛 판으로 되돌림", rulesMirrorEdition)
	}
	dir := filepath.Join(officialToolDir(t), "rules")
	want := map[string]bool{"rules-" + rulesMirrorEdition + ".json": true}
	for ed, sum := range rulesPastEditions {
		name := "rules-" + ed + ".json"
		want[name] = true
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Errorf("지난 판 %s 파일 없음: %v", ed, err)
			continue
		}
		got := sha256.Sum256(b)
		if h := hex.EncodeToString(got[:]); h != sum {
			t.Errorf("지난 판 %s 파일 sha256 %s, want %s — 옛 기록이 가리키는 바이트가 바뀜", ed, h, sum)
		}
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		if !want[e.Name()] {
			t.Errorf("rules/ 에 판 표에 없는 파일 %s — 판을 올렸으면 앞 판을 rulesPastEditions 에 더함", e.Name())
		}
		delete(want, e.Name())
	}
	for name := range want {
		t.Errorf("rules/ 에 %s 없음", name)
	}
}
