# a220 Review

## proposal-freeze r1 (2026-12-04, 별도 적대적 리뷰어, HEAD dc8b6d551)

판정: P1 0 · P2 4 · P3 5. 실험: 순수 전수 104,976 쌍(위조 포함) — 선택 결과가 두 후보보다 보호선 · 고점이 낮은 경우 0; `TestA220Sweep` D2 사본 거부 1,048 → 120; 래더 rung 미활성 쌍 · 위조 저장 line · NextTarget 표기 차이 탐침. 원문 요지는 `analysis/review/proposal-freeze-r1.md`.

| # | 지적 | Manager 처분 |
|---|---|---|
| P2-1 | 설계 시험 6(래더 같은 단계 · 다른 다음 라인 거부)이 D1 과 모순 — D1 이 RatchetLevel NONE(래더)에도 적용됨 | 수용: D1 · D2 를 RatchetLevel ≠ NONE 으로 한정(범위 좁히기, 새 가드 아님). 시험 6 문구 유지 · 6 에 RATCHET NONE 추가, 변이 M10 추가, spec MODIFIED 문장 · ladder 시나리오 추가 |
| P2-2 | 「같은 단계 · 목표만 후퇴 · 다른 축 같음」 이 B8 격리(경보) → 저장 선택 · 그 주기 발의 버림(경보 없음)으로 바뀌는데 미기술 | 수용: design 불변식에 생산 도달 불가 논거(file:line) 기술, 시험 6b 로 고정, 시험 10 재계산 후보에 손절 발의를 넣어 위조 저장 line 이 손절을 삼키지 않음 단언, spec 시나리오 추가 |
| P2-3 | BREAKEVEN 잔여 120 쌍은 추가 매수(엔진 scale-in 포함)라는 실재 경로가 있음 | 수용(비목표 유지): proposal 비목표 문구 정정, 엔진 시험 11b(E4 — 현재 동작 격리 + 경보 고정), issues 등록 예정. a220 이 악화시키지 않음 |
| P2-4 | 「a218 · a219 ON 동작 불변」 이 너무 강함 — N2 · N2b · N2c ON 주기는 하한 빼기 → 격리에서 하한 커밋으로 바뀜(보호선 올림 방향) | 수용: design 주장 정정, 시험 11 에 ON 판(격리 0 · 보호선 ≥ OFF · 손절 무장), a218 D3 (b) 문장 낡음은 issues |
| P3-1 | 「어떤 사유든」 재판정은 틀림 — `NeedsReJudgement` 가 ambiguous_recovery · 낮은 개정만 받음 | 수용: 표 정정 |
| P3-2 | main spec 「개정이 다르면」 대 코드 「더 낮으면」 의 기존 불일치, 롤백 판정 경로 무관 | issues 만 |
| P3-3 | D1 비교 오류 갈래는 `validateRecoverySnapshot` 이 먼저 막아 도달 불가 — 변이 생존 | 수용: 갈래는 fail-closed 유지, 원장에 「도달 불가 — 동등」(M11), M2 는 순수 시험으로만 |
| P3-4 | M9 픽스처 함정(OutputDigest 재봉인 · 평탄화 열)이 design 에 없음 | 수용: 시험 10 에 기술 |
| P3-5 | spec delta 가 기존 요구사항과 모순 없음 | 확인 — 조치 없음 |

## proposal-freeze r2 (2026-12-04, 별도 적대적 리뷰어, HEAD 98749263c — 마지막 회차)

판정: freeze 가능, P1 0 · P2 1 · P3 6. NONE 한정 D1 · D2 를 사본에 직접 구현해 잼(`analysis/review/r2/d1d2-none.diff`): `TestA220Sweep` 거부 1,048 → 120(전부 BE 같은 목표 · 본전 상승), r1 전수 104,976 쌍 lowered 0, 래더 rung 미활성 다른 목표 · 다른 보호선 모두 거부(r1 P2-1 닫힘), 엔진 E1 · E1b · E2 · E2on · E3 · E3on 격리 0 · 손절 무장, ON 보호선 ≥ OFF, 회귀 선택 시험 ok(예상 실패 1). 원문 `analysis/review/r2/`.

