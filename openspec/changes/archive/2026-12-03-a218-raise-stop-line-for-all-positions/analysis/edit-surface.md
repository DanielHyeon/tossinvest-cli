# a218 1.3 — 편집 표면 · 전제 검증

- 측정 순간: 2026-12-03, worktree `/home/daniel/tossos-work/a218`, HEAD `c084fca86`(Go 소스는 base `bad2ba5f5` 와 같은 바이트 — 1.1~1.4 는 Go 무수정).
- **판정 기준 design**: 이 worktree 의 `design.md` **미커밋 개정판**(리뷰 r1 반영 — 2026-12-03 15:58 KST 관측, Manager 편집 중, 이 문서는 그 파일을 고치지 않음).
  커밋된 `88fe5daf8` 판과 판정이 갈리는 곳은 둘 다 적었다(D2 · D3 · D4 · D5 · D6 이 바뀜).
- 분기 근거: `analysis/ast-evidence/*.ast.json`(tools/logic-map, 3차 28 + 이번 16 = 44) 과 기계 줄 대응 `ast-evidence/branch-lines.txt`(이번에 재생성).
  표기 `함수 Bn Lx` = 그 ast.json 의 n 번째 분기와 그 줄. 이번 추가 명령은 `ast-evidence/commands.txt` 끝 절. 손으로 고른 분기 주장 없음.
  편집 대상 기존 함수의 pre-edit FLM/BTM 11 번들은 `analysis/function-logic/`(1.4, `harness/gen_flm_preedit.py`), 분기별 시험은 커버리지 실측
  `harness/btm-coverage.json` · `.log`(engine(`-tags tossos_testseams`) · config 시험 102 개를 하나씩, 전부 rc 0 — `harness/btm_coverage.py`).
- 실행 증거: `analysis/experiments/d5_busy_deadline_probe.go.txt` · `.out.txt`(저장소 시험이 아닌 scratch 탐침, 재현 방법은 .out.txt 머리).
- 줄 번호 · 문자열 출현 · 호출 자리는 `rg` 전수(각 절에 명령 모양). CodeGraph 는 이번 1.3 에서 질의하지 않았다(대상 함수의 생산 호출자가 모두 0~1 개라 `rg` 전수로 충분).
  CodeGraphContext: `not-applicable: CGC 미가동(2026-12-02)`. `make sdd-sync` 미실행.
- 표기: **확인함**(AST · 커버리지 · rg · 실행으로 직접 봄) / **반증**(design 문장과 코드 · 실행이 다름) / **추정**(코드에서 유도, 실행 안 함).

## 요약 — design 전제 판정

| 항목 | design(개정판) 전제 | 판정 |
|---|---|---|
| (가) | 하한은 기존 baseline 들과 **같은 정규화**(`CanonicalDecimal` · 호가 단위 처리) 뒤 재판정, 관례가 없으면 보고하고 멈춤 | **호가 단위 정규화 관례는 없음 → 보고(멈춤 조건)**. 기존 baseline(rung lock · runner trail · admitted stop)의 공통 관례는 평가기의 `formatPrice`(정확한 십진 표기, 비종결이면 12 자리 올림)뿐이고 호가 단위로 맞추지 않는다. baseline 이 주문가가 되는 대체 갈래는 있으나 생산 경로에서 닿지 않음(확인함) |
| (나) | `checkLadderPolicyStillFits` 는 저장 보호선(`floorExpectedState.Baseline`)과 비교, a150 은 보고만 | **overlay 값을 받음(확인함)** · **a150 도 지금 같은 상태(확인함)**. 그런데 수리문 `floorExpectedState.Baseline` 은 a150 이 세운 울타리에서는 a150 상향 **전** 값이라 a150 동작까지 바꾼다 → 「a150 은 보고만」 과 같은 문단 안에서 충돌. a218 하한 **전** 값으로 비교해야 함(§(나)) |
| (다) | D3 재평가 자리는 judgeLadder · judgeRatchet(또는 새 헬퍼), 저장 line = tx 가 다시 읽는 행 | **확인함** — 자리 L1174→L1180(LADDER) · L1108→L1114(RATCHET), 같은 열 · 같은 디코더 · 울타리가 snapshot ID 강제 |
| (라) | refresh · SameExitOperationalLine | **확인함** — 하한이 오르는 주기는 `CurrentProtection` 이 달라 항상 전체 판정 |
| (마) | 깨질 구조 시험 | 확정 4(렌더 해시 var · a166 shapes · schema 표 목록 · a217 v37 상수 단언). 개정 D6(a197 선례)이라 a163 · a208 · a074 audit 시험 무변 |
| (바) | v38 관례 · D5 쓰기 기한 ≤ 250 ms | v38: **확인함**(마이그레이션 함수 편집 0). **D5 기한: 반증(실행)** — 다른 연결이 쓰기 잠금을 쥐면 250 ms 기한 context 의 `BeginTx` 가 **4.5~4.7 초** 뒤에 `SQLITE_BUSY` 로 돌아옴. design 의 「안 멈추면 보고하고 멈춘다」 조건 |

