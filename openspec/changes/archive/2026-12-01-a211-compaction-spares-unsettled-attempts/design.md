# a211 design

근거 산출물: `analysis/ast-evidence/claims.md`(C1~C7), `analysis/code-context/evidence-reconciliation.md`.
proposal-freeze 리뷰 1회차(적대적 · gstack) 지적과 처분은 `review.md` §1.

## D1 — 해소 상태와 그 목록

- 해소 상태 = attempt 전이 표에서 나가는 간선이 없는(nil) 상태. 현재 CONFIRMED · NOT_DISPATCHED · FAILED_CONFIRMED
  (`internal/journal/lifecycle.go:48-50`).
- UNRESOLVED_IN_DOUBT 는 `IsTerminal()`(`durability.go:49-56`)로는 종결이지만 간선 둘(→ CONFIRMED · FAILED_CONFIRMED, 운영자 해소)이
  있으므로 해소가 아니다. `IsTerminal()` 을 쓰지 않는 이유다.
- SQL 에는 **리터럴 목록**을 쓴다(저장소 관례 — `internal/journal/risk_bucket_owner.go:1052` 에 같은 셋). 새 유도 함수는 만들지 않는다.
  T5 가 「리터럴 집합 == 전이 표의 nil 간선 집합」을 단언해, 전이 표와 목록 어느 쪽이 바뀌어도 어긋남을 잡는다.
- 비슷한 분류가 `exitIntentAttemptsQ`(`internal/journal/exit_proposal_release.go:209-219`)에 Go `switch` 로 따로 있다. 그것은 UNRESOLVED_IN_DOUBT 를
  Parked, CONFIRMED 를 따로 다뤄 「해소 집합」 하나로 드러나지 않으므로 T5 의 비교 대상에서 뺀다(2회차 리뷰). 두 분류가 갈릴 위험은
  이 문장으로 기록만 한다.

## D2 — 대상 술어

`a206TargetSQL` 의 NOT EXISTS 하나를 다음 두 조건으로 바꾼다(변수 수정 — 집계 88 · UPDATE 대상 197 · Remaining 재집계 173 이
같은 변수를 씀, C7):

```
-- (가) 이 intent 에 주문 식별자를 가졌거나 해소되지 않은 attempt 가 하나라도 있으면 제외
NOT EXISTS (SELECT 1 FROM mutation_attempts m
             WHERE m.intent_id = e.proposed_intent_id
               AND (m.broker_order_id <> ''
                    OR m.state NOT IN ('CONFIRMED','NOT_DISPATCHED','FAILED_CONFIRMED')))
-- (나) intent 행이 있는데 attempt 가 0 이면 제외(발의 중일 수 있음)
AND NOT (EXISTS (SELECT 1 FROM intents i WHERE i.id = e.proposed_intent_id)
         AND NOT EXISTS (SELECT 1 FROM mutation_attempts m2 WHERE m2.intent_id = e.proposed_intent_id))
```

- (가)의 첫 절은 a206 그대로다(`broker_order_id` 는 `TEXT NOT NULL DEFAULT ''`, `schema.go:231`). 둘째 절이 새것이다 — `state` 는
  `TEXT NOT NULL` 이고 CHECK 가 없다(`schema.go:228`). NULL 은 스키마가 막고, 모르는 문자열 · 빈 문자열은 NOT IN 이 비해소로 보아 제외한다.
- (나)는 **방어 조건**이다. intents 와 mutation_attempts 를 쓰는 생산 코드는 `Prepare` 하나이고 같은 BEGIN IMMEDIATE 트랜잭션에서 함께
  쓴다(`durability.go:383, 397, 435` — 2회차 리뷰 열거) — 지금은 이 상태가 생길 수 없고, 쓰는 곳이 늘어날 때를 대비한다. 선례
  `risk_bucket_owner.go:1050` 과 같고, 2026-12-01 실측 0 행이라 비용이 없다. 실제 노출(intent 행 없는 26,022 행)의 안전은 전제 P 에 달려 있다.