| # | 지적 | Manager 처분 |
|---|---|---|
| P2-A | 시험 10 의 「손절 무장 · 손절을 삼키지 않음」 은 생산에서 참이 될 수 없음 — 위조는 workingSet 의 derivation(exit_snapshot.go L182)에서 `stored_snapshot_corrupt` 격리 + 경보로 막혀 손절도 안 나감; derivation 을 끄면(M9) 조용한 saved_monotone 으로 손절이 끝없이 사라짐 — a220 뒤 방어는 derivation 한 겹 | 수용: 시험 10 단언을 「시끄러운 거부(격리 + 경보 · saved_monotone 0 · 발의 0)」 와 저널 `ErrExitSnapshotCorrupt` 로 재정의, design 불변식에 「방어는 derivation 한 겹」 명시, issues |
| P3-1 | file:line 오기(exit_state.go L577-580 → L570-573 · L583-586, apply_hook.go L733-736 → L733-743 · L740, validate 순서 derivation L182 → digest L191) | 수용: 정정 |
| P3-2 | spec ADDED 요구사항 1 이 RATCHET NONE 을 포함, 요구사항 2 의 「뒤로 간 후보 기존대로」 가 바뀐 모양과 어긋남 | 수용: 요구사항 1 에 「둘 다 rung 미활성 · HALF_RISK 이상」, 요구사항 2 를 「목표 후퇴 + 다른 축 앞섬(엇갈림)」 으로 |
| P3-3 | D2 가 D1 의 양쪽 rung 미활성 한정과 비대칭 — 래더 rung 활성 쌍 + level 위조가 순수 수준에서 통과 | 수용(완화 범위 좁히기, 새 가드 아님): D2 조건에 양쪽 rung 미활성, 변이 M12 |
| P3-4 | tasks 4.1 M1~M9 · 3.1 6b/11b · issues task 없음 | 수용: tasks 정정, 4.5 issues 추가 |
| P3-5 | 시험 11b 는 본전이 **오르는** 수량 쌍이어야 함(6 → 7) | 수용: design 에 픽스처 명시 |
| P3-6 | 시험 12 를 69000 만으로 쓰면 D1(M1)을 못 잼 | 수용: 72300(1.0R 초과) 재판정 판 추가 |

## Manager freeze (2026-12-04)

r1 · r2 처분 반영 뒤 freeze. P1 0(두 회차). 리뷰 회차 상한(2) 도달 — 이후 설계 변경은 구현 중 전제가 틀렸을 때만, 문서를 고치지 말고 Manager 에 보고.

## Pre-Edit 선언 (tasks 2.1, 2026-12-04, freeze `1e4ce6679` 기준)

- **편집 함수(생산)**: `internal/exitpolicy/recovery.go` 의 `compareRecoveryStage`(D1 — 같은 level 순위 갈래 B12 에서 level ≠ NONE 이면 NextTarget 하위 단계 비교, 비교 오류는 그대로 반환 = fail-closed), `SelectRecoverySnapshot`(D2 — B8 조건만), 상수 `RecoverySelectorRevision` 2 → 3 · 주석(D3, 함수 밖). 다른 생산 파일 편집 0(평가기 · 엔진 · 저널 · 스키마 · config 무변경).
- **편집 함수(시험)**: `internal/exitpolicy/recovery_test.go` 의 `TestRecoveryRefusesCrossedAxesAndPolicyDrift`(설계 시험 8 — sameStage 단언 재정의). 새 시험은 새 파일에만 둔다(`internal/exitpolicy/a220_*_test.go` · `internal/app/engine/a220_*_test.go` · `internal/journal/a220_*_test.go`).
- **FLM/BTM**: 위 셋은 1.4 편집 전 번들(`analysis/function-logic/`)이 있고 3.3 에서 편집 뒤 판으로 다시 만든다(ast → 커버리지 → render 순서).
- **불변식**: identity 축 불일치 · 해석 불가 level 은 계속 `ErrRecoveryIdentity`; 마지막 두 갈래(모든 축 ≥ → 재계산, 모든 축 ≤ → 저장, 엇갈림 → ambiguous) 불변 — 보호선 · 고점이 저장 후보보다 낮은 후보는 고르지 않음; rung 활성 쌍은 rung 비교만; level NONE(래더 · RATCHET 시작 전) 쌍은 다음 라인 차이를 지금처럼 거부; BREAKEVEN 이상의 같은 목표 · 다른 다음 보호선은 계속 거부; 저장 line 위조는 호출자 derivation(exit_snapshot.go L182)이 선택 전에 거부(edit-surface (a)).
- **토글 무관 동작 변화**: N2 · N2b · N2c 주기가 격리 → 판정 계속(토글 OFF · ON 모두), 같은 단계 · 목표만 후퇴 쌍은 격리 → 저장 후보 유지(경보 없음, design r1 P2-2), 개정 2 이하 `ambiguous_recovery` 활성 격리(관리 중 포지션)는 한 번 재판정.
- **스키마 · 마이그레이션**: 없음(schema 38 그대로).
- **롤백**: a219 이미지 핀 `f323748d7dee`(schema 38) — 백업 복원 불필요. 개정 3 이 찍은 격리 행은 개정 2 빌드에서 `NeedsReJudgement` = false(3 < 2 아님)라 재판정 없이 격리 유지(fail-closed 방향).
  롤백 시 a220 이 기록한 N2 · N2b · N2c 모양 exit_events 는 개정 2 재선택(`internal/journal/exit_snapshot.go:502` `SelectRecoverySnapshot`)이 거부해 콘솔 계좌 이력 · 주문 링크에서 `invalid_event_evidence` 로 보임(`internal/journal/account_views.go:350,562`) — 표시만, 판정 경로 무관. 반대로 개정 2 이벤트는 개정 3 에서 결과 동일(구현 리뷰어 격자 219,240 쌍 중 다른 것 0, 4.3 적대적 P3-1).