| (사) | D4: judge 에서 a150 하한을 빼면(`m.state = *floorExpectedState`) a150 없는 경로와 같음(pending · CancelPendingFirst 포함) | **확인함** — 울타리 사본은 Baseline 대입 직전 값, record B5 · 저널 울타리가 울타리 nil 로 꺼짐 |
| (아) | a197 식 별도 RecordChange · a166 shapes | **확인함** — NewContext 렌더 전체 비교라 shapes.json 갱신 필요(sites.json 무관) |
| (자) | 눌림 PK 의 lifecycle_generation 을 엔진이 가짐 | **확인함** — `managed.state.LifecycleGeneration`(≥ 1 강제) · `managed.position.InstanceSeq` |

§Manager 에 결정 대상을 모음. design 「추정」 판정 — §추정. (D5 쓰기 기한 질문 = (바) 의 탐침.)

---

## (가) 정규화 관례 · baseline 이 주문가가 되는 곳

**정규화 관례(확인함 — AST).**
- rung lock: `lockPrice`(ladder.go:503-510, B1 L505)는 `formatPrice(entry × (1 + stopPct/100))`(L509). `formatPrice`(decimal.go:138-143) B1 L139 — `exactDecimal`(decimal.go:174-198)이
  종결 소수면 그 표기, 아니면 `ceilAt(r, scale)`(scale = 12, decimal.go:42). 호가 단위 처리 없음(`rg -n -i tick internal/exitpolicy` — 주석 3 줄뿐).
- runner trail: `EvaluateLadder` 가 `formatPrice(trail)`(ladder.go:398-400 후보) — 같은 관례.
- admitted stop: `workingSet` B31 L740-743 이 `protection.Risk.StopPrice` 문자열을 그대로 `state.Baseline` 에 넣음(비교는 `riskcalc.CompareDecimal`). 전략 intent 의 값이며 exitpolicy 가 정규화하지 않음.
- 입력 previous: 평가기는 판정 입력 보호선을 `formatPrice(previousBaseline)`(ladder.go:364)로 다시 써서 출력 `CurrentProtection` 으로 내보낸다 → 커밋되는 값은 늘 `formatPrice` 표기.
- `riskcalc.CanonicalDecimal`(riskcalc/decimal.go:109-115)은 엔진에서 관측 ID 해시 입력(exitloop.go `stableObservationID`)에만 쓰이고 baseline 에는 쓰이지 않음.
- 결론: 「`CanonicalDecimal` · 호가 단위 처리」 관례는 **없다**. 있는 관례는 「정확한 십진(또는 12 자리 올림) — 호가 단위 무시」. → **design 문구대로면 멈춤 조건**. 선택지(Manager):
  - (1) 기존 관례를 따른다: 하한을 정확한 십진으로 계산(× 0.98 = 49/50, × 1.012 = 253/250 — 분모가 2 · 5 뿐이라 늘 종결 소수, 평가기가 같은 값으로 다시 씀). 재판정 문제 없음
    (다음 주기 재계산 = 저장 값 → 「하한 > 보호선」 거짓 → 하한이 매 주기 다시 서는 고리 없음 — 추정, 산술).
  - (2) 호가 단위로 맞춘다: 새 관례(기존 baseline 과 다름). 올림이면 보호 쪽이지만 `< 관측가` 를 다시 판정해야 하고, 내림이면 덜 보호. KR 호가표가 이 저장소에 있는지부터 찾아야 함(이번에 안 봄).
