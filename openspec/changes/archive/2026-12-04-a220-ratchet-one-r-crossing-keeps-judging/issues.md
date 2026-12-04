# a220 issues — 범위 밖 후보(별도 change 결정 대상)

| # | 후보 | 근거 | 성격 |
|---|---|---|---|
| I1 | RATCHET BREAKEVEN · taken 0 · r < 1.0 에서 추가 매수(엔진 scale-in 포함)로 본전 끝자리가 오르는 수량 쌍(6 → 7)은 여전히 `ambiguous_recovery` 격리 · 경보 — 본전을 십진 반올림해 끝자리 흔들림을 없애는 것이 후보 | design 시험 11b(현재 동작 고정), r1 P2-3 · r2 P3-5, `experiments/be-by-quantity.txt` | 실제 런타임 오류(비목표로 남김, 격리는 시끄러운 fail-closed) |
| I2 | a218 design D3 (b) 「OFF 에도 B8 이 나는 RATCHET 1.0R 통과 주기(N2) … 결과는 OFF 와 같다(격리)」 문장이 a220 뒤 낡음 — N2 는 이제 격리되지 않음. 코드 doc(`trailingFloorMustYield`)은 4.3 처분에서 고쳤고, 아카이브된 a218 design 은 그대로 | `openspec/changes/archive/2026-12-03-a218-raise-stop-line-for-all-positions/design.md:70-71`, 4.3 처분 주석 (c) | 문서 낡음 |
| I3 | 부분익절 대기 중 · 부분익절 다음 주기의 한 주기 손절 지연(C6) — 보호선 아래 첫 관측 주기에 손절 발의가 안 나고 다음 주기에 나옴. a220 이 늘리거나 줄이지 않음(시험 9 C6 대조 · N2 4 주기가 고정). 4.3 구현 리뷰도 같은 모양을 관찰함 | 시험 9(N2 · C6, 69000 첫 관측 무발의 → 둘째 관측 `sell x10`), 4.3 구현 리뷰 관찰 | 실제 런타임 지연(손절 즉시성, 기존 결함) |
| I4 | main spec 「개정이 다르면 재판정」 대 코드 「저장 개정이 더 낮으면 재판정」(`NeedsReJudgement`)의 기존 불일치 — 롤백 판정 경로 무관 | r1 P3-2 | 문서 · 코드 불일치 |
| I5 | 위조 · 손상된 저장 line 을 막는 방어가 호출자 derivation(`internal/journal/exit_snapshot.go` validate 의 `ValidateRecoveryDerivation`) 한 겹 — a220 D1 뒤 앞선 저장 line 은 선택기가 막지 않음 | r2 P2-A, design D4, 변이 M9(시험 10 이 고정) | 방어 깊이(현재는 시끄러운 `stored_snapshot_corrupt` 격리로 잡힘) |
