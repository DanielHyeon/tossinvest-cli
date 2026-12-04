# Function Logic Map: `TestA220ScaleInBreakEvenRiseIsStillQuarantinedLoudly`

- Source: `internal/app/engine/a220_same_stage_recovery_test.go` (202-219)
- Qualified: `TestA220ScaleInBreakEvenRiseIsStillQuarantinedLoudly`
- Revision: `base` — a223 3.1 에서 `TestA220ScaleInBreakEvenDigitsKeepJudging` 으로 이름이 바뀌어 삭제된 base 함수(편집 전 판(Go 소스 = base `412636f8d` 와 같은 바이트), `source_sha256` e7714bffaf64aaad…
- AST evidence: `ast.json` — AST branches 5 · returns 0 · calls 8
- Risk scan: `risk-pattern-report.md`
- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.

**역할.** a220 시험 11b(현재 동작 고정): 토글 OFF · ON(B1 range) 마다 수량 6 RATCHET 에 71700 → 71750+추가 매수 1 → 69000 → 67000 주기를 돌려, 추가 매수 전 격리 없음(B2), 둘째 주기 `ambiguous_recovery` 격리(B3), 격리 경보 1 이상(B4), 셋째 · 넷째 주기 발의 0(B5 — `placedAt` 기대 인자 없음 = 발의 목록이 비어야 함, 격리로 손절 정지)을 단언.

**a223 편집 예정(design · edit-surface).** design 「시험」 4: 이름을 새 규칙으로 바꾸고 B3 · B4 의 기대를 뒤집음(둘째 주기 격리 0 · 경보 0), B5 의 기대를 손절 발의(`sell` 전량)로. 정확한 새 이름 · 주기별 기대 문자열은 3.1 RED 에서 정함 — Manager freeze 전. B1 · B2 무편집. D1 사본(후보 c) 실측: E4 둘째 주기 격리가 사라져 이 시험이 FAIL(증거 A-5 · edit-surface §5).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `a220Run(t, on, "6", steps)` | 합성 값(KR 005930 · 진입 70000 · 수량 6 → 7, 본전 …248995 → …248997) | 같은 파일 하네스(a218Harness) | — |

불변식: 시험 함수 — 합성 저널(임시 파일) · 가짜 주문 게이트웨이만, 실계좌 · 운영 저널 접근 없음.

## Branches and early returns

Exact AST return positions: 

| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|---|
| B1 | `range at 203:2` | `for _, on := range []bool{false, true} {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B2 | `if at 206:3` | `if r.cycles[0].quarantined {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B3 | `if at 209:3` | `if !r.cycles[1].quarantined \|\| r.cycles[1].reason != journal.QuarantineReasonAmbiguousRecovery {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B4 | `if at 212:3` | `if got := r.h.alerts.count(obs.EventExitSnapshotQuarantined); got == 0 {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |
| B5 | `for at 215:3` | `for i := 2; i < len(r.cycles); i++ {` | 원문 참조(편집 전) | — | 자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐 |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `fmt.Sprintf` | 기계 열거(pre-edit) | 원문 L204 참조 | AST L204 |
| `a220Run` | 기계 열거(pre-edit) | 원문 L205 참조 | AST L205 |
| `t.Fatalf` | 기계 열거(pre-edit) | 원문 L207 참조 | AST L207 |
| `r.h.alerts.count` | 기계 열거(pre-edit) | 원문 L212 참조 | AST L212 |
| `len` | 기계 열거(pre-edit) | 원문 L215 참조 | AST L215 |
| `r.placedAt` | 기계 열거(pre-edit) | 원문 L216 참조 | AST L216 |

## State mutations and fallbacks

- 이 번들은 편집 전 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a223 편집 뒤(3.3) 다시 만듦.

## Safety conclusion

- Safe edit boundary: 함수 이름 · B3 · B4 단언 · B5 의 `placedAt` 기대 인자.
- High-risk impact: 간접(손절 판정 정지 여부를 고정하는 시험).

- a223 3.3 base 표시: 새 이름 함수는 base 에 없어 「수정된 기존 함수」 가 아님(WORKFLOW 「Function Logic Map」). 재정의 내용 · RED 는 `analysis/tdd/red.txt`(design 시험 4).
