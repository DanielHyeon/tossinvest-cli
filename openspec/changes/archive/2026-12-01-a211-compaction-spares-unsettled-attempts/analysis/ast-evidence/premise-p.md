# 전제 P 증명 (tasks 2.1, design D2)

**P** — CLOSED 이고 `exit_states.completed=1` 인 포지션의 `exit_events.proposed_intent_id` 가 가리키는 intent id 에는
(intent 행이 이미 있든 없든) 새 intent 행 · 새 attempt 가 생기지 않는다.

**판정: 증명됨(base `26c0603c7` 생산 Go 코드 범위).** 남는 가정은 아래 「가정」 둘뿐이고 둘 다 코드 분기가 아니다.

산출: `go run ./tools/logic-map`(base `26c0603c7`, 2026-12-01), 이 폴더의 `*.ast.json`. 분기 주장은 그 열거의 id · 줄만 인용한다.
CodeGraph 1.6.0 은 **primary checkout**(`/mnt/D/Axipient/workspace/TossOS`, HEAD `26c0603c7` = 이 worktree 의 base, 생산 코드 차이 0)
의 색인을 썼다(Manager 가 1.2 에서 sync 한 것, 이 task 에서 재sync 하지 않음). 이 worktree 에는 `.codegraph/` 가 없다.

## 1. 쓰는 곳 전수 — intents · mutation_attempts 행을 만드는 생산 코드는 `Journal.Prepare` 하나

```
rg -n -i '(INSERT|UPSERT|REPLACE)[^;]{0,40}INTO\s+(intents|mutation_attempts)\b' --glob '*.go' --glob '!*_test.go'
rg -n -i 'INTO\s+(intents|mutation_attempts)\b' --glob '!*_test.go' --glob '!openspec/**' --glob '!docs/**'
```

결과(둘 다, 생산 코드): `internal/journal/durability.go:397`(`INSERT INTO intents`) · `:435`(`INSERT INTO mutation_attempts`) 둘뿐
(첫 질의의 나머지 한 줄은 `openspec/.../census.go:31` 주석). 표 재구성(`ALTER TABLE … RENAME` · `INSERT INTO …_new`)도 0 —
`ALTER TABLE mutation_attempts ADD COLUMN`(`execution_contract.go:255-271`) 뿐이다.
`intent_id` 를 바꾸는 `UPDATE mutation_attempts` 도 0 이다(`rg -n -i 'UPDATE\s+(intents|mutation_attempts)\b'` 7 곳 —
replay 계수 · 상태 전이 · broker_order_id 만 쓰고 `intent_id` 는 안 씀, 아래 §5).

`journal--Journal.Prepare.ast.json`:
- B4 `switch`(390) — 기존 intent 조회(`scanIntent` 389). B5 `case err == nil`(391) → B6(392) 기존 intent 와 요청이 다르면
  `ErrIntentMutated` 로 return 393(attempt 없음). B7 `case ErrIntentNotFound`(395) → `tx.ExecContext`(396, INSERT intents).
- attempt INSERT 는 `tx.ExecContext`(434, B13) 하나이고, 둘은 `tx.Commit`(466, B16) 하나로 함께 커밋된다.
- 그러므로 **새 intent 행 · 새 attempt 는 Prepare 호출 없이는 생기지 않는다.** P 는 「그 intent id 로 Prepare 가 다시 불리지 않음」과 같다.

## 2. Prepare 의 생산 호출자 — `Gateway.submit` 하나

- CodeGraph 1.6.0 `codegraph callers Prepare -l 200 -j`(primary): 27 개 중 생산 파일은 `internal/execgw/gateway.go`(`Gateway.submit`)
  · `internal/journal/dispatch.go`(`Journal.Run`) 둘, 나머지 25 는 `_test.go`.
- `rg -n '\.Prepare\(' --glob '*.go' --glob '!*_test.go' internal cmd tools` → `gateway.go:548` · `dispatch.go:105` 둘. 일치.
- `Journal.Run` 의 생산 호출자는 0 이다(`rg -n '\bj\.Run\(|journal\.Run\(|Journal\.Run\('` → 정의 `dispatch.go:101` 하나).
  `journal--Journal.Run.ast.json`: B1(102) nil dispatch → return 103, `j.Prepare`(105) 는 요청의 intent id 를 그대로 씀.
- `execgw--Gateway.submit.ast.json`: `g.prepareRequest`(509) → B6(510) 실패면 return 511 → 심볼 점유 B7(523) · `checkSymbolFree`
  B8(529) · `checkDecisionUnspent` B11(539) → `g.journal.Prepare`(548). Prepare 에 넘기는 intent id 는 `prepareRequest` 가 정한다.

