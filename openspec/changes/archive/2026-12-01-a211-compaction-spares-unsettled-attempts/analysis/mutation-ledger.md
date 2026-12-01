# a211 변이 원장 (design D5, tasks 2.5)

- 하네스: `analysis/mutation_harness.py`(이 폴더, 커밋됨). 원문 출력: `analysis/mutation.out.txt`.
- 실행: 2026-12-01, 사본 기준 HEAD `b259ddeab7b5dc469703d6bd6d05c0c1bdbaf03b`(GREEN · 2.4 커밋). 명령:
  `python3 openspec/changes/a211-compaction-spares-unsettled-attempts/analysis/mutation_harness.py --scratch <scratchpad>` → rc 0.
- 방법: 변이마다 `git archive <sha>`(go.mod · go.sum · cmd · internal · fixtures · schemas)로 pid 붙은 새 사본(`a211-impl-mut-<pid>/src`)을 만들고,
  정확히 한 번 일치하는 문자열만 바꾼 뒤(0 · 2 이상이면 하네스가 멈춤 — 「안 닿은 변이」 배제) 변이 파일의 패키지에서
  `go test <pkg> -run 'A206|A211' -count=1` 을 돎. `GOFLAGS=-trimpath`, 전용 `GOCACHE`(scratchpad), 한 번에 하나.
- **무변이 대조군 먼저**: `./internal/journal/` rc=0 · `./cmd/tossctl/` rc=0(GREEN) — 그 뒤에만 변이를 돌림.
- 판정: rc 0 = SURVIVED, `--- FAIL` 이 있으면 CAUGHT, 빌드 실패는 BUILD(CAUGHT 로 세지 않음). 이번 판에 BUILD 0.

## 결과 — 13 변이, CAUGHT 13 · SURVIVED 0 · BUILD 0 (M1~M10 첫 판, M11 은 gstack 1회차 뒤, M11 재확인 · M12 는 gstack 2회차 뒤 추가 판)

| 변이 | 내용 | 판정 | 실패한 시험 |
|---|---|---|---|
| M1 | (가) 둘째 절(비해소 상태) 삭제 | CAUGHT | `TestA211AMixedIntentWithAnUnsettledAttemptIsKept` · `TestA211DryRunDoesNotCountSparedRows` · `TestA211SettledStateLiteralsMatchTheTransitionTable` · `TestA211UnknownAttemptStatesAreKept` · `TestA211UnsettledAttemptsKeepTheirEvidence` |
| M2 | NOT IN → IN | CAUGHT | `TestA206AnAnchorlessCompactRowDoesNotSwallowTheTargets` · `TestA206CompactionEmptiesOnlyClosedUnlinkedEvidence` · `TestA206ReadersAgreeAfterCompaction` · `TestA211DryRunDoesNotCountSparedRows` · `TestA211SettledAttemptsWithoutAnOrderAreStillCompacted` · `TestA211SettledStateLiteralsMatchTheTransitionTable` · `TestA211UnknownAttemptStatesAreKept` · `TestA211UnsettledAttemptsKeepTheirEvidence` |
| M3 | 둘째 절을 손으로 쓴 비해소 다섯 IN(...) 으로 | CAUGHT | `TestA211DryRunDoesNotCountSparedRows` · `TestA211SettledStateLiteralsMatchTheTransitionTable` · `TestA211UnknownAttemptStatesAreKept` |
| M4 | 리터럴에 UNRESOLVED_IN_DOUBT 추가 | CAUGHT | `TestA211AMixedIntentWithAnUnsettledAttemptIsKept` · `TestA211DryRunDoesNotCountSparedRows` · `TestA211SettledStateLiteralsMatchTheTransitionTable` · `TestA211UnsettledAttemptsKeepTheirEvidence` |
| M5 | 시작 줄 실패를 무시하고 진행 | CAUGHT | `TestA211ApplyRefusesWhenTheStartLineCannotBeWritten` |
| M6 | 시작 줄을 open 뒤로 이동 | CAUGHT | `TestA211AnUnwritableEndLineIsReportedAsAnError` · `TestA211ApplyRefusesWhenTheStartLineCannotBeWritten` |
| M7a | 성공 경로의 끝 줄 삭제 | CAUGHT | `TestA206CompactApplyBacksUpEmptiesAndAudits` · `TestA211AnUnwritableEndLineIsReportedAsAnError` · `TestA211ApplyWritesAStartAndAnEndAuditLine` |
| M7b | 백업 전 실패 경로의 끝 줄 삭제(a206 의 「백업 있을 때만」) | CAUGHT | `TestA211APreBackupFailureStillWritesTheEndLine` |
| M8 | (가)의 OR → AND | CAUGHT | `TestA206AnAnchorlessCompactRowDoesNotSwallowTheTargets` · `TestA206CompactionEmptiesOnlyClosedUnlinkedEvidence` · `TestA206ReadersAgreeAfterCompaction` · `TestA211AMixedIntentWithAnUnsettledAttemptIsKept` · `TestA211DryRunDoesNotCountSparedRows` · `TestA211UnknownAttemptStatesAreKept` · `TestA211UnsettledAttemptsKeepTheirEvidence` |
| M9 | (나) 삭제 | CAUGHT | `TestA211AnIntentWithoutAttemptsIsKept` · `TestA211DryRunDoesNotCountSparedRows` |
| M10 | 배선 검사에서 deps.open == nil 삭제 | CAUGHT | `TestA211IncompleteWiringWithoutOpenIsRefused` |
| M11 | (가)의 브로커 절 삭제(gstack 1회차 지적 1) | CAUGHT | `TestA211ASettledAttemptWithABrokerOrderKeepsItsEvidence` |
| M12 | 브로커 절을 집계형 `(SELECT min(coalesce(m3.broker_order_id,'')) … WHERE m3.intent_id = m.intent_id) <> ''` 으로(gstack 2회차) | CAUGHT | `TestA211ASettledAttemptWithABrokerOrderKeepsItsEvidence`(섞인 행 `mixed-order` — 「dry-run targets = 2, want 1」) |

