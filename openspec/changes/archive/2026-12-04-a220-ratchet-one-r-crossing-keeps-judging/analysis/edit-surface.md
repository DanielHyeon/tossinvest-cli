# a220 편집 표면(tasks 1.3)

- 기준: worktree `feat/a220-ratchet-one-r-crossing-keeps-judging`, HEAD `b6794f2bb`(Go 소스 = base `8faf9fbd6` 와 같은 바이트 — base 뒤 커밋 둘은 증거 · OpenSpec 문서뿐).
- 줄 번호는 전부 그 HEAD 의 소스에서 읽었다. 분기 번호는 `analysis/ast-evidence/INDEX.md`(1.1 AST 산출물)와 이번 1.4 번들의 `ast.json` 기준.
- 운영 config · 저널 · 콘솔은 읽지 않았다. 운영 행 수는 design 이 인용한 Manager 측정(2026-12-04)을 그대로 옮긴다.

## 결론

| 항목 | 판정 |
|---|---|
| (a) D4 — 선택 전 derivation 검증 | **검증 없이 선택 결과를 상태에 쓰는 생산 자리 0.** 저널 판정 tx(L548)는 두 후보 모두 선택 전에 `ValidateRecoveryDerivation` 을 거친다. 나머지 셋 중 둘(L179 · a218 L169)은 선택 결과를 버리고 오류 유무만 쓰며, L502 는 디스크에서 읽은 세 후보를 모두 같은 검증에 통과시킨 뒤 재선택한다. 정지 · 보고 사유 없음. |
| (b) `RecoverySelectorRevision` 단언 전수 | 생산 6 자리 · 시험 4 파일. **값을 리터럴로 단언하는 시험 0** — 전부 심볼 비교(`== RecoverySelectorRevision`, `+1`, `NULL` → 0). 2 → 3 으로 바꿔도 시험 편집 0, 추가 FLM 번들 0. |
| (c) 닫힌 포지션의 활성 격리 행 | **재판정 대상 아님(코드로 확인).** `workingSet` B3/B4 순회 L636 에서 닫힘 · 수량 0 포지션을 `continue` 하므로 격리 조회 L712 에 닿지 않는다. 운영 5 행은 그대로 남고 콘솔 · CLI 목록에도 그대로 보인다. design 「추정」 을 코드 근거로 대체. |
| (d) D1 · D2 로 깨지는 기존 시험 | 아래 (d) — D2 사본에서 영향 패키지 전체 실측. |

## (a) 생산 호출 자리 4곳 — 선택 전 검증

`ValidateRecoveryDerivation(line, definition)`(recovery.go L99)은 저장된 평가 입력으로 평가기를 다시 돌려 `reflect.DeepEqual` 로 line 전체를 비교한다. 이 검사의 생산 호출은 `StoredExitSnapshot.validate`(exit_snapshot.go L182) 한 곳뿐이므로, 아래 「검증」 은 모두 `validate()` 를 거쳤는지로 판정한다.

