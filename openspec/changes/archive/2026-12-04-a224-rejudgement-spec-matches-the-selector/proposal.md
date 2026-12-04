# a224 — 격리 재판정 요구사항을 코드가 실제로 지키는 규칙(더 낮은 개정 · 선택기 사유만)에 맞춘다

## Why

main spec `exit-policy` 「격리는 그것을 내린 판정자가 바뀌면 한 번 다시 판정된다」는 「기록된 개정이 현재 빌드의 개정과 **다르면**」
재판정한다고 적는다. 코드(`internal/journal/exit_snapshot.go` `ExitSnapshotQuarantine.NeedsReJudgement`)는 두 가지를 더 좁힌다.

1. **방향**: 기록된 개정이 현재보다 **엄격히 낮을 때만**(기록 없음 = 0 포함). 더 높은 개정이 쓴 격리는 재판정하지 않는다 —
   롤백한 옛 빌드가 새 선택기가 거부한 쌍을 받아들여 격리를 풀고, 개정이 섞인 엔진 둘이 같은 행을 매 주기 고쳐 쓰며 critical 경보를 다시 무장하는 것을 막는다.
   시험: `internal/journal/a084b_rejudgement_eligibility_test.go` `TestARollbackDoesNotLetAnOlderSelectorOverturnANewerRefusal`.
2. **사유**: 선택기가 내린 사유(`ambiguous_recovery`)만. `stored_snapshot_corrupt` · `legacy_policy_identity_unknown` 은 선택기를 부르기 전에 정해지므로
   선택기 개정과 무관하고, 재판정하면 운영자만 풀 수 있던 행을 기계가 풀게 된다.
   시험: 같은 파일 `TestAQuarantineTheSelectorNeverDecidedIsNotReJudged`.

코드와 시험은 맞고 spec 문장이 낡았다(a220 issues I4, r1 P3-2). a220 롤백(개정 3 → 2) 의 안전성은 1번 규칙에 기대므로 spec 에 명시해야 한다.

## What Changes

- MODIFIED 요구사항 「격리는 그것을 내린 판정자가 바뀌면 한 번 다시 판정된다」: 「다르면」 → 「현재보다 낮으면(기록 없음 포함)」, 재판정 대상 사유를 선택기 사유로 한정,
  시나리오 둘 추가(더 높은 개정이 쓴 격리 · 선택기를 거치지 않은 사유의 격리).
- 코드 · 시험 · 설정 · 스키마 변경 없음.

## a220 I2 처분

a220 issues I2(아카이브된 a218 design D3 (b) 의 「N2 … 결과는 OFF 와 같다(격리)」 문장이 a220 뒤 낡음)는 **편집하지 않는다**: 아카이브는 당시 결정의 기록이고,
현재 동작은 main spec(a220 이 더한 「같은 ratchet 단계 안의 다음 라인 이동은 격리 사유가 아니다」 · 시나리오 「1.0R 을 넘는 BREAKEVEN 포지션」)과
코드 doc(`trailingFloorMustYield`, a220 4.3 에서 고침)이 정본이다. 이 처분을 review.md 에 남긴다.

## Impact

- 문서만. 운영 반영(이미지 재빌드) 불필요.
- 롤백 · 재판정 동작 불변.

## Non-goals

- `NeedsReJudgement` 동작 변경. 다른 요구사항의 문구 정리.