- **금지 유지**: 실계좌 주문 자동 시험 0, 픽스처 합성 값만, 운영 config · 저널 · 콘솔 접근 0, 새 가드 0.

## 구현 리뷰 (tasks 4.3, 2026-12-04, 구현 HEAD `0b00906c7` · design 정정 `0b32c619b`)

- **적대적 리뷰**: BLOCKER 0 · P2 1 · P3 3.
- **gstack review**: P1 0 · P2 1 · P3 2 + 적대적 P2 중복 확인.
- 처분은 Manager 지시(2026-12-04)를 옮긴 것. 리뷰 원문은 Manager 쪽에 있고 이 디렉터리에는 없음.

| 지적 | 내용 | 처분 | 반영 |
|---|---|---|---|
| 적대적 P2 · gstack 중복 | 다음 목표 비교를 문자열 비교로 바꾼 변이 X1(`return strings.Compare(at, bt), nil`)이 선택 시험 전체를 통과 — 시험 값이 같은 자릿수 | 수용 | 순수 시험 1 에 자릿수 경계 전진 쌍(9900 → 10080 · 99.5 → 100.1) 단언. 변이 원장 M13 = X1: 수리 전(`0b32c619b`) SURVIVED → 수리 뒤 CAUGHT(`analysis/mutation/m13-before.*` · `ledger.*`) |
| gstack P2 | 엔진 시험 9 · C6 대조가 손절을 67000(초기 손절 아래)에서만 단언 — 1.0R 통과 뒤 보호선(70351.4)과 초기 손절 사이 무장을 안 잼 | 수용 | N2 · C6 끝 주기를 69000 둘째 관측으로 바꾸고 그 주기 `sell x10` · `BASELINE_BREACH_EXIT` 단언(토글 OFF · ON 둘 다) |
| 적대적 P3-3 | 엔진 시험 `compareDecimalText` 가 float64 비교 | 수용 | `riskcalc.CompareDecimal` 로 |
| 주석 | (a) `recovery.go` 개정 이력 D2 절에 「양쪽 rung 미활성」 한정이 걸리지 않음 (b) `compareRecoveryStage` doc 에 같은 level 하위 단계 언급 없음 (c) `a218_trailing_floor.go` `trailingFloorMustYield` doc (b) 의 「OFF 에도 거부되는 1.0R 통과 주기」 가 a220 뒤 사실과 다름 | 수용 | doc 주석 셋, 함수 본문 밖 · 줄 수 유지. check_analysis required 3 그대로 |
| 적대적 P3-1 | 롤백 시 a220 이벤트 표시 | 수용 | 위 Pre-Edit 「롤백」 에 한 줄 |
| 적대적 X2 · X3 생존 | 변이 생존 | 기각 | 정직 출력 동등 |
| 부분익절 다음 주기 한 주기 손절 지연 | 관찰 | issues | 기존 C6 와 같음 — `issues.md` |
| 같은 단계 목표만 후퇴 쌍이 저장 후보를 조용히 유지 | 관찰 | 수용분 | design r1 P2-2 에서 이미 수용(시험 6b) |