- **baseline 이 주문가가 되는 갈래(확인함 — AST).** `exitFallbackLimit`(exit_lower_limit.go:294-299) B1 L295 거짓 갈래 · `sellIntent`(exitloop.go:1861-1887) B1 L1863 — 관측가가 빌 때만.
  두 함수의 유일한 경로는 `submit`(L1520) → `exitLimitPrice`(B1 L281) → `sellIntent`(L1570)이고, `submit` 의 생산 호출자는 `record` L1478 하나(`rg -n '\.submit\(' internal/app/engine --glob '!*_test.go'` = 1),
  넘기는 값은 `snapshot.ObservedPrice`(L1354). 평가기가 양수 아닌 관측가를 거절하므로(ladder.go:333 · ratchet.go:347 `positive("observed price", …)`) 생산 경로에서 이 갈래는 닿지 않는다.
  r1 의 「baseline 은 주문가가 아니다는 틀림」 은 갈래 존재로서는 맞고, 도달성으로는 지금 닿지 않음 — 둘 다 사실. 지금도 rung lock(예: 진입 70,100 × 1.008 = 70,660.8)이 호가 단위가 아닌 채
  저장되는 것과 같은 상태다. 그 밖의 baseline 출현은 주문 줄 로그(exit_order_log.go:109) · 판정 입력(L1099 · L1157) · ChangedFromState(L1114 · L1180) · 표 교체 방어(L1301) · 기동 로그(L840 · L869).

## (나) `checkLadderPolicyStillFits` 가 받는 값과 a150

1. **받는 값(확인함 — AST).** B5 L1305 의 cmp = `CompareDecimal(lock, m.state.Baseline)`(L1301). 생산 호출자는 `judgeLadder` B2 L1135 하나
   (`rg -n 'checkLadderPolicyStillFits\(' internal --glob '!*_test.go'` = 정의 + 1). D1 하한이 judge B6 L1042 뒤 · B7 L1047 앞에서 서면 judge → B8 L1048 → judgeLadder B2 순서라 **하한 뒤 값**을 받는다.
2. **a150 은 지금 이미 같은 상태(확인함).** `workingSet` B31 L740-743 이 판정 전에 admitted stop 으로 올리고(`previous := state` 를 울타리로) judge 는 그 `m` 을 받는다.
   B5 갈래는 `TestARungTableSwappedUnderALivePositionIsRefused` 외가 탄다(`function-logic/internal-app-engine--exitobserver.checkladderpolicystillfits/branch-test-map.md`). → 보고 대상.
3. **design 수리문의 충돌(추정 — AST 경로).** 개정 D2 는 「저장 값(`floorExpectedState.Baseline`, 없으면 `m.state.Baseline`)을 넘긴다」 와 「a150 에도 같은 문제가 있으면 보고만」 을 함께 적는다.
   그런데 a150 이 울타리를 세운 주기의 `floorExpectedState.Baseline` 은 a150 상향 **전** 값이므로, 그 문구대로 구현하면 a150 주기도 비교 대상이 바뀐다. 「저장 보호선 < lock ≤ admitted floor」 이면
   지금은 통과 → floor 커밋 → 다음 주기 자가 치유인데, 바뀐 뒤에는 거절(`alertRefused`, 판정 없음) → floor 가 커밋되지 않으니 **매 주기 같은 거절 — 그 포지션 손절 판정 정지**. 토글 거짓 동작도 바뀐다(결정 4 위반).
   → **권고**: 비교 대상 = **a218 하한 전 값**(a150 이 올렸으면 그 값). 구현은 `managed` 에 필드 하나(구조체 필드 추가 — 함수 본문 아님, workingSet 의 `managed{…}` 리터럴은 키 지정이라 무편집 →
   a090 census 무관)를 하한 함수가 채우고 L1301 이 그것이 있으면 그것과 비교. 같은 필드가 개정 D3 의 「a218 이 바꾼 것만 되돌림(a150 값 · 울타리는 남김)」 의 되돌림 값도 된다.
4. 남는 한계(기록만): 하한 보호선이 커밋된 뒤의 표 교체 방어는 커밋된(더 높은) 값과 비교한다 — rung 승격으로 보호선이 오른 뒤와 같은 성질. a218 이 새로 만드는 틈은 「같은 주기」 하나이고 위 수리가 그것을 닫는다.

## (다) D3 재평가 자리 · 저장 line 입력 모양