| # | 호출 자리 | saved 후보의 출처 · 검증 | recomputed 후보의 출처 · 검증 | 선택 결과의 쓰임 | 판정 |
|---|---|---|---|---|---|
| 1 | `Journal.recordExitJudgementTx` exit_state.go **L548** | `scanExitProgress`(L444, 같은 tx) → `exit_states.effective_snapshot_json` → `decodeStoredSnapshot`(L708) → `out.validate()`(exit_snapshot.go L264) → **L182 derivation**. 실패하면 `ErrExitSnapshotCorrupt` 로 tx 전에 반환(선택에 안 닿음). | 판정 입력 `judgement.Snapshot` → `validateJudgementSnapshot`(L431) → `stored.validate()`(exit_snapshot.go L286) → **L182 derivation**. 실패하면 `ErrInvalidRequest` 로 tx 를 열기 전 반환. | 채택 line 을 `exit_states` 에 커밋하거나(B39 아님) 격리 행을 커밋(B39 L553). **상태를 쓰는 유일한 자리.** | 두 후보 모두 선택 **전** 검증 |
| 2 | `validateExitEventArmSuppression` exit_snapshot.go **L502** | 이벤트 행 `saved_snapshot_json` → `hydrateExitEventEvidence` L413 → `decodeExitEventSnapshot`(L538) → `decodeStoredSnapshot` → validate → **L182**. | `recomputed_snapshot_json` → L416 → 같은 경로 → **L182**. effective 도 L419 에서 같은 검증. | 읽기 쪽 재검증: 커밋된 이벤트의 effective · source 가 지금 선택기의 답과 같은지 확인하고, 다르면 `ErrExitSnapshotCorrupt`. 상태를 쓰지 않음. 호출은 L425 한 곳(세 디코드 뒤). | 세 후보 모두 선택 **전** 검증 |
| 3 | `StoredExitSnapshot.validate` exit_snapshot.go **L179** | `nil` 을 넘김 → `SelectRecoverySnapshot` B2(L138) 에서 바로 반환. B4 identity · B8 · 단계 비교에 닿지 않음. | `s.Line`. 이 호출 자체는 `validateRecoverySnapshot` 구조 검사(B1)만 함. | 반환 line 을 버리고 오류만 씀. 바로 다음 줄 L182 가 derivation 검사. | 선택이 아님(구조 검사). D1 · D2 영향 없음 |
| 4 | `ExitObserver.trailingFloorMustYield` a218_trailing_floor.go **L169** | `m.state.Snapshot.Snapshot`(L165). `m.state` 는 `workingSet` 의 `OpenExitStateResults` → `scanExitStateResult` → `decodeStoredSnapshot`(exit_snapshot.go L694) → validate → **L182**, 그리고 평탄화 열 대조(L701-) 를 거친 값이다(L712 대입). 실패하면 `result.Corruption` → `workingSet` L698 이 `stored_snapshot_corrupt` 로 격리하고 refused 로 보내 판정에 오지 않는다. | 같은 주기 평가기 출력 그대로(exitloop.go L1135 `EvaluateRatchetSnapshot` → L1142, L1206 `EvaluateLadderSnapshot` → L1212). derivation 재검사는 없지만 값이 곧 평가기 출력이다. | 반환 line 을 버리고 `err != nil` 만 씀 — 「하한을 빼고 다시 판정할지」 의 bool. 하한을 유지한 판정도 결국 자리 1 의 tx 로 가서 두 후보가 다시 검증 · 선택된다. | 상태를 직접 쓰지 않음. 상태 변경은 자리 1 이 재검증 |

**D4 시험(design 시험 10 · 변이 M9) 설계 주의 — 새 가드 제안이 아니라 픽스처 전제.**
위조 저장 line(예: `NextTarget` 만 앞당김)을 막는 겹이 셋이다. 시험 10 이 M9(derivation 검증 무력화)를 잡으려면 앞의 겹이 대신 막지 않게 픽스처를 만들어야 한다.

1. `SnapshotID` · `DecisionID` 는 `NextTarget` · `NextProtection` 을 묶지 않는다(snapshot.go L253-256 `finishIDs` — InputDigest · 정책 digest · action · level · ratio · 수량만). 그래서 ID 검사(recovery.go L184-187)는 이 위조를 못 본다 — derivation 이 1 차 방어다.
2. `OutputDigest`(exit_snapshot.go L191-198)는 line 전체를 봉한다. `decodeStoredSnapshot` 은 빈 digest 를 거부한다(L267). 위조 JSON 의 digest 를 다시 봉하지 않으면 **digest 검사가 대신 잡아 M9 가 살아남는다.** 픽스처는 `snapshotOutputDigest` 로 다시 봉해야 한다.
3. 엔진 경로(`scanExitStateResult`)는 평탄화 열 `next_target` · `next_protection` 도 JSON line 과 대조한다(exit_snapshot.go L701-). 엔진 수준 위조 시험이면 그 열도 맞춰야 derivation 만 남는다. 저널 판정 tx(`scanExitProgress`)는 이 대조를 하지 않는다.

**D1 · D2 가 자리 2 의 옛 이벤트 재검증을 깨지 않는 근거.** 개정 2 선택기가 커밋한 이벤트는 B8 을 통과했다. 따라서 `stage == 0` 인 쌍은 `NextTarget` 이 같았고, D1 의 하위 단계 비교도 0 이 되어 같은 답을 낸다. `stage != 0` 인 쌍은 level 또는 rung 이 다르므로 D1 이 손대지 않는 갈래다. D2 는 거부만 줄인다. 그래서 옛 이벤트의 (source, effective) 는 개정 3 에서도 같게 재선택된다. 이것은 코드 추론이다. 실측은 (d) 의 journal · engine 패키지 전체 통과로 대신한다.

## (b) `RecoverySelectorRevision` 을 쓰는 코드 · 시험 전수

검색: `rg -n -i "selector_revision|selectorrevision|selector.revision"`(archive · md 제외, 전 저장소). 그다음 Go 파일에서 리터럴 단언 패턴(`selector_revision…[=,(] 숫자`, `SelectorRevision: 숫자`, `SelectorRevision [!=<>]= 숫자`, `RecoverySelectorRevision ± 숫자`)을 찾았다.

