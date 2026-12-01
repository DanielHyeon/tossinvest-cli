# Branch Test Map: `TestA206CompactApplyBacksUpEmptiesAndAudits`

- Source: `cmd/tossctl/a206_exit_evidence_compact_test.go` (178-209)
- AST branches 7. 시험 함수 자체라 「Test」 칸은 그것을 실행하는 관측임.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 182:2` | 적용 성공 | `TestA206CompactApplyBacksUpEmptiesAndAudits` | 해당 없음(시험 편집) | PASS |
| B2 | `if at 185:2` | `emptied=1` 출력 | 같음 | 해당 없음 | PASS |
| B3 | `if at 189:2` | 백업 하나 | 같음 | 해당 없음 | PASS |
| B4 | `if at 193:2` | audit 열기 | 같음 | 해당 없음 | PASS |
| B5 | `if at 197:2` | audit 읽기 | 같음 | 해당 없음 | PASS |
| B6 | `if at 201:2` | 두 줄 · 끝 줄이 승인 · 백업을 담음 | 같음 | base 판 단언(1 줄)을 GREEN 코드에 돌려 FAIL 관측(a206_exit_evidence_compact_test.go:202) | PASS |
| B7 | `if at 206:2` | 두 번째 적용 0 행 | 같음 | 해당 없음 | PASS |