1. **자리(확인함 — AST).** 평가 스냅숏은 `judgeLadder` L1173 `EvaluateLadderSnapshot` → B6 L1174(실패) → L1180 `ChangedFromState` → B7 L1187 → B8 L1190(refresh/record),
   `judgeRatchet` L1107 `EvaluateRatchetSnapshot` → B4 L1108 → L1114 `ChangedFromState` → B5 L1116 → B6 L1119 에서만 생긴다. 재평가는 **L1174~L1180 · L1108~L1114 사이**(또는 두 함수가 부르는 새 헬퍼)여야
   (a) 발의 유무 · (b) 복구 선택을 본 뒤 refresh/record 갈림 전에 되돌릴 수 있다. judge 에서는 스냅숏이 없어 불가. 두 함수 모두 편집 대상(High-risk, a163 렌더 해시 대상) — pre-edit 번들 있음.
   - (a) 「실행 가능한 발의」 = `snapshot.ExecutableProposal()` 이 비지 않음(snapshot.go:54-59, B1 L55 `!s.Orderable || s.ProjectedQuantity == "0"` 이면 빈 발의). pending 으로 억제된 주기는 Orderable 거짓 → 하한 유지(그 주기 record B5 는 `orderable` 거짓이라 안 탐).
   - reJudge 제외: judge B4 L1026 `if m.reJudge` — 하한 함수가 judge 에서 `m.reJudge` 면 첫 줄 반환하면 D3 「처음부터 빼는 경우」 가 judgeX 편집 없이 된다.
2. **tx 가 쓰는 저장 line(확인함 — AST).** `recordExitJudgementTx` B36 L544 → `savedLine = &saved.Line`, B37 L549 의 선택은 `SelectRecoverySnapshot(savedLine, recomputed.Line)`(exit_state.go:548).
   `saved` 는 같은 tx 의 `scanExitProgress` 가 `e.effective_snapshot_json` 을 `decodeStoredSnapshot` 으로 푼 값(B4 L707 · B5 L709).
3. **엔진의 line(확인함 — AST).** `m.state.Snapshot.Snapshot` 은 `scanExitStateResult` 가 **같은 열**을 **같은 디코더**로 푼 값(B21 L695 실패 → 손상, B22 L701 평탄 열 · `line.CurrentProtection != s.Baseline`
   등 불일치 → 손상, 통과하면 L712 대입). SEED · legacy 행은 열이 NULL 이라 둘 다 nil(B17 L675 · B9 L640 / tx 쪽 B4 거짓). a150 의 B31 은 `state.Baseline` 만 바꾸고 `Snapshot` 은 그대로(L740-743).
4. **같은 입력인가(확인함 — 울타리로).** 하한은 늘 울타리(`floorExpectedState`)와 함께 간다. tx 는 선택 전에 울타리 B12-B17(L448-464)에서 `current.Effective.Line.SnapshotID` 와
   `expected.Snapshot.Snapshot.Line.SnapshotID` 등을 비교하고 다르면 `ErrExitObservationConflict`. SnapshotID 는 InputDigest · 정책 digest 로 묶이고(`finishIDs` snapshot.go:253-257) 평가기는 결정적 →
   선택까지 간 tx 의 `savedLine` 은 엔진의 `m.state.Snapshot.Snapshot.Line` 과 같다. `ChangedFromState`(snapshot.go:241-251)는 `Changed` 만 바꿔 ID 무관 → 사전 검사에 넣는 스냅숏은 그 앞뒤 어느 것이든 같음.
   **입력 모양**: `SelectRecoverySnapshot(saved *ExitLineSnapshot, recomputed ExitLineSnapshot)` — `m.state.Snapshot.Snapshot` 이 nil 이면 nil(그때 함수는 recomputed 검증만 — recovery.go:138-140, tx 도 같음),
   아니면 `&m.state.Snapshot.Snapshot.Line`; 둘째는 하한을 넣고 평가한 스냅숏.
5. 생략 판정의 넓이(확인함 — 3차 탐침 + 위): 원인을 가리지 않으므로 N2 주기도 빠지고 그 주기 결과는 OFF 와 같은 격리(개정 D3 (b) 와 같음).
6. 참고(r1 P1-1, 코드 경로 확인): 정리 갈래 `clearTheSymbol` 은 pending 이 있으면 `ReleaseClearedExitProposal`(exitloop.go:1772-1777)로 pending 열을 쓰고, 울타리 B17 L464 가 `PendingAction` 등을 비교하므로
   같은 주기 울타리는 깨진다 — 개정 D3 이 하한을 발의 주기에 세우지 않는 이유와 맞다.

## (라) `refreshObservation` · `SameExitOperationalLine`