## 비고

- **M3**(손으로 쓴 비해소 다섯 `IN (...)`)은 design 이 요구한 대로 T3(`TestA211UnknownAttemptStatesAreKept` — `FUTURE_STATE` · 빈 문자열)가
  잡음. T1 · T2 는 다섯 상태가 목록에 다 있어 통과하므로 이 변이는 **허용 목록 대 금지 목록**의 차이만 남기고, 그것을 T3 · T5 · T9 가 봄.
- **M9**(intent 행 있고 attempt 0 조건 삭제)는 합성 픽스처 T10(`TestA211AnIntentWithoutAttemptsIsKept`)과 T9 의 같은 행으로만 잡힘 —
  생산 코드가 그 모양을 못 만들기 때문(design D2 (나) = 방어 조건). 예상대로임.
- **M2**(NOT IN → IN)는 T2(섞인 intent)를 통과함 — 섞인 쪽의 FAILED_CONFIRMED 가 해소 목록 안이라 「IN」 으로도 제외되기 때문. 다른 7 시험이 잡음.
- **M7a**(성공 경로 끝 줄 삭제)는 a206 기존 시험 `TestA206CompactApplyBacksUpEmptiesAndAudits` 도 잡음(D4 에서 끝 줄 단언으로 바꾼 결과).
- **M10** 은 design 목록 밖의 추가 변이(`deps.open == nil` 배선 검사, D3-5) — `TestA211IncompleteWiringWithoutOpenIsRefused` 가 잡음
  (검사가 없으면 nil 함수 호출 panic 으로 실패).
- 생존 변이가 없어 「무엇이 대신 막는가」 기록 대상은 없음. 이 원장이 다루지 않은 것: 끝 줄의 summary 형식 · 도움말 문자열 · dry-run 갈래.
- **M11**(브로커 절 `coalesce(m.broker_order_id,'') <> '' OR` 삭제)은 gstack 1회차가 찾은 빈자리임: 첫 판의 시험 묶음으로는 생존했음
  (리뷰어가 사본에서 재현 — a206 L 픽스처의 같은 intent 에 RECORDED attempt `l1b` 가 있어 상태 절이 먼저 걸림). 새 시험
  `TestA211ASettledAttemptWithABrokerOrderKeepsItsEvidence`(해소 상태 CONFIRMED · FAILED_CONFIRMED · NOT_DISPATCHED 에 주문 번호 하나씩)를
  더한 뒤 추가 판(HEAD `6e1402088`, 무변이 대조군 두 패키지 rc 0 먼저)에서 CAUGHT — 그 시험 **하나만** 잡음. 원문은 `mutation.out.txt` 끝.
- **M12**(브로커 절을 「모든 attempt 가 번호를 가질 때만」 집계형으로)는 gstack 2회차가 찾은 빈자리임: 1회차 뒤의 시험은 번호를 case 의 모든
  attempt 에 붙여 「번호 있는 CONFIRMED + 번호 없는 해소 attempt」 섞인 intent 를 만들 수 없었음. 번호를 attempt 별로 주게 고치고 섞인 case
  (`mixed-order`: CONFIRMED + 번호 · NOT_DISPATCHED 무번호)를 같은 시험에 넣은 뒤, 추가 판(HEAD `0fa078e94`, 무변이 대조군 두 패키지 rc 0 먼저)에서
  M12 CAUGHT(대상 2 = 대조 행 + 섞인 행), M11 도 다시 CAUGHT(대상 5). 원문은 `mutation.out.txt` 끝.
