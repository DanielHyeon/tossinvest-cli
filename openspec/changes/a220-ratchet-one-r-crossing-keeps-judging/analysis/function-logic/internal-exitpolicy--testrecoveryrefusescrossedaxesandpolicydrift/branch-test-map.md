# Branch Test Map: `TestRecoveryRefusesCrossedAxesAndPolicyDrift`

- Source: `internal/exitpolicy/recovery_test.go` (34-82) — 편집 후 판(a220 3.2 GREEN `d734beead` + 4.3 처분 doc 주석 · 시험 보강). AST branches 7.
- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt` 에서 FAIL 한 것. GREEN: 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 36:2` | `if err != nil {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수 — RED 는 red.txt 에서 이 함수 자체가 FAIL) | 해당 없음(시험 함수) |
| B2 | `if at 41:2` | `if _, _, err := SelectRecoverySnapshot(&saved, crossed); !errors.Is(err, ErrRecoveryAmbiguous) {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수 — RED 는 red.txt 에서 이 함수 자체가 FAIL) | 해당 없음(시험 함수) |
| B3 | `if at 47:2` | `if _, _, err := SelectRecoverySnapshot(&saved, drifted); !errors.Is(err, ErrRecoveryIdentity) {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수 — RED 는 red.txt 에서 이 함수 자체가 FAIL) | 해당 없음(시험 함수) |
| B4 | `if at 54:2` | `if _, _, err := SelectRecoverySnapshot(&saved, immutable); !errors.Is(err, ErrRecoveryIdentity) {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수 — RED 는 red.txt 에서 이 함수 자체가 FAIL) | 해당 없음(시험 함수) |
| B5 | `if at 63:2` | `if got, source, err := SelectRecoverySnapshot(&saved, sameStage); err != nil \|\| source != RecoveryRecomputed \|\| got != sameStage {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수 — RED 는 red.txt 에서 이 함수 자체가 FAIL) | 해당 없음(시험 함수) |
| B6 | `if at 71:2` | `if _, _, err := SelectRecoverySnapshot(&saved, retreated); !errors.Is(err, ErrRecoveryAmbiguous) {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수 — RED 는 red.txt 에서 이 함수 자체가 FAIL) | 해당 없음(시험 함수) |
| B7 | `if at 79:2` | `if _, _, err := SelectRecoverySnapshot(&saved, otherProtection); !errors.Is(err, ErrRecoveryIdentity) {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(시험 함수 — RED 는 red.txt 에서 이 함수 자체가 FAIL) | 해당 없음(시험 함수) |