- `ExitObserver.refreshObservation`(exitloop.go:1207-1226, 분기 3): B1 L1210 시세 만료 → nil, B2 L1219 `ErrExitObservationConflict || ErrExitObservationStale` → **nil(삼킴)**, B3 L1222 그 밖 → 감싸 반환.
- `SameExitOperationalLine`(exit_observation_refresh.go:265-267, 분기 0) = `sameExitOperationalLine`(L160-169, 분기 0) 감싸개. 비교 19 필드에 `CurrentProtection`(L162) 포함.
- 결론(확인함): 하한이 오른 주기의 평가 `CurrentProtection` = `ComputeProtectedStop` 결과 ≥ 하한(입력 previous) > 저장 보호선 = 저장 line 의 `CurrentProtection`(scanExitStateResult B22 L701 이 둘을 묶음)
  → requiresFullJudgement L1204 둘째 항 참 → `record`. refresh 로 새지 않음. 같은 하한을 다시 계산하는 주기는 하한 조건 거짓 → refresh 그대로.
  새더라도 저널 refresh 는 B23 L127 에서 `ErrExitObservationConflict` 로 거절, 엔진은 B2 로 삼킴(그 주기 판정 없음) — 시험 22 옆에 「하한 주기는 refresh 를 안 부름」 단언 권함.

## (마) 깨질 구조 시험 전수(기대값 갱신 대상)

조사: `rg -l --glob '*_test.go' '"exitloop\.go"|"exitwiring\.go"|"interlock\.go"|"engine\.go"'`(20 파일) + 편집 함수 이름 문자열 전수
(`'"(judge|record|ObserveOnce|judgeLadder|judgeRatchet|checkLadderPolicyStillFits|mergeEngine|ExitObserver|recordGateSettings|NewContext|workingSet|isProtective|reportSourceAge)"'`)
+ engine · journal 의 `go/parser`·`go/ast` 시험 중 대상과 겹치는 것 + `SchemaVersion|user_version` · 표 이름 전수. 각 파일은 검사 본문을 읽고 판정.

**확정(기대값 갱신)**

| # | 시험 · 자리 | 깨지는 것 | 갱신 | FLM |
|---|---|---|---|---|
| 1 | `internal/app/engine/a163_judgement_pin_test.go` var `a163JudgementRenderHashes` | `judge`(D1 · D4) · `judgeLadder` · `judgeRatchet`(D3) 렌더 sha256. `record` 는 개정 design 에서 무편집이면 그대로 | 값 + 이유 주석(a189 · a217 선례), 렌더 diff 원문을 `analysis/render-hash/` 에 | 패키지 var — 불필요 |
| 2 | `internal/accountbudgetruntime/testdata/a166-wiring/shapes.json` 키 `internal/app/engine/engine.go\|\|NewContext` | NewContext 본문 렌더(D6 의 새 RecordChange) | 값 | testdata — 불필요 |
| 3 | `internal/journal/schema_test.go` `TestSchemaTablesAndColumns` | `wantTables` 전수 비교(L191)에 `exit_giveback_marks` 없음 | 한 줄 | 필요 — 번들 있음 |
| 4 | `internal/journal/a217_reapply_test.go` `TestA217MigrationV36ToV37AddsOnlyTheCompanionTable` | L644 상수 단언 `SchemaVersion != 37` | 상수 항 삭제(열린 저널 버전 37 단언은 유지) | 필요 — 번들 있음 |

`recordGateSettings` 를 쓰지 않으므로(개정 D6) a163 `TestA163TheReportToggleIsTheLastAuditedSettingAndOnlyItsChangeIsWritten` · a208 두 시험 · a074 네 시험은 무변. a197 기동 시험(`TestA197StartupAuditsTheLoadedExternalBuyToggle`)은
설정 이름으로 거르므로 무변. (커밋 판 design 의 「recordGateSettings 끝 행」 이었다면 새 인자 때문에 시험 함수 7 개 + 생산 2 개를 고쳐야 했음 — 개정으로 사라짐.)

**영향 없음(확인함 — 검사 본문 읽음)**