| 자리 | 쓰임 | 2 → 3 영향 |
|---|---|---|
| `internal/exitpolicy/recovery.go:55` | 정의 `const RecoverySelectorRevision int64 = 2` | D3 편집 대상(함수 밖 상수 — FLM 대상 아님) |
| `internal/journal/exit_snapshot.go:574` · `:577` | 격리 행 쓰기 때 현재 개정 스탬프 | 값만 따라감 |
| `internal/journal/exit_snapshot.go:785` | `NeedsReJudgement` = `SelectorRevision < RecoverySelectorRevision` | 개정 2 행이 재판정 대상이 됨(D3 의도) |
| `internal/journal/exit_snapshot.go:839` · `:957-959` | 행 읽기 · 재판정 뒤 스탬프 갱신 | 값만 따라감 |
| `internal/app/engine/exitloop.go:739-740` | 재판정 로그 필드 | 값만 따라감 |
| `internal/journal/a084b_rejudgement_eligibility_test.go:39` | 미래 개정 `RecoverySelectorRevision+1` 을 심음 | 심볼 상대값 — 편집 없음 |
| `internal/journal/a084b_rejudgement_eligibility_test.go:202` | `q.SelectorRevision != RecoverySelectorRevision` 전제 | 심볼 비교 — 편집 없음 |
| `internal/journal/a084_quarantine_selector_test.go:34` · `:43` | 스탬프 == 현재 개정 | 심볼 비교 — 편집 없음 |
| `internal/journal/a084_quarantine_selector_test.go:73` · `:139-144` | NULL → 0(모름) · 마이그레이션이 채우지 않음 | 값 무관 |
| `internal/app/engine/a084b_rejudge_bound_test.go:74` | 재판정 뒤 스탬프 == 현재 개정 | 심볼 비교 — 편집 없음 |
| `internal/app/engine/a084_quarantine_rejudge_test.go:48` | 스탬프를 NULL 로 지움 | 값 무관 |

- 리터럴 `2`(또는 `1`)로 개정 값을 단언하는 시험: **0**. 리터럴 검색에 걸린 것은 전부 다른 도메인(strategyevidence · protection · strategy_dispatch 의 `revision`)이다.
- Go 밖: `exit_quarantine_selector_v30.sql`(열 추가, 값 없음), Story a084 문장, a220 증거 diff 셋. Python 도구 · 골든 · testdata 에서는 0 건.
- 그래서 tasks 1.4 의 「개정 상수 단언 시험」 번들은 **없음(0)** 이다. 사유: 단언이 모두 심볼 비교라 본문 편집이 필요 없다.

## (c) 닫힌 포지션의 활성 격리 행 — `workingSet` 경로

`ExitObserver.workingSet`(exitloop.go L620)의 흐름:

1. L621 `Journal.Positions(ctx, accountRef)` — 계좌의 모든 포지션 instance(position_projection.go L475, 상태로 거르지 않음).
2. L635 순회. **L636 `if p.State == journal.PositionClosed || isZeroQuantity(p.Quantity) { continue }`** — 닫힌 포지션과 수량 0 포지션은 여기서 빠진다.
3. L712 `ActiveExitSnapshotQuarantine(ctx, p.ID, p.InstanceSeq)` → L717 `!q.NeedsReJudgement()` 면 refused, 아니면 L721 재판정 통과. 이 조회는 L636 **뒤**에만 있다.

`NeedsReJudgement()` 의 생산 호출은 L717 하나뿐이다(rg `NeedsReJudgement\(\)` 결과 — 정의 exit_snapshot.go:783 외에는 exitloop.go:717). 격리를 푸는 다른 생산 경로는 사람이 실행하는 해제 명령(`exit_quarantine_command.go`)이다. 따라서:

- 닫힌 포지션(운영: 2026-08 에 닫힌 LADDER 포지션의 `ambiguous_recovery` 5 행)은 개정 3 빌드에서도 **재판정되지 않고, 자동 해제되지 않고, 새 판정 기록도 생기지 않는다.**
- 격리 조회는 `(position_id, position_generation = InstanceSeq)` 로 묶여 있다. 같은 종목을 다시 사서 새 instance 가 생겨도 옛 generation 행은 조회되지 않는다(exit_snapshot.go L976-, exit_quarantine_list.go L47 `q.position_generation = p.instance_seq`).
- 콘솔 · CLI 의 활성 격리 목록(`ActiveExitSnapshotQuarantines`, exit_quarantine_list.go L40-48)은 포지션 상태를 거르지 않는다. 그래서 5 행은 배포 뒤에도 목록에 그대로 보인다. 배포 기록의 「미해제 격리 행 수」 는 배포 전과 같아야 정상이다.
- 확인하지 않은 것: 운영 저널의 실제 5 행이 지금도 `PositionClosed`(또는 수량 0)인지. 읽기 금지 범위라 Manager 측정에 기댄다.

## (d) D1 · D2 로 깨지는 기존 시험

