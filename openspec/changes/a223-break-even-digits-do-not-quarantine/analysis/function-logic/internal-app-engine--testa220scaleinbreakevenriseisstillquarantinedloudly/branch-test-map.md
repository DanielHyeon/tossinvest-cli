# Branch Test Map: TestA220ScaleInBreakEvenRiseIsStillQuarantinedLoudly(삭제됨)

- Source: `internal/app/engine/a220_same_stage_recovery_test.go` (202-219) — base 판, 이름 변경으로 삭제(Go 소스 = base `412636f8d` 와 같은 바이트). AST branches 5.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`, 편집 전 HEAD).
- a223 의 새 시험(design 「시험」 1~7)은 3.1 RED 에서 이 표에 더함.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `range at 203:2` | `for _, on := range []bool{false, true} {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B2 | `if at 206:3` | `if r.cycles[0].quarantined {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B3 | `if at 209:3` | `if !r.cycles[1].quarantined \|\| r.cycles[1].reason != journal.QuarantineReasonAmbiguousRecovery {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B4 | `if at 212:3` | `if got := r.h.alerts.count(obs.EventExitSnapshotQuarantined); got == 0 {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |
| B5 | `for at 215:3` | `for i := 2; i < len(r.cycles); i++ {` | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 | 해당 없음(편집 전) | 해당 없음(시험 함수) |

- a223 3.3 base 표시: 새 이름 함수는 base 에 없어 「수정된 기존 함수」 가 아님(WORKFLOW 「Function Logic Map」). 재정의 내용 · RED 는 `analysis/tdd/red.txt`(design 시험 4).
