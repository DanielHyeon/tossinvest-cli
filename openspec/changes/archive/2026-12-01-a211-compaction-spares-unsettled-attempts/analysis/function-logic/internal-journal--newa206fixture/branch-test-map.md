# Branch Test Map: `newA206Fixture`

- Source: `internal/journal/a206_exit_evidence_compact_test.go` (74-171)
- AST branches 18. 시험 픽스처라 「Test」 칸은 이 픽스처를 쓰는 시험의 관측임: `TestA206CompactionEmptiesOnlyClosedUnlinkedEvidence` ·
  `TestA206ReadersAgreeAfterCompaction` · `TestA206AnAnchorlessCompactRowDoesNotSwallowTheTargets`.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `range at 85:2` | C 무장 넷 | `TestA206CompactionEmptiesOnlyClosedUnlinkedEvidence` | 해당 없음(픽스처 편집) | PASS |
| B2 | `if at 86:3` | c1 주입 | 같음 | 해당 없음 | PASS |
| B3 | `else at 94:10` | c1 아님 | 같음 | 해당 없음 | PASS |
| B4 | `if at 91:4` | c1 무장 오류 | 같음 | 해당 없음 | PASS(발화 안 함) |
| B5 | `if at 94:10` | 무장 오류 | 같음 | 해당 없음 | PASS(발화 안 함) |
| B6 | `if at 97:3` | 거절 | 같음 | 해당 없음 | PASS |
| B7 | `range at 101:2` | 압축 확인 | 같음 | 해당 없음 | PASS |
| B8 | `if at 102:3` | 압축 아님 | 같음 | 해당 없음 | PASS(발화 안 함) |
| B9 | `range at 107:2` | 전체 증거 확인 | 같음 | 해당 없음 | PASS |
| B10 | `if at 108:3` | 전체 증거 아님 | 같음 | 해당 없음 | PASS(발화 안 함) |
| B11 | `if at 118:2` | L 무장 오류 | 같음 | 해당 없음 | PASS(발화 안 함) |
| B12 | `if at 124:2` | l1b 삽입 오류 | 같음 | 해당 없음 | PASS(발화 안 함) |
| B13 | `if at 136:2` | U 보류 판정 오류 | 같음 | 해당 없음 | PASS(발화 안 함) |
| B14 | `if at 140:2` | U 무장 오류(편집 지점 145 직전) | `TestA206CompactionEmptiesOnlyClosedUnlinkedEvidence` · `TestA206ReadersAgreeAfterCompaction` | base 판 픽스처 + a211 술어: 두 시험 FAIL(「want 5 targets」 · 「emptied row … reads as …」) | PASS |
| B15 | `if at 150:2` | O 무장 오류 | 같음 | 해당 없음 | PASS(발화 안 함) |
| B16 | `range at 160:2` | 닫기 | 같음 | 해당 없음 | PASS |
| B17 | `if at 163:2` | K 닫기 오류 | 같음 | 해당 없음 | PASS(발화 안 함) |
| B18 | `if at 166:2` | Q completed 오류 | 같음 | 해당 없음 | PASS(발화 안 함) |