**결론: D1 · D2(+ D3 개정 3)가 깨는 기존 시험은 `TestRecoveryRefusesCrossedAxesAndPolicyDrift` 하나다.**

실측(2026-12-04 11:43–12:00 KST). 사본은 `copyD2` 로, HEAD 의 `go.mod go.sum internal cmd` 를 git archive 하고 `analysis/experiments/candidateD2.diff` 를 적용했다. worktree 와의 차이는 `recovery.go` 하나(+ `-skip` 으로 제외한 탐침 파일)다. 대상은 `SelectRecoverySnapshot` · `RecoverySelectorRevision` 의 직접 호출 패키지(exitpolicy · journal · engine)와, 격리 · 선택 결과를 소비하는 패키지(exitquarantine · console · cmd/tossctl) **전체**다(`-run` 거름 없음). 결과 원문은 `analysis/experiments/regress-candidateD2-affected-packages.txt` 에 있다.

| 패키지 | D2 사본 | HEAD 통제 사본(같은 실패 시험만) | 판정 |
|---|---|---|---|
| internal/exitpolicy | FAIL — `TestRecoveryRefusesCrossedAxesAndPolicyDrift`: `recovery_test.go:62: derived-line error = <nil>, want identity mismatch` | ok | **D1 · D2 가 깸**(design 예상대로) |
| internal/exitquarantine | ok | — | 영향 없음 |
| internal/journal | FAIL — `TestA087ExitSlippageQueryBindsTheDecisionPriceToItsOwnFill`: `exit_slippage.sql: found [], want exactly one` | **같은 FAIL** | 환경(사본에 `openspec/` 가 없음 — 1.1 증거에서도 같은 결과), 후보 무관 |
| internal/app/engine | ok(876 s) | — | 영향 없음 — a078 · a084 · a150 · a218 · a219 전부 포함 |
| internal/console | ok | — | 영향 없음 |
| cmd/tossctl | FAIL 7 — `TestContainerImagePinsEntrypointExecutableMode`(Dockerfile), `TestTheEngineProcessPatternMatchesTheAutostartScript` · `TestTheRestartCapMatchesTheAutostartScript` · `TestTheStalenessWindowMatchesTheAutostartScript` · `TestTheScriptIsPreparedAndNotInstalled`(tools/engine-autostart.sh), `TestComposeDeploysHTTPAPISeparatelyOnVPNWithoutAutostart`(compose.yaml), `TestRenewalTimerServiceUsesTheOptInFlagAndDoesNotMaskFailure`(deploy/systemd) — 모두 `no such file or directory` | **같은 FAIL 7** | 환경(사본에 저장소 루트 파일이 없음), 후보 무관 |

- 깨지는 이유(1.4 번들 B5): `sameStage`(BE, 보호 106 ≥ 105, 고점 116 ≥ 110, `NextTarget` 999 > 저장 130). D1 에서 하위 단계가 +1 이 되므로 `SelectRecoverySnapshot` B8 에 닿지 않고 B9(재계산 채택)로 간다. 이 단언은 「앞선 위조 목표도 순수 함수가 거부한다」 는 옛 계약을 고정하던 것이다. 그 몫은 (a) 의 호출자 derivation 검증으로 넘어가며, design 시험 10 · M9 가 대신 고정한다.
- 개정 상수 단언으로 깨지는 시험: 0 — (b).
- 함께 통과한 핵심 회귀(design 시험 13): `TestEqualStageWithDifferentDerivedLinesIsStillRefused`(a078, 래더 같은 rung), `TestA218RatchetBreakevenStageCommitsWithoutTheFloor`, `TestA218RatchetPartialCrossingMatchesOff`, `TestA219USRatchetBreakevenStageCommitsWithoutTheFloor`, a084 재판정 계열. engine · journal 패키지 전체 통과(journal 은 위 환경 실패 1 건 제외)에 들어 있다.
- 태그 시험: 세 패키지의 `//go:build tossos_testseams` 시험 파일에 정의된 시험만 `-tags tossos_testseams -run <이름 목록>` 으로 D2 사본에서 돌렸다. journal 3 파일 19 · engine 54 파일 252 · cmd/tossctl 5 파일 13 — **전부 ok**(「no tests to run」 0, cmd/tossctl `-v` 로 PASS 13 확인). exitpolicy · console · exitquarantine 에는 태그 시험 파일이 없다.
- 돌리지 않은 것: `-race`(`make test-race`). 3.3 · 4.2 에서 실제 편집 뒤 돈다. 사본에는 저장소 루트 파일이 없어 위 8 건은 이 사본으로 판정할 수 없다. 다만 통제 사본이 같은 실패를 내므로 후보와 무관하다는 것은 보였다.
