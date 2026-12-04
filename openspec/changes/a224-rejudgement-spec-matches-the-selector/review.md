# a224 review

## 비례 원칙 처분

생산 코드 · 시험 diff 0(spec 문장만) → 변이 원장 · 다중 적대 리뷰는 not-applicable(docs/WORKFLOW.md 「비례 원칙」, High-risk 경로 · 게이트 판정을 바꾸지 않음).
적대 리뷰 1회(spec ↔ 코드 대조) + gstack review 를 한다.

## a220 I2 처분

아카이브된 a218 design D3 (b) 문장은 편집하지 않는다 — 아카이브는 당시 결정의 기록. 현재 동작의 정본은 main spec(a220 이 더한 요구사항 ·
시나리오 「1.0R 을 넘는 BREAKEVEN 포지션」)과 `trailingFloorMustYield` doc(a220 4.3 에서 고침).

## 적대 리뷰 1회차 (spec ↔ 코드, 2026-12-04) — BLOCKER 0 · P1 1 · P2 3 · P3 4

| # | 발견 | Manager 확인 | 처분 |
|---|---|---|---|
| P1 | 「재판정 거부 시 기존 격리를 닫고 현재 개정으로 새 격리를 연다」는 코드에 없음 — `quarantineExitSnapshotTx`(exit_snapshot.go 552-565)는 활성 행이 있으면 그대로 반환(주석: 개정 1 의 닫고-새로-열기는 각인(D8)으로 대체되어 도달 불가) | 코드 읽어 확인 | **수용** — 문장 · 시나리오 「원인이 아직 남아 있다」를 「기존 행은 현재 개정으로 각인된 채 활성, 새 행 없음」으로 |
| P2-1 | 「복구 선택을 한 번 다시 수행해야 한다」는 코드보다 강함 — 재시도는 가격을 얻은 주기에 `StampExitSnapshotQuarantineSelector`(exitloop.go judge, 각인)로 소진, 선택 전 조기 반환에도 소진(`TestTheReJudgementRetryIsSpentByTheAttempt`, internal/app/engine/a084b_rejudge_bound_test.go:47) | 코드 읽어 확인 | **수용** — 「재판정을 한 번 시도」+ 소진 시점 문장 + 시나리오 「재판정 시도가 복구 선택 전에 끝난다」 추가 |
| P2-2 | 선택기 밖 사유의 SHALL NOT 이 예시 목록(「등」)에 기댐 — 코드는 허용 목록(`ambiguous_recovery` 만) | `NeedsReJudgement` 첫 항 | **수용** — 「사유가 `ambiguous_recovery` 가 아닌 격리」로, 운영자 해제에 SHALL |
| P2-3 | (f) 같은 개정 두 번 재판정 금지를 DB 가 원자적으로 강제하지 않음 — 각인 UPDATE 에 `selector_revision < ?` 조건 없음, 병행 관측자 둘이 같은 주기에 둘 다 각인 가능(대체로 무해, 미실측) | 각인 UPDATE(exit_snapshot.go 956-959) 확인 | 기존 결함 · 문서 change 범위 밖 → `issues.md` |
| P3-1 | archive 병합에서 요구사항 뒤 `---` 구분선 1개가 사라짐(사본 실측, strict 이슈 목록 불변) | — | 수용(외형) — archive 뒤 main spec diff 에서 확인만 |
| P3-2 | 거부로 끝나는 재판정 주기에도 보호 발의의 broker 취소가 선택보다 먼저 나갈 수 있음(D9 의도된 비대칭) — 기존 문장 「주문도 준비해서는 안 된다」는 거짓 아님 | — | `issues.md` |
| P3-3 | 롤백(높은 개정) · 비선택기 사유 시나리오는 술어 단위 시험만, 엔진 수준 시험 없음 | — | `issues.md` |
| P3-4 | 「해제만 되고 판정이 실패한다」 시험 없음 — 같은 tx 구조로만 보장 | — | `issues.md` |

확인됨(문제없음): (a) `<` · NULL→0 · 개정 3, (b) 사유 첫 항, (c) 롤백 대상 a218 · a219 의 같은 `<` 가드, (d) 해제 · 판정 같은 tx + 버전 가드, (g) 생산 해제 호출자는 HUMAN_REPAIR 하나.