- intent 행이 **없는** 행(attempt 도 없음 — FK `mutation_attempts.intent_id REFERENCES intents(id)`, `foreign_keys(on)`, `schema.go:226` ·
  `journal.go:214-223`)은 지금처럼 대상이다. 같은 실측에서 26,022 행이다. 이것까지 빼면 정비의 목적이 사라진다.

### 미검증 전제 P — 닫힌 · 완료 포지션의 `exit_events.proposed_intent_id` 가 가리키는 intent id 에는 새 intent 행 · attempt 가 생기지 않는다

(가) · (나)는 **지금** 붙어 있는 attempt 와 intent 행만 본다. exit intent id 는 decision id 에서 결정적으로 만들어지고
(`internal/app/engine/exitloop.go:1437-1440, 1480-1486`), `Prepare` 는 같은 내용의 기존 intent 에 새 attempt 를 붙인다
(`internal/journal/durability.go:389-393, 417-422`) — 적대적 리뷰 P2-1 의 열거이며 **AST 근거는 아직 없다**. 따라서 「지금 다 해소」 ·
「intent 행 없음」이 「앞으로도 연결 없음」이 되려면 P 가 참이어야 한다. 리뷰가 든 후보 근거: 닫힌 포지션은 관측 루프가 다시 판정하지
않음, 기동 따라잡기가 attempt 0 건 발의를 PROPOSAL_REFUSED 로 풂(`boot_catchup.go:6-9, 64`, `exit_proposal_release.go:13, 42-43, 204-206`),
정비는 엔진이 멈춘 상태에서만 돎(C 근거: 잠금, `a206_exit_evidence_compact.go:115`).

- P 는 tasks 2.1 이 RED 전에 증명한다(`analysis/ast-evidence/premise-p.md`). 전칭 주장이므로 범위는 **쓰는 곳 전수**(intents · mutation_attempts
  INSERT — `rg` 로 다시 셈)에서 시작해 `Prepare` 호출자(CodeGraph)와 그 가드(`tools/logic-map` AST)로 간다. intent 행이 없는 id(실측 26,022 행)도 포함한다.
- **P 가 증명되지 않으면 구현을 멈추고 Manager 에게 돌아온다.** 대안(예: 발의 종결 이벤트가 있는 intent 만 대상)은 그때 정한다.
- P 가 거짓이어도 a211 은 a206 보다 나빠지지 않는다 — 대상이 줄기만 한다.

거부하는 정상 입력(fail-closed 가 무엇을 막는지): 확정 안 된 attempt 가 남았거나 attempt 없는 intent 행이 있는 닫힌 포지션의 판정 행.
그 포지션은 운영자가 `attempt-resolve` 로 해소하기 전까지 정비되지 않는다 — 의도된 비용이다(실측 7 행 · 6 attempt, (나) 0 행).

## D3 — audit 시작 줄과 끝 줄

`runEngineExitEvidenceCompact` 의 `--apply` 경로:

1. 잠금(C 근거 115) → `os.Stat`(C2) → **시작 줄**: action `journal.exit_evidence_compact`, Summary 빈 값,
   Detail `approval=…; note=…; outcome=started`. 이 줄을 못 쓰면 저널을 열지 않고 `refused, nothing was changed` 로 거절한다.
2. 시작 줄을 쓴 뒤 명령이 돌아가는 **모든** 경로(저널 열기 실패 · 집계 실패 · 백업 실패 · UPDATE 실패 · VACUUM · checkpoint 실패 ·
   성공)에서 **끝 줄**을 쓴다. Detail `…; backup=<경로 또는 빈 값>; outcome=ok | failed: <오류>`, Summary 는 지금 형식.
   지금의 「백업이 있을 때만 끝 줄」(C3)을 이것으로 바꾼다.
