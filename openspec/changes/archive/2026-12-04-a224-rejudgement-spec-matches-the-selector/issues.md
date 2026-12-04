# a224 issues — 범위 밖 후보

| # | 후보 | 근거 | 성격 |
|---|---|---|---|
| J1 | 재판정 각인 UPDATE 가 `selector_revision < 현재` 조건 없이 갱신 — 같은 개정 병행 관측자 둘이 같은 주기에 둘 다 재판정 시도 가능(결과는 no-op 또는 ErrProposalPending 으로 대체로 무해, 미실측) | review P2-3, exit_snapshot.go `StampExitSnapshotQuarantineSelector` | 방어 깊이(코드) — gstack G5: `AND coalesce(selector_revision,0) < ?` 조건 추가 후보(동시 엔진은 journal flock 이 막음) |
| J2 | 거부로 끝나는 재판정 주기에 보호 발의 broker 취소가 선택보다 먼저 나갈 수 있음이 spec 에 드러나지 않음 | review P3-2, exitloop.go clearTheSymbol 경로 | 문서 — gstack 기타: `workingSet` 주석(exitloop.go 729-730 「never cancels a working order before…」)이 손절에 대해 거짓, 같은 change 로 |
| J3 | 롤백(높은 개정) · 비선택기 사유 · 해제 후 판정 실패 시나리오의 엔진 수준 시험 없음 | review P3-3 · P3-4 | 시험 공백 — gstack G1: 시나리오 「원인이 아직 남아 있다」 · 「재판정 시도가 복구 선택 전에 끝난다」를 고정하는 시험 없음(`TestTheReJudgementRetryIsSpentByTheAttempt` 는 HEAD 에서 선택 성공 경로로 빠져 단언 없이 통과) |
