# a226 편집 표면(tasks 1.3)

기준: base `c7fec3694`(HEAD `5d8cf023d` 의 Go 차이는 증거 탐침 `a226_evidence_probe_test.go` 하나 — `git diff --stat c7fec3694 HEAD -- '*.go'`).
분기 · 호출 자리 주장은 AST 열거(`ast-evidence/INDEX.md` — tools/logic-map, `ast_index.py` 재생성)만 근거로 쓴다. 이 단계에서 `noteExternalBuyBlock` 의 AST 를 보탰다
(`ast-evidence/engine--ExitObserver_noteExternalBuyBlock.ast.json`).

## 결론

- 본문을 고칠 기존 함수는 **둘**: `ExitObserver.externalBuyLog`(D1) · `ExitObserver.givebackFailed`(D2). gate ⑤ 번들 둘(1.4).
- 새 헬퍼(`givebackWarn` — 그 쓰기만 감싼 recover)는 **새 파일** `internal/app/engine/a226_log_write_recover.go` 에 둔다 — 기존 파일에 두면 바로 위 함수까지 번들 대상이 될 수 있어(기억 「Logic Map 은 계획보다 항상 많다」) 범위를 늘리지 않는 쪽.
  `externalBuyLog` 는 본문이 인자 조립과 쓰기뿐이라 함수 안 회수 한 줄(`defer func() { _ = recover() }()`, 선례 `writeExitOrder` · `writeSellableLine` 과 같은 모양)로 닫는다(design D1 「구현이 고른다」).
- 시험은 새 파일 `a226_panicking_sink_test.go`(새 싱크 타입 포함 — 기존 `a129Sink` 무편집). 증거 탐침 파일은 base 에 없는 파일이라 지워도 gate ⑤ 대상이 아니다.
- 깨질 기존 시험 **0** 예상(§3 · §4). census 영향 **0** 예상.

## 1. 편집 자리

### 1-a. `externalBuyLog`(a197_external_opposite_buy.go L440-450)

AST: 분기 B1 if L441(로거 nil → 반환 L442) · B2 if L445(warn → `o.opts.ExitOrderLog.Warn` L446 → 반환 L447), 아니면 `o.opts.ExitOrderLog.Event` L449. defer 없음.
편집: B1 반환 뒤 · L444 인자 조립 앞에 회수 한 줄. 두 갈래(Warn · Event) 모두 회수 안. 분기 · 반환 · 인자 · 문구 무편집.

호출 자리 전수 — **9**(rg `externalBuyLog` 생산 파일 9 줄 = AST 관심 호출 자리 합):

| 호출 함수(AST) | 자리 | 갈래 | 줄의 뜻 |
|---|---|---|---|
| `runExternalBuyStage` | L114(defer 처리기, AST defer L112 · `recover` L113) | warn | 단계 패닉 회수 사실 |
| `handleExternalBuy` | L141 (B1) | warn | 포지션 재판독 실패 |
| `handleExternalBuy` | L151 (B3) | event | 엔진 주문 보류 · 판독 불가 |
| `handleExternalBuy` | L155 (B4) | warn | 판독기 없음 |
| `handleExternalBuy` | L163 (B5) | warn | 미체결 목록 판독 실패 |
| `handleExternalBuy` | L168 (B6) | warn | 귀속 · 취소 기록 판독 실패 |
| `handleExternalBuy` | L172 (B7) | event | 취소할 외부 매수 없음 |
| `handleExternalBuy` | L214 (B10 case) | event | 취소 접수 |
| `recordExternalBuyCritical` | L430 (B1, 알림 꺼짐) | warn | critical 대신 로그 한 줄 |

호출자 본문(`runExternalBuyStage` · `handleExternalBuy` · `recordExternalBuyCritical`)은 무편집 — 회수를 그쪽으로 넓히면 판독기 · 취소 패닉을 삼켜 처리기 줄이 사라진다(M7).

### 1-b. `givebackFailed`(a218_giveback.go L141-155)

AST: 분기 B1 if L143(종류 변경 → 래치 갱신 L144 → `o.opts.GivebackLog.Warn` L145 → 반환 L147) · B2 if L150(간격 초과 → `o.opts.GivebackLog.Warn` L151 → L153 초기화). defer 없음.
편집: L145 · L151 의 `Warn` 두 호출을 `o.givebackWarn(…)`(새 파일, 그 쓰기만 감싼 recover)로 — 인자 그대로. L144 · L149 · L153 래치 대입 · 순서 무편집. 함수 전체 defer 금지(design D2).

호출 자리 전수 — **2**(rg 생산 파일 2 줄 = AST `recordGivebackMarks` 관심 호출 자리): 처리기 L79(defer L77 · `recover` L78, class "panic") · 본문 L121(`Record` 실패, B14).

### 1-c. 토글 판정 자리(AST — design D4)

- a197: `noteExternalBuyBlock`(L73-88) **B1 if L74**(`!o.opts.ExternalBuyCancel`) → **반환 L75** — 토글 거짓이면 대기열에 넣지 않음. 단계 `runExternalBuyStage` 는 B1 if L108(`len(queue) == 0 || ctx.Err() != nil`) → 반환 L109 로
  `handleExternalBuy` · 처리기에 닿지 않음 → `externalBuyLog` 호출 0(호출 자리 9 가 전부 단계 안 — 위 표). 호출자 `exitloop.go:1714`(판정 경로의 반대 미체결 갈래) 하나(rg).