3. 그래서 「짝 없는 시작 줄」은 프로세스가 끝 줄 전에 죽었다는 뜻 하나뿐이다. 백업 chmod 실패처럼 `report.Backup` 이 빈 채 백업
   파일이 남는 경우도 끝 줄의 오류 문구가 그 경로를 담는다(`a206_exit_evidence_compact.go:148-151`).
4. 끝 줄 쓰기 실패는 지금처럼 정비 결과와 `errors.Join`(C4).
5. 저널 열기를 시험에서 가로채도록 `exitEvidenceCompactDeps` 에 `open` seam 을 더한다(생산 값 = `journal.Open`). 그래서
   `productionExitEvidenceCompactDeps` 본문도 바뀐다. 배선 검사(`a206_exit_evidence_compact.go:103`)에 `deps.open == nil` 을 더한다.
6. 명령 도움말 `Long`(`a206_exit_evidence_compact.go:63-65`)과 `a206TargetSQL` 주석(43-48)을 새 술어 · audit 계약에 맞춘다 —
   `newEngineExitEvidenceCompactCmdWithDeps` 본문이 바뀐다.

gate ⑤ 번들 대상(예상): `runEngineExitEvidenceCompact` · `productionExitEvidenceCompactDeps` · `newEngineExitEvidenceCompactCmdWithDeps`
· 고치는 기존 시험 함수(아래 D4).

## D4 — 시험

기존 픽스처: `newA206Fixture` 의 U 행은 RECORDED attempt(공유 헬퍼 `insertAttempt`, `schema_test.go:755`)를 **대상으로** 기대한다
(`internal/journal/a206_exit_evidence_compact_test.go:139-145`). 그래서 `TestA206CompactionEmptiesOnlyClosedUnlinkedEvidence`(:254) 등이
깨진다. U 의 attempt 를 해소 상태(NOT_DISPATCHED)로 바꿔 회귀(T4)로 남기고, RECORDED 는 T1 로 옮긴다. **공유 헬퍼 `insertAttempt` 는
고치지 않는다** — 다른 상태가 필요하면 새 시험 파일의 새 헬퍼로. `newA206Fixture` 와 그 단언을 고치는 시험 함수는 번들 대상이다.
cmd 시험 `TestA206CompactApplyBacksUpEmptiesAndAudits`(:200 `len(entries) != 1`)도 번들 대상이다.

| # | 시험 | 종류 |
|---|---|---|
| T1 | 비해소 상태 다섯(RECORDED · DISPATCH_STARTED · ACKED · IN_DOUBT · UNRESOLVED_IN_DOUBT) 각각, 주문 id 빈 attempt 에 묶인 닫힌 포지션 행은 대상 아님 · 증거 바이트 그대로 | RED |
| T2 | 한 intent 에 FAILED_CONFIRMED 와 UNRESOLVED_IN_DOUBT 가 섞이면 제외 | RED |
| T3 | 모르는 상태 문자열 `"FUTURE_STATE"` 와 빈 문자열 `""` 은 제외 | RED |
| T4 | 해소 상태만(주문 id 빈 CONFIRMED · NOT_DISPATCHED · FAILED_CONFIRMED)이면 대상, intent 행 없는 행도 대상 | 회귀 |
| T5 | SQL 리터럴 집합 == 전이 표 nil 간선 집합(UNRESOLVED_IN_DOUBT ∉) | 구조 |
| T6 | 성공 적용 audit 2 줄: 시작(Summary 빈 값 · `outcome=started`) → 끝(Summary 에 `targets=` · `emptied=` · `rows_after=` · `file_bytes_after=` 값, `outcome=ok`, 백업 경로) | RED |
| T7 | audit 경로에 디렉터리를 두어 쓰기 불가 → `--apply` 거절, `open` seam 호출 0, 디렉터리 상태(-wal · -shm 포함) · 백업 0 · 증거 열 그대로. 디렉터리 상태 비교 헬퍼는 그 audit 디렉터리를 건너뜀 | RED |
| T8 | 백업 뒤 실패(checkpoint busy — 읽기 트랜잭션을 연 연결을 쥔 채 적용)와 백업 전 실패(`open` seam 이 오류) 각각 → 시작 + 끝(`outcome=failed: …`) 2 줄 | RED(백업 전) · 공백 보강(busy) |
| T9 | dry-run 집계가 T1 · T2 · T3 · T10 행을 세지 않음 | RED |
| T10 | intent 행은 있고 attempt 가 0 인 닫힌 포지션 행은 제외(생산 코드로는 못 만드는 상태라 원시 INSERT 픽스처) | RED |