| 시험 | 검사 | 이유 · 새 코드 제약 |
|---|---|---|
| `a090_workingset_exits_test.go` | workingSet 위치 루프 탈출 census | workingSet 무편집(D4 는 judge), `managed` 필드 추가는 키 지정 리터럴이라 무관 |
| exit 이벤트 열거(`ExitEvent*` exit_state.go:771-788 · a200 · a217) | 이름 목록 | 새 exit 이벤트 없음 — 하한은 정상 판정 이벤트, 눌림은 새 표 |
| `a087_submit_structure_test.go` | submit 순서 · Run 의 ObserveOnce→token→Sleep | ObserveOnce 호출 순서 무변 |
| `a111_flat_exit_observation_test.go` L1205 | ObserveOnce 의 `MaxExitObservationCycle` 0 회 | 눌림 기록 함수가 그것을 부르지 말 것 |
| `a071_readiness_assembly_test.go` | exitloop.go · exitwiring.go 에 `ProtectionReadiness` · `ReadinessAdapter` · `checkProtection` 금지 | 이름 제약 |
| `a094_exit_clear_test.go` L897 | exitloop.go 에 `RecoverPending` 금지 | 이름 제약 |
| `a163_judgement_pin_test.go` (b) census | `SourceTimestamp` · `SourceAgeReport` 식별자 자리 | 새 토글 이름이 그것이 아니면 무관 |
| `cmd/tossctl/a092_exit_options_pin_test.go` · `a163_engine_runtime_source_age_log_test.go` | engineRuntime 의 ExitObserverOptions 키 | 새 토글은 `Context.ExitObserver` 에서만 덮을 것 |
| `a130_trade_outcome_refusal_log_test.go` · `a087_admission_dataflow_test.go` | NewContext 의 `bindApplyHooks` · 하한가 판 생성자 | audit 단계 편집과 무관 |
| `a150_exit_protection_test.go` 보류 시험(`TestA150MismatchedStopCannotWeakenAdmittedProtection` stop-90 · `testA150FloorRestart` 94 · `TestA150FloorReconciliationPreservesExistingPendingSell`) | floor 보류 | 관측가 94 ≥ 저장 보호선 90 → 개정 D4(관측가 < 저장 보호선일 때만 a150 하한 뺌)에 안 걸림, record B5 무편집(추정 — 3.x 실행으로 확인) |
| `seal_test.go` · config `NumField` 시험 | Context · Notifications 필드 수 | 대상 구조체 무편집 |

## (바) 스키마 v38 · D5 쓰기 기한

**v38 관례(확인함 — rg · AST).** a217 v37: SQL 상수는 기능 파일(`a217_reapply.go:26`), 단계는 `migrations` 패키지 var 끝 원소(`schema.go:177`), `const SchemaVersion = 37`(`schema.go:6`).
`defaultMigrationPlan`(schema.go:37-39, 분기 0 — `ast-evidence/journal--defaultMigrationPlan.ast.json`)은 var · 상수만 읽어 본문 무변 → **v38 도 마이그레이션 쪽 편집 함수 0**(gate ⑤ 대상 아님,
사유: 상수 · 패키지 var 편집뿐). 표 모양은 a217 동반 표 관례(STRICT · CHECK · 기존 표 무편집 · 롤백은 백업 복원). a217 은 FK 를 걸었다 — 눌림 표의 FK 는 design 미정(정보성 표라 없어도 됨).
SchemaVersion 리터럴 고정 시험: `rg -n --glob '*_test.go' 'SchemaVersion|user_version' internal cmd | rg '3[5-8]\b'` → 상수 비교는 `a217_reapply_test.go:644` 하나. strategyrouter · engine 시험은 `journal.SchemaVersion` 주입이라 따라감.

**D5 쓰기 기한(반증 — 실행).** 개정 D5 는 「짧은 기한(≤ 250 ms) context 로 쓰고 기한이 지나면 버림 — 저널 busy_timeout 5 s 를 손절 루프가 기다리지 않게」, 「저널 쓰기가 context 기한에 멈추는지
1.3 에서 확인, 안 멈추면 보고하고 멈춘다」 라고 한다. 탐침(`experiments/d5_busy_deadline_probe.go.txt`): 저널과 같은 DSN(`journal.go:221-225` — WAL · synchronous full · foreign_keys ·
busy_timeout(5000) · `_txlock=immediate`, 드라이버 modernc.org/sqlite v1.54.0)으로 임시 파일을 열고 연결 A 가 `BEGIN IMMEDIATE` + INSERT 로 쓰기 잠금을 쥔 채, 연결 B 가 기한 context 로 `BeginTx`:

| 기한 | 반환까지 | 오류 |
|---|---|---|
| 250 ms | **4.705 s**(첫 실행 4.506 s) | `database is locked (5) (SQLITE_BUSY)` |
| 1 s | **4.456 s**(첫 실행 4.306 s) | 같음 |
| 잠금 해제 뒤 250 ms | 0 s | 없음 |