## 3. intent id 의 출처 — 미리 정한 id 는 `PlaceRequest.IntentID` 뿐

`execgw--Gateway.prepareRequest.ast.json`: `intentID := plan.intentID`(1041), B5 `if intentID == ""`(1042) → `g.newID()`(1043).
`g.newID` 의 생산 기본값은 `randomID`(`gateway.go:189-190`) — crypto/rand 16 바이트 hex(32 자, `gateway.go:1117-1125`).

`plan.intentID` 를 채우는 곳은 `Gateway.place` 의 할당 하나다(`gateway.go:383`, `execgw--Gateway.place.ast.json` 범위 366-404,
`g.submit` 403). Cancel · Amend 계획은 `intentID` 를 쓰지 않는다(`rg -n 'intentID:' internal/execgw` → `gateway.go:383` 하나).
따라서 Cancel · Amend · IntentID 없는 Place 는 언제나 새 무작위 id 다.

`PlaceRequest` 생산 사용 전수(`rg -n '\bPlaceRequest\b' --glob '*.go' --glob '!*_test.go'`):

| 호출 | IntentID | 이름 공간 |
|---|---|---|
| `internal/flatten/liquidate.go:506` | 없음 | 무작위(`randomID`) |
| `internal/app/engine/tracer.go:445` | 없음 | 무작위 |
| `internal/strategydispatch/adapters.go:112` | `plan.AttemptID` | `deterministicAttemptID` → `"strategy-attempt:v1:sha256:"+hex`(`strategydispatch/dispatch.go:381-385`) |
| `internal/app/engine/strategy_dispatch_cycle.go:206`(`PlaceClaimedStrategy` → `strategy_gateway.go:64` → `g.place`) | `admitted.Receipt.AttemptID` | `"strategy-attempt:"+digest[:32]`(`strategy_account_first_leg_authority.go:385`) |
| `internal/app/engine/exitloop.go:1579`(`ExitObserver.submit`) | `intentID` 인자 | `"exit_"+64hex`(`exitIntentID`) 또는 `"exit-"+32hex`(`randomExitID`, `exitloop.go:2090-2097`) |

전략 두 경로는 접두어가 `strategy-attempt:` 라 exit intent id(`exit_` · `exit-`)와 같을 수 없다. 덧붙여 둘 다 BUY 이고
(`adapters.go:106`, `strategy_dispatch_cycle.go:268`) exit intent 는 SELL 이므로, intent 행이 있으면 Prepare B6(392)가
`ErrIntentMutated` 로 막는다(이중 근거 — 첫째만으로 충분).

## 4. exit 경로 — 완료된 포지션은 다시 무장되지 않음

`ExitObserver.submit` 의 생산 호출은 `exitloop.go:1476` 하나다(`rg -n 'o\.submit\(' internal/app/engine --glob '!*_test.go'`).

`engine--ExitObserver.record.ast.json`(1337-1478):
- B14 `if orderable`(1437) → `exitIntentID(snapshot.DecisionID)`(1438), B15 빈 값이면(1439) `o.opts.NewID()`(1440).
- `o.opts.Journal.RecordExitJudgementResult`(1450) → B16 오류(1451) → return 1456/1469.
- B19 `if recorded.ArmedProposal == nil || recorded.ArmOutcome != ExitArmArmed`(1471) → return 1472.
- 그 뒤에만 `intentID = recorded.ArmedProposal.IntentID`(1474) → `o.submit`(1476).
  즉 **submit 에 가는 intent id 는 방금 커밋된 판정 트랜잭션이 무장한 제안의 id 뿐**이다.

`engine--ExitObserver.submit.ast.json`: `o.opts.Submit.Place`(1579)에 `IntentID: intentID`(1582) 로 그대로 넘김 — 다른 id 로 바꾸는 할당 없음.

`journal--Journal.recordExitJudgementTx.ast.json`(397-655):
- `scanExitProgress`(440) 로 현재 상태를 같은 트랜잭션에서 읽고, **B18 `if current.Completed`(464) → return 465
  (`ErrExitStateCompleted`)**. 이 반환은 `armExitProposalTx`(614) · `tx.Commit`(637) 보다 앞이다.
- `result.ArmedProposal` 은 커밋 뒤 B55 `switch`(641)의 B57 `case judgement.Proposal != nil`(644)에서만 채워진다(647).
- 그러므로 **`completed=1` 인 포지션에는 어떤 판정도 무장되지 않고 `ArmedProposal` 은 nil** 이며, `record` B19(1471)가
  submit 전에 돌아간다.