- a218: `recordGivebackMarks` **B1 if L74**(`!o.opts.TrailingFloor || …`) → **반환 L75** — defer(L77) 등록 앞이라 처리기도 없음 → `givebackFailed` 호출 0.
- 그래서 토글 OFF = 두 편집 함수가 불리지 않음 → upstream 동일(불변식 3).

## 2. 본문을 고칠 기존 함수 · 고치지 않는 함수

| 함수 | 편집 | 번들 |
|---|---|---|
| `ExitObserver.externalBuyLog` | 회수 한 줄 | 1.4 |
| `ExitObserver.givebackFailed` | 쓰기 두 호출의 받는 쪽 | 1.4 |
| `runExternalBuyStage` · `handleExternalBuy` · `recordExternalBuyCritical` · `recordGivebackMarks` · `endExitOrderCycle` · `ObserveOnce` | 무편집 | — |
| (새) `ExitObserver.givebackWarn` — 새 파일 | 새 함수 | base 에 없음(gate ⑤ 비대상) |

## 3. census · 핀 — 이 파일들을 읽는 시험

- 소스를 읽는 engine 시험(`parser.Parse*` · `ReadFile` · `filepath.Glob` 등 rg) 중 두 대상 파일 · 함수를 보는 것:
  - `a218_trailing_floor_internal_test.go` `TestA218GivebackRecordingRunsAfterTheCycleSettles` — 생산 파일 전체에서 `recordGivebackMarks` 호출 수 1 · `ObserveOnce` defer 순서. 새 파일이 그 호출을 더하지 않으므로 영향 0.
  - 그 밖에 `a197_external_opposite_buy.go` · `a218_giveback.go` 파일명을 쓰는 시험은 증거 탐침뿐(rg). `"ExitOrderLog"` · `"GivebackLog"` · `"Warn"` AST 선택자 census 는
    `a198_clear_cancel_log_order_test.go:167`(`noteClearCancelFailure` 의 `Warn` 부재 — 대상 밖) · `cmd/tossctl/a129_engine_runtime_exit_order_log_test.go:48`(배선 키 — 무편집)뿐.
  - `recover` 호출을 세는 census(`a112_shadow_structure_test.go` L560 · L759)는 `strategyCycleWithShadow` · `collect` 만 봄 — 대상 밖.
- a166 배선 census(`internal/accountbudgetruntime`)는 배선 함수 본문을 고정함 — 배선 무편집이라 영향 0.
- 새 파일 `a226_log_write_recover.go` 는 engine 패키지의 「생산 파일 전수」 census 에 들어감 — 그 census 들이 금지하는 호출(`recordGivebackMarks` 등)을 쓰지 않음.

## 4. 깨질 시험

### 4-a. 기존 시험(증거 탐침 제외) — 0 예상

- 싱크 정상에서 줄 · 래치는 바이트 같음 → a197 · a218 · a219 · a222 · a225 의 줄 · 반복 줄 단언(`TestA218GivebackFailureLinesAreClassedAndBounded` 등)은 그대로.
- 패닉 싱크로 a197 · a218 을 재는 기존 시험은 없음(rg `panics = true` — a129 · a198 · a225 시험만, a197 토글 · a218 핸들을 켜지 않음 — 대상 밖 경로).

### 4-b. 증거 탐침 `a226_evidence_probe_test.go` — 처분

- (a) · (b) · (c) · (d) → 정식 시험 `a226_panicking_sink_test.go` 로 옮김(design 시험 1 · 3 · 4 · 7), 헬퍼 `a226Pager` · `a226Contained` 도 옮김.
- (e)(a090 `logUnobserved`, 범위 밖 — 지금 FAIL) → 스위트에서 뺌. 원문은 `analysis/probe.txt` 그대로, issues 에 남김.
- 탐침 파일은 지움.

## 5. 경계 — 하지 않는 것

같은 싱크의 다른 무보호 쓰기(`noteQuoteCurrency` 판정 순회 안 L609 · `logUnobserved` · `logZeroFloor` · `c.Log` 넘겨받는 부품 · `attestation_watch.go:356`)는 무편집(design D5 → issues).

## 6. Manager 추가(2026-12-05) — 시험 파일 기존 함수 `a225OpsQueries`

`internal/app/engine/a225_evidence_probe_test.go` 의 `a225OpsQueries`(base L246-272, AST branches 5, 호출 자리 `TestA225EvidenceOpsQueries` 하나 — rg)도 편집함 — 활성 경로만 읽어 a225 archive 뒤 base 에서 FAIL(게이트 ⑦ 을 막음). 활성 · archive glob 두 패턴 + 「정확히 하나」 검사(선례 `internal/journal/a087_exit_slippage_query_test.go:22`), 나누기 루프 무편집. 번들 `function-logic/internal-app-engine--a225opsqueries/`(gate ⑤ 대상 셋째).