→ context 기한은 busy 대기를 끊지 못한다(드라이버의 interrupt 는 busy 처리기 대기 중에는 효과가 없음 — 관측). 눌림 기록을 판정 루프 goroutine 에서 동기로 쓰면 다른 쓰기가 잠금을 쥔 동안
그 주기가 최대 약 5 초 늘고, 다음 주기 손절 판정이 그만큼 늦다(안전 불변식 4). design 이 정한 대로 **멈추고 보고**. 대안(Manager 결정): (1) design 대안 — 구조화 로그 한 줄(저널 쓰기 없음),
(2) 눌림 기록 전용 연결 · 낮은 busy_timeout(예 PRAGMA busy_timeout 200) — journal 새 API, (3) 판정 루프 밖 goroutine 에 넘기고 잠금이면 버림(주기 겹침 · 종료 순서 처리 필요).

## (사) D4 — judge 에서 a150 하한을 빼면 a150 없는 경로와 같은가(Manager 추가 질문)

**확인함(AST · 대입 전수).** `workingSet` 안에서 `state` 를 바꾸는 대입은 L627 `state := result.State` · L672 `state = opened` · L743 `state.Baseline = protection.Risk.StopPrice` 셋뿐
(`grep -n 'state := \|state = \|state\.[A-Za-z]* = '` 를 L611-745 로 거름). 울타리 사본은 L741 `previous := state` — L743 **직전**이라 a150 이 없는 경로가 `managed.state` 로 넘기는 값과
바이트 단위로 같다(정책 신원 L674 `managedPolicyIdentity(state, …)` 도 상향 전 `state` 로 계산). `managed` 리터럴(L746-750)의 나머지 필드(`policyIdentity` · `identityErr` · `reJudge` ·
`reJudgeVersion`)는 두 경로가 같다. 그래서 judge 에서 `m.state = *m.floorExpectedState; m.floorExpectedState = nil` 을 하면:
- judgeX 평가 입력(L1099 · L1157 의 Baseline, Pending* 필드)과 `ChangedFromState` 비교값이 a150 없는 경로와 같음 → 같은 스냅숏 · 같은 `CancelPendingFirst`.
- `record` B5 L1387 은 `m.floorExpectedState != nil` 만 보므로 거짓 → B6/B7 L1392 정리 갈래(실제 취소 · `clearTheSymbol` 의 pending 해제 L1772-1777)로, a150 없는 경로와 같음.
- 판정의 `ExpectedFloorState` 가 nil(record L1347) → 저널 울타리 B12 L448 를 건너뜀 → pending 해제가 울타리를 깨는 r1 P1-1 경로가 생기지 않음. B38 L550 도 거짓 → 선택 오류는 a150 없는 경로처럼 격리(B39).
- 남는 차이: workingSet 의 a150 부수 효과(B8 L632 protection 불일치 latch · 알림 등)는 하한을 빼기 전에 이미 일어남 — 지금도 a150 이 없던 경로와 다른 부분이고 D4 가 바꾸지 않는다.
- 조건 `quote < floorExpectedState.Baseline` 이면 평가기는 그 저장 보호선(= composed 의 previous 하한 이상) 아래 관측으로 반드시 돌파를 낸다(EvaluateLadder B25 L439 · EvaluateRatchet L422 엄격 `<`) → 같은 주기 보호 발의.
- 자리: judge B1 L1012 뒤 어디든 관측가가 있다. 하한 함수(D1) 앞 · `breakEven`(B6 L1042, 진입가 · 수량만 읽음 — 사본과 같음) 앞뒤 무관. `noteHeldProposal`(B2 L1019)은 pending 필드만 읽어 두 사본이 같음.

## (아) a197 식 별도 기동 audit · a166 shapes