`completed` 는 1 에서 0 으로 돌아가지 않는다:
- 쓰는 곳 전수 `rg -n 'completed\s*=\s*0|completed=0|completed\s*=\s*1|completed\s*=\s*\?|INSERT (OR \w+ )?INTO exit_states|DELETE FROM exit_states'`
  (생산): INSERT `exit_state.go:180`(값 0, 유일 키 위반이면 `ErrExitStateExists` — 다시 만들 수 없음), 1 로 쓰는 UPDATE
  `exit_state.go:975` · `position_adjustments.go:421`, 0 으로 쓰는 UPDATE `apply_hook.go:731` 하나. DELETE 0.
- 그 0 쓰기는 `resetExitStateForReadoptTx`(709-755)의 `tx.ExecContext`(728) SQL `… WHERE position_id=? AND completed=0`(736) 이라
  completed=1 행에는 0 행이 걸리고, `journal--resetExitStateForReadoptTx.ast.json` B6 `if affected != 1`(747) → return 748
  (`ErrExitStateNotFound`)로 거절된다. (SQL 술어는 Go 분기가 아니므로 줄 인용 — AST 는 728 호출 · 747 분기를 열거.)

다른 포지션이 같은 id 를 만들 수 있는가: `exitIntentID`(`engine--exitIntentID.ast.json` B1 1482 — `eld_`+64hex 가 아니면 return 1483 "",
아니면 1485 `"exit_"+hex`)는 decision id 의 결정적 변환이고, decision id 는 `digestFields("decision", SnapshotID, …)`
(`exitpolicy/snapshot.go:254-256`), SnapshotID 는 InputDigest 를, InputDigest 는 `canonicalSnapshotContext` 의
PositionID · PositionGeneration · ObservationID(`snapshot.go:268-269`, 합성 `:129` · `:197`)를 담는다. 다른 포지션 · 다른 세대 ·
다른 관측의 id 가 같으려면 sha256 충돌이 필요하다(가정 A1).

## 5. 보조 — 이미 있는 attempt 의 상태 · 주문 번호(술어 (가) 의 안정성)

P 의 대상은 아니지만 (가) 가 「지금 해소 · 주문 번호 없음」을 「앞으로도」로 읽으려면 해소 상태 attempt 가 바뀌지 않아야 한다.
`UPDATE mutation_attempts` 생산 7 곳:
- `replay.go:123 · 151` — `replay_count` · `last_replay_at` 만.
- `durability.go:634`(`Attempt.transition`) — 같은 트랜잭션에서 읽은 `current`(560-565)를 `checkTransitionAllowed` → `ValidateTransition`
  (`lifecycle.go:54-`)으로 전이 표에 대조한 뒤 `WHERE id=? AND state=?`.
- `lineage.go:157` — from `{IN_DOUBT, ACKED}` + `checkTransitionAllowed`(146), `WHERE … state = ?`.
- `a198_cancel_target_close.go:152` — `ValidateTransition(StateInDoubt, …)` 뒤 `WHERE id = ? AND state = ?`(IN_DOUBT).
- `strategy_dispatch_runtime.go:787` — `WHERE … state='RECORDED'`, `:928` — `ValidateTransition(current, to)`(893) 뒤 `WHERE id=? AND state=?`.
전이 표(`lifecycle.go:41-51`)에서 CONFIRMED · NOT_DISPATCHED · FAILED_CONFIRMED 의 간선은 nil 이라, 해소 상태 attempt 의
`state` · `broker_order_id` 를 바꾸는 생산 경로는 없다. (이 절은 rg + 소스 인용이고 각 함수의 AST 번들은 만들지 않았다 — P 본문의 근거가 아님.)

## 가정 (코드 분기가 아닌 것)

- **A1 식별자 유일성**: sha256 충돌 없음, crypto/rand 128 비트 id 재발생 없음. 깨지면 P 가 아니라 원장 전체의 전제가 깨진다.
- **A2 경로 밖 쓰기 없음**: 사람이 SQLite 로 직접 쓰는 것 · 이 base 이후 새로 생길 생산 코드는 범위 밖이다. 새 `INSERT INTO intents|mutation_attempts`
  나 새 `Prepare` 호출자가 생기면 이 증명은 다시 해야 한다(design D2 (나) 가 그때를 위한 방어 조건).

## 결론

생산 코드에서 intent 행 · attempt 를 만드는 길은 `Gateway.submit → Journal.Prepare` 하나이고, 그 길에 「닫힌 · 완료 포지션의
exit intent id」가 들어가는 유일한 입구(`ExitObserver.submit`)는 `recordExitJudgementTx` B18(464)의 완료 가드 뒤에서만 열린다.
완료 플래그는 되돌아가지 않으므로 P 가 성립한다. 구현(tasks 2.2~)을 진행한다.