## 4.4 Manager 검증 (2026-12-04, HEAD `c7ce3e73c`) — PASS

Manager 독립 검증 결과를 옮김(구현자가 다시 재지 않음).

- **생산 diff**(`1e4ce6679..HEAD`): 판정을 바꾼 곳은 `internal/exitpolicy/recovery.go` 셋뿐. design D1~D3 과 일치.
  - `SelectRecoverySnapshot` B8 조건: `halfRiskBreakEvenOnly` = 양쪽 NoRung ∧ 저장 HALF_RISK.
  - `compareRecoveryStage` 하위 단계: NONE 제외, 빈 값이 앞, 십진 비교, 비교 오류는 반환.
  - 개정 3.
  - `internal/app/engine/a218_trailing_floor.go` 는 doc 주석 2 줄만 바뀜.
- **분리 worktree 시험**: 검증 뒤 제거했고, 실제 worktree status 는 0 줄. exitpolicy 전체 ok, engine · journal 태그 선택 시험(`A220|Recovery|Quarantin|A218|A219|A084|A078`) ok.
- **Manager 변이 2 개**: 둘 다 CAUGHT.
  - D2 무력화(`false && HALF_RISK`): `TestA220HalfRiskBreakEvenDigitsDoNotQuarantine` · `TestA220ManualSellsInTheSameStageKeepJudging` 이 잡음.
  - D1 십진 비교를 항상 0 으로: 순수 시험 4 개 · 엔진 시험 3 개가 잡음(`TestA220RevisionTwoQuarantineIsReJudgedAndReleased` 포함).
- **구현 리뷰 처분 반영 확인**: M13 이 SURVIVED 에서 CAUGHT 로 바뀜, 시험 9 에 69000 둘째 주기가 들어감.
- **판정**: PASS. 남은 위험은 `issues.md` I1~I5.

## 완료 게이트 (2026-12-04, 종결 구현자 — 사용자 「a220도 a219 끝나면 이어서 진행해」)

**선행 단계**

1. 4.4 기록(`f30c974a1`).
2. 착지 기록: `b80ec5484`(base `8faf9fbd6`, 커밋 `84c2c2244`, 원문 `analysis/gate/record-landing.txt`).
3. `git fetch` 뒤 origin/main = `8faf9fbd6` 가 이미 조상이라 병합하지 않음.
4. 5.1 체크 · tracker 재생성(`a84bcc287`).

worktree 는 `/home/daniel/tossos-work/a220`(ext4). sdd-sync 와 gate 는 한 명령으로 이어서 실행함. 로그는 worktree 밖(scratchpad)에 쓰고 게이트가 끝난 뒤 복사함.

| 회차 | HEAD | rc | 결과 | 원문 |
|---|---|---|---|---|
| 1 | `a84bcc287` | 2 | **GATE FAIL** — ⑥ `make sdd-check` 의 `typedb-driver` 줄(`.sdd/.venv` 없음, worktree-로컬 venv 미준비). ①~⑤ OK, ⑦~⑪ 안 돎 | `analysis/gate/gate-r1.*`, `sdd-sync-r1.*`(rc 0) |
| — | — | 0 | Manager 승인 뒤 `make sdd-infra`(기존 `tools/sdd/requirements.txt` → `.sdd/.venv`: parse 1.18.0 · typedb-driver 3.11.5), 실행 뒤 `git status --short` 0 줄 | `analysis/gate/sdd-infra.*` |
| 2 | `a84bcc287` | 0 | **GATE PASS 11/11** — 아래 메모 참조 | `analysis/gate/gate-r2.*`, `sdd-sync-r2.*`(rc 0) |

**2회차 메모**

- ⑥ WARN 은 codegraphcontext advisory 하나(`stats timed out`). sdd-history 시험 안의 offline · CCG adapter 경고는 시험 출력이고 결과는 OK.
- ⑪ (가) strict valid, (나) 저장소 전체 오류 0. advisory 로 strict 5 passed · 48 failed.
- `gate-r2.meta`: 시작 2026-12-04T13:55:43+09:00 · 끝 14:39:14+09:00. HEAD 불변.

