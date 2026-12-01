# Function Logic Map: `newA206Fixture`

- Source: `internal/journal/a206_exit_evidence_compact_test.go` (74-171, 편집 뒤 — base 74-170)
- Qualified function: `newA206Fixture` (시험 픽스처 함수)
- Revision: `current` (편집 뒤, `source_sha256` 42e8fa3ee4b9e7b2…; base 파일 1d20cbca018779e2…)
- AST evidence: `ast.json` — AST branches 18 · returns 2(88:105 주입 클로저, 170:2 본 함수)
- Risk scan: `risk-pattern-report.md`
- 편집(design D4): U 포지션의 attempt 를 공유 헬퍼 `insertAttempt`(RECORDED 고정) 대신 `a211InsertAttempt(…, NOT_DISPATCHED, 1)`
  (145)로, 주석 두 줄. 공유 헬퍼 `insertAttempt`(`schema_test.go:750`)는 무변경. RECORDED 의 「대상 아님」은 a211 T1 이 봄.

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `exitFixture(t)` 저널 | 빈 시험 저널 | 시험 헬퍼 | `t.Fatal` |
| 포지션 C · L · U · O · K · Q | 술어 갈래별 하나씩 | 이 함수 | 픽스처 단언 실패면 `t.Fatalf`(B8 · B10) |

불변식: `f.targets` 는 손으로 고른 정답(술어 SQL 을 쓰지 않음). U 의 두 행(보류 판정 행 · 무장 u1 행)은 대상 — u1 의 attempt 는 해소 상태 ·
주문 번호 없음이라 a211 술어에서도 대상임.

## Branches and early returns

| Branch | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|
| B1 | `range at 85:2` C 의 무장 넷 | 무장 · 거절 | — | 이 픽스처를 쓰는 a206 시험 셋 |
| B2 | `if at 86:3` c1 이면 a207 반복 술어 주입 | 전역 `repeatsARefusedArmTx` 를 잠시 바꿈 | return 줄 88 주입 클로저 반환 | 같음 |
| B3 | `else at 94:10` c1 아님 | 무장 | — | 같음 |
| B4 | `if at 91:4` c1 무장 오류 | `t.Fatal` | — | 같음 |
| B5 | `if at 94:10` 무장 오류 | `t.Fatal` | — | 같음 |
| B6 | `if at 97:3` c0~c2 거절 | `a207Refuse` | — | 같음 |
| B7 | `range at 101:2` c2 · c3 압축 확인 | — | — | 같음 |
| B8 | `if at 102:3` 압축 아님 | `t.Fatalf` | — | 같음 |
| B9 | `range at 107:2` c0 · c1 전체 증거 확인 | — | — | 같음 |
| B10 | `if at 108:3` 전체 증거 아님 | `t.Fatalf` | — | 같음 |
| B11 | `if at 118:2` L 무장 오류 | `t.Fatal` | — | 같음 |
| B12 | `if at 124:2` l1b 삽입 오류 | `t.Fatal` | — | 같음 |
| B13 | `if at 136:2` U 보류 판정 기록 오류 | `t.Fatal` | — | 같음 |
| B14 | `if at 140:2` U 무장 오류 | `t.Fatal` | — | 같음(편집 지점 145 는 이 분기 뒤 직선 구간) |
| B15 | `if at 150:2` O 무장 오류 | `t.Fatal` | — | 같음 |
| B16 | `range at 160:2` C · L · U 닫기 | positions · exit_states 갱신 | — | 같음 |
| B17 | `if at 163:2` K 닫기 오류 | `t.Fatal` | — | 같음 |
| B18 | `if at 166:2` Q completed 오류 | `t.Fatal` | — | 같음 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `a211InsertAttempt`(a211 새 헬퍼, `a211_compaction_spares_unsettled_test.go`) | U 의 해소 상태 attempt | 오류 = `t.Fatalf` | AST 145 |
| `insertIntent` · `insertAttemptWithBrokerOrder` · `a207Arm` · `a207Refuse` · `a206Position` · `a206Flat` | 갈래별 행 | 시험 헬퍼 | AST |

## State mutations and fallbacks

- 시험 저널만. B2 의 전역 주입은 같은 분기 안에서 되돌림.

## Safety conclusion

- Safe edit boundary: U 의 attempt 상태 하나만 바뀜(RECORDED → NOT_DISPATCHED). 대상 정답 집합 · 다른 포지션 무변경.
- High-risk impact: no(시험). base 판 픽스처를 a211 술어에 돌리면 a206 시험 셋이 FAIL(관측: `TestA206CompactionEmptiesOnlyClosedUnlinkedEvidence`
  「want 5 targets」 등, 2026-12-01) — U 의 RECORDED 가 이제 대상이 아니기 때문이고, 그것이 이 편집의 이유.