**확인함.** a197 은 `NewContext` 의 `recordGateSettings` 호출 뒤 별도 `auditLog.RecordChange(audit.ActionExternalOppositeBuyCancel, "engine.cancel_external_opposite_buy", …)`(engine.go:496-499)이고
실패면 기동 거절(같은 오류 문구). `a166_wiring_census_test.go` L208-216 은 `shapes.json` 에 키가 있는 함수(`internal/app/engine/engine.go||NewContext` 있음)를 주석 없이 gofmt 렌더해
**문자열 전체 비교**(`reviewed function shape changed`) — 현재 값에 a197 RecordChange 가 들어 있음. → 같은 모양의 한 갈래를 더하면 NewContext 렌더가 바뀌어 **shapes.json 의 NewContext 값 갱신 필요**((마) #2).
sites.json(중요 호출 자리)은 `RecordChange` 가 `wiringImportant` 대상(Do · RoundTrip · NewClient · Budget · official/accountbudget 생성자 · net/http)이 아니라 무관.
새 audit action 상수(audit.go)는 상수 추가뿐(census 시험 없음 — `rg ExternalOppositeBuyCancel internal/audit` = 정의 2 줄).

## (자) 눌림 PK 의 lifecycle_generation

**확인함.** 열 `exit_states.lifecycle_generation`(position_policy.go:22 `ALTER TABLE exit_states ADD COLUMN lifecycle_generation INTEGER`)은 `exitStateSelect` 끝 `coalesce(lifecycle_generation,1)`(apply_hook.go:600)로 읽혀
`ExitState.LifecycleGeneration`(apply_hook.go:553)에 들어가고 `scanExitStateResult` L613 이 `< 1` 을 손상으로 거절 → `managed.state.LifecycleGeneration` 은 늘 ≥ 1. `instance_seq` 는 `managed.position.InstanceSeq`.
ObserveOnce 끝에서 쓰는 `states []managed` 가 둘 다 들고 있다. 재편입(READOPT)은 같은 행의 lifecycle_generation 을 올림(개정 D5 가 인용한 apply_hook.go:733-745).
주의: D4 로 a150 하한을 뺀 사본도 같은 값을 가진다(사본은 같은 행).

## 추정 판정

| design | 판정 | 근거 |
|---|---|---|
| D8 「REAPPLY 의 max 는 하한 보호선을 유지(추정 — 시험 3.1-13)」(개정판에도 남음) | **확인함 + 새 사실** | `PlanReapply`(positionpolicy/a217_reapply.go:115-177) B13 L173: 새 값이 더 높거나 「낮춰 적용」 승인일 때만 바꾸고 아니면 `current.Baseline`(커밋된 하한) 유지. **승인된 하향은 하한 아래로 내릴 수 있고, 다음 주기 하한이 조건(armed ∧ 하한 < 관측가)을 만족하면 다시 올린다** — KR 트리거를 넘은 편입 LADDER 포지션에서 운영자 하향이 사실상 되돌려짐 |
| 커밋 판 D1 「baseline 은 주문가가 아니다(추정)」 | 개정판에서 삭제 — §(가): 갈래는 있음 · 생산 경로 도달 0 | |
| 커밋 판 D4 「OFF 보다 나빠지지 않는다(추정)」 | 개정판에서 삭제(D4 가 judge 의 a150 하한 빼기로 바뀜 — record B5 무편집이라 그 순서 문제 자체가 없음) | 참고: 커밋 판 수리였다면 울타리 경합(B17 L464)에서 OFF 보다 한 주기 늦는 경우가 있었음 |

## Manager 결정 · 보고 대상(design 무편집)

1. **(가) 정규화 — 멈춤 조건.** 「`CanonicalDecimal` · 호가 단위 처리」 관례가 없다. 기존 관례(정확한 십진 · 호가 무시)를 따를지, 새 호가 정규화를 들일지.
2. **(바) D5 쓰기 기한 — 멈춤 조건.** context 기한이 SQLite busy 대기를 못 끊음(실측 4.3~4.7 s). 구조화 로그 / 전용 연결 / 비동기 중 선택.
3. **(나) D2 문구 충돌.** `floorExpectedState.Baseline` 비교는 a150 동작을 바꿔 손절 판정 영구 거절 경로를 만든다. 권고: a218 하한 전 값(`managed` 필드 하나, D3 되돌림 값과 공유).
4. **D8 REAPPLY 승인 하향의 재상향** — 사용자 알림 문구에 넣을지.
5. 정보: 개정 D3 · D4 · D6 으로 `record` · `recordGateSettings` 는 편집 대상에서 빠지고 `judgeLadder` · `judgeRatchet` 이 들어온다. pre-edit 번들 11 개(judge · record · ObserveOnce · checkLadderPolicyStillFits ·
   judgeLadder · judgeRatchet · mergeEngine · Context.ExitObserver · NewContext · 시험 2)는 개정판 기준. `record` 번들은 지시 목록에 있어 남겼고 3.3 에서 무편집이면 지운다.