T8 의 busy 갈래가 환경상 재현되지 않으면 `unsupported` 사유와 함께 review.md 에 남기고 FLM 에 「시험 없음」으로 적는다.

## D5 — 변이 원장(High-risk)

`analysis/mutation-ledger.md` 에 최소 다음을 기록한다(사본 하네스, 무변이 대조군 GREEN 먼저):
M1 (가) 둘째 절 삭제 · M2 `NOT IN` → `IN` · M3 둘째 절을 손으로 쓴 비해소 다섯 `IN (...)` 으로 바꿈(T3 가 잡아야 함) ·
M4 리터럴에 UNRESOLVED_IN_DOUBT 추가 · M5 시작 줄 실패를 무시하고 진행 · M6 시작 줄을 `open` 뒤로 이동 ·
M7a 끝 줄 삭제(성공) · M7b 백업 전 실패 경로의 끝 줄 삭제 · M8 (가)의 `OR` → `AND` · M9 (나) 삭제(합성 픽스처 T10 으로만 잡힘 — 원장에 적음).
살아남은 변이는 동등 변이로 넘기지 않고, 무엇이 대신 막는지 원장에 적는다.

## D6 — runbook

`docs/operations.md` 의 a206 「실행 금지」 한 줄을 절로 바꾼다:
1. 바이너리는 a211 착지 커밋 이후로 **primary checkout 에서** 빌드하고 `go version -m` 의 `vcs.revision` 으로 확인(연결 worktree 빌드는
   이 스탬프가 빠짐).
2. 바이너리의 SchemaVersion 이 운영 저널 `user_version` 과 같은지 대조 — 다르면 실행하지 않음(마이그레이션이 백업보다 먼저 도는 문제가
   비목표로 남아 있으므로 그 완화). 두 값을 읽는 **구체 명령**을 적는다(저널: 읽기 전용 `PRAGMA user_version`; 바이너리: 기존에 그 값을
   출력하는 명령이 있으면 그것, 없으면 1 의 `vcs.revision` 커밋의 `SchemaVersion` 상수 — 새 출력 기능은 만들지 않음).
3. 창은 숫자를 다시 적지 않고 같은 문서의 정본 「두 시장이 닫힌 창」 절을 인용하며, 실행 직전 두 시장이 모두 닫혔는지 확인함
   (서머타임에 따라 미국 마감 시각이 바뀜). 엔진 · 콘솔 정지(엔진 정지 = 손절 없음).
4. dry-run 으로 `targets` 확인 → `--apply` 승인 셋(operator · approval · note).
5. audit 에서 시작 줄과 끝 줄 짝 확인 — 짝 없는 시작 줄 = 프로세스가 도중에 죽었거나 audit 쓰기가 실패함. 명령 출력(오류)을 함께 확인.
6. 엔진 · 콘솔 기동, 읽기 전용 확인.
7. **백업 처분은 그 실행을 다룬 change 의 종결 리뷰 뒤**(a206 교훈).
8. 참고: a206 이 이미 비운 행(실측 7 행)의 attempt 를 `attempt-resolve` 로 CONFIRMED 로 해소하면 콘솔 orders 는 그 주문을 증거 없는
   (unknown 근거) 행에 연결한다 — 복구 불가, 알려진 결과.

## 되돌리기

코드만 바뀌고 운영 데이터는 안 바뀐다. 되돌리기는 커밋 revert. 술어는 대상을 줄이기만 하므로 revert 전까지 지울 수 있는 것이
늘지 않는다.
