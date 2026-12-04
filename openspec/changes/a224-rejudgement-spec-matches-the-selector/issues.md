# a224 issues — 범위 밖 후보

| # | 후보 | 근거 | 성격 |
|---|---|---|---|
| J1 | 재판정 각인 UPDATE 가 `selector_revision < 현재` 조건 없이 갱신 — 같은 개정 병행 관측자 둘이 같은 주기에 둘 다 재판정 시도 가능(결과는 no-op 또는 ErrProposalPending 으로 대체로 무해, 미실측) | review P2-3, exit_snapshot.go `StampExitSnapshotQuarantineSelector` | 방어 깊이(코드) |
| J2 | 거부로 끝나는 재판정 주기에 보호 발의 broker 취소가 선택보다 먼저 나갈 수 있음이 spec 에 드러나지 않음 | review P3-2, exitloop.go clearTheSymbol 경로 | 문서 |
| J3 | 롤백(높은 개정) · 비선택기 사유 · 해제 후 판정 실패 시나리오의 엔진 수준 시험 없음 | review P3-3 · P3-4 | 시험 공백 |
