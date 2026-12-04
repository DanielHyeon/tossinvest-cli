# a220 증거 — RATCHET 1.0R 통과 주기의 복구 선택 거부 → 격리(N2)

- 기준: worktree `/home/daniel/tossos-work/a220`, 브랜치 `feat/a220-ratchet-one-r-crossing-keeps-judging`, HEAD = origin/main `8faf9fbd6`(2026-12-04).
- 범위: 증거 단계만. 생산 코드 변경 0. 임시 시험 파일은 실행 뒤 생산 패키지에서 지웠고 사본을 `experiments/*.go.txt` 로 둠.
- 값은 전부 합성(엔진: KR 005930 · 진입 70000 · 초기 손절 68000 · 10 주 / 순수 함수: 진입 100 · 초기 손절 90). 운영 config · 저널 · .env · 토큰 파일은 읽지 않음.
- 표기: **확인함** = 이 문서의 산출물(AST · 시험 원문)로 잰 것. **추정** = 코드 읽기 · 논증뿐이고 시험하지 않은 것.
- 분기 번호(Bn)는 `ast-evidence/*.ast.json`(tools/logic-map 산출물)의 열거이고, 줄 번호 색인은 `ast-evidence/INDEX.md`(같은 폴더 `ast_index.py` 로 생성).

## 0. 결론

| # | 판정 | 상태 |
|---|---|---|
| N2 | 토글 OFF · RATCHET · BREAKEVEN · taken 0 에서 r 0.85 → 0.9 → 1.05 주기가 **격리 행 1개 + 격리 알림 1개**를 만들고, 그 뒤 관측가가 본전 보호선(70351.4) 아래(69000) · 초기 손절 아래(67000)여도 **매도 발의 0 · 주문 0**. 그 주기의 부분익절(4 주)도 나가지 않음. a218 토글 ON 도 같음 | 확인함(엔진 · 저널 수준, §3 E1 · E1b) |
| N2b | 같은 BREAKEVEN 단계에서 엔진 밖 **수동 매도**(taken 0 → 0.2) 뒤 1.0R 미만 주기(r 0.925)도 같은 B8 격리 | 확인함(엔진, §3 E2) |
| N2c | **HALF_RISK** 단계에서 수동 매도로 수량 10 → 7 이면 본전 매도가 문자열이 부동소수 끝자리만 바뀌어(70351.40562248995 → …97) 다음 라인 Breakeven 의 NextProtection 이 달라짐 → 같은 B8 격리. 10 → 8 은 문자열이 같아 격리 없음 | 확인함(엔진 §3 E3 · E3b, 비용 탐침 §5) |
| 범위 | 현재 선택기가 거부하는 쌍은 **RATCHET HALF_RISK · BREAKEVEN 두 단계의 같은 단계 쌍뿐**(전수 22,326 쌍 중 1,048). NONE · PARTIAL_LOCK · PROFIT_LOCK 과 단계가 바뀌는 쌍(여러 단계 건너뜀 포함) · LADDER 는 거부 0 | 확인함(순수 함수 전수 §4 · 엔진 대조군 §3) |
| 근본 원인 | B8(같은 단계면 다음 라인이 같아야 함)은 래더에서는 참인 불변식(`nextLadderLine` 입력 = 진입가 · rung · 정책)인데, 래칫의 다음 라인은 같은 단계 안에서도 r · taken · 본전 · 보호선에 따라 움직임 | 확인함(AST §2) |
| 추천 | **후보 D2** — `compareRecoveryStage` 에 같은 래칫 단계 안 NextTarget 하위 단계(B)를 넣고, B8 은 HALF_RISK 의 같은 목표 · 다른 다음 보호선(= 본전 문자열)만 거부하지 않음. 전수 거부 1,048 → 120(남는 것은 BREAKEVEN 의 같은 목표 · 보호선 상승 — a218 D3 (b) 가 기대는 거부), 엔진에서 N2 · N2b · N2c 모두 격리 없이 판정 계속, 기존 엔진 시험(a218 · a219 포함) 통과, 깨지는 기존 시험은 결함 규칙을 고정한 1 개 | §6 · §7 |

## 1. 기억 회고 (advisory — 현재 코드로 재검증함)

- Hindsight(bank `tossos-dev-episodes`): a218 종결 교훈 「RATCHET SelectRecoverySnapshot B8 는 다음 RatchetLine 부분 후보의 NextProtection=decision.Baseline 변경 시 거부 … OFF 에서 격리 … 기존 결함이며 후속 변경 필요」(2026-12-03). 현재 코드 `nextRatchetLine` L389 `protection := decision.Baseline` · `SelectRecoverySnapshot` B8 L162 로 재확인함.
- 같은 모양의 선례: a078(2026-08-03) — `compareRecoveryStage` 가 래더 첫 rung 활성을 거부해 실계좌 포지션 셋이 첫 익절선 통과 순간 격리됐고, 고친 뒤에도 격리 행이 남아 판정이 안 됐음(그래서 a084 의 `RecoverySelectorRevision` 재판정 장치가 생김). 근거: `internal/exitpolicy/recovery.go` L15-55 · L266-283 주석(현재 HEAD).
- ai-memory: 관련 세션 관찰만 있고 결정 페이지 없음.

## 2. 호출 사슬과 호출 자리 (CodeGraph + AST)

CodeGraph(primary checkout 색인, HEAD 동일 `8faf9fbd6` — worktree 는 색인 없음, explore 가 exitloop.go 를 「changed on disk」로 빼서 그 파일은 worktree 에서 직접 읽음):

```
judge(B9 L1078 default) → judgeRatchet → EvaluateRatchetSnapshot(L1135) → nextRatchetLine(snapshot.go L211)
judgeRatchet → record(L1156) → Journal.RecordExitJudgementResult(record L1490) → recordExitJudgementTx
recordExitJudgementTx → SelectRecoverySnapshot(L548) → compareRecoveryStage(recovery.go L158)
recordExitJudgementTx B37 L549(selectErr) → B38 L550(ExpectedFloorState) 거짓 → quarantineExitSnapshotTx(L553) → tx.Commit(L557) → ErrExitSnapshotQuarantined
record B18 L1498(ErrExitSnapshotQuarantined) → announceQuarantineFromLedger(L1507) → 알림 exit.snapshot_quarantined
다음 주기: workingSet → ActiveExitSnapshotQuarantine(L712) · NeedsReJudgement(L717) 거짓 → refused 목록 → judge B3 L1046 → alertRefused(L1047) → 판정 없음
```

`SelectRecoverySnapshot` 생산 호출 **자리**(함수당 자리 수, AST 열거 — 확인함):

| 함수 | 자리 | 역할 |
|---|---|---|
| `journal.recordExitJudgementTx` | 1 (L548) | 판정 tx 의 선택 — 거부 시 격리 행 기록(B39 L553) |
| `journal.validateExitEventArmSuppression` | 1 (L502) | 저장된 exit_events 를 읽을 때 같은 선택을 다시 돌려 증거를 검증(콘솔 계좌 이력) |
| `journal.StoredExitSnapshot.validate` | 1 (L179) | saved=nil — 단일 snapshot 검증만(이번 결함 무관) |
| `engine.ExitObserver.trailingFloorMustYield` | 1 (L169) | a218 하한을 그 주기에 뺄지 판정(D3 (b)) |

`compareRecoveryStage` 호출 자리 1(SelectRecoverySnapshot L158), `nextRatchetLine` 호출 자리 1(EvaluateRatchetSnapshot L211) — 확인함.
`RefreshExitObservation`(관측 갱신 경로)은 SelectRecoverySnapshot 을 부르지 않음(확인함 — grep). N2 통과 주기는 고점이 바뀌어 `requiresFullJudgement` 가 참이므로 refresh 경로를 타지 않음(추정 — Changed 계산 L234 근거, 엔진 실측 E1 에서 격리가 났으므로 record 경로임은 확인).

AST 근거(`ast-evidence/`):

- `nextRatchetLine` B4 range L377 이 후보 5개(HalfRisk · Breakeven · Partial · PartialLock · ProfitLock)를 돌고, B6 L382(`index == 2 && taken > 0` → Partial 건너뜀) · B7 L385(`r ≥ trigger` → 건너뜀). 남는 첫 후보의 보호선 기본값은 L389 `decision.Baseline`, B9 L391(Breakeven 후보 → `in.RealBreakeven`), B10 L393(명시 보호선 R 식). 따라서 같은 단계 안에서 다음 라인이 움직이는 입력은: r(B7), taken(B6), RealBreakeven(B9), 보호선(L389 기본값) — 확인함.
  - 단계별: HALF_RISK 의 다음 후보 = Breakeven(보호선 = 본전, B9), BREAKEVEN 의 다음 = Partial(보호선 = 현재 보호선) 또는 PartialLock(고정). NONE → HalfRisk(고정), PARTIAL_LOCK → ProfitLock(고정), PROFIT_LOCK → 없음. Partial 은 단계(Level)가 아님(`compareRecoveryStage` B6 range L296 의 순위 목록에 없음).
- `nextLadderLine` 서명 `(entry string, active int, policy LadderPolicy)` — 같은 rung · 같은 정책(B4 L144 에서 digest 일치 강제)이면 같은 출력. 래더에는 이 결함 모양이 없음(확인함 — 서명 + 엔진 대조군 L1).
- `compareRecoveryStage`: B1 L285(rung 있으면 rung 비교) → 아니면 B6 L296 의 Level 순위만, B9 switch L308 의 같음 → 0(B12 L313). 다음 라인은 보지 않음.
- `SelectRecoverySnapshot` B8 L162: `stage == 0 && (NextTarget 다름 || NextProtection 다름)` → `ErrRecoveryIdentity`. B4 L144(위치 · 세대 · 정책 · 진입가 · 초기 손절 · digest)가 그보다 앞.
- `recordExitJudgementTx` B37 L549 → B38 L550(`ExpectedFloorState != nil` → 관측 충돌, 커밋 없음) / 아니면 B39 L553 격리 + L557 커밋.
- `ApplyExitFill` B7 L1004(SELL) → L998 `TakenAfterFill` → B9 L1007 · L1008 `MoveTakenRatioTotal`: **엔진 밖 수동 매도도 taken 을 올림**(주석 「Every SELL counts」) — N2b 의 입력 경로(확인함 — 엔진 E2 에서 taken 0.2 실측).
- 격리 뒤: `workingSet` B23 L713(활성 격리) · B24 L717(`!NeedsReJudgement`) → refused; `judge` B3 L1046 → `alertRefused`(L1047) 후 반환. 재판정은 `RecoverySelectorRevision` 이 올랐을 때 한 번(B26 L721 쪽) 또는 운영자 해제(a079)뿐.
- 두 저장 측 모두 선택 전에 `ValidateRecoveryDerivation`(정확한 평가 입력 재평가 + DeepEqual)을 통과함: 저장 line = `decodeStoredSnapshot` → `validate`(L179-183), 재계산 line = `validateJudgementSnapshot` → `validate`. 즉 판정 tx 자리에서 B8 이 거부하는 쌍은 **둘 다 평가기 출력이 맞는 쌍** — 다음 라인 차이는 입력 이동에서만 나옴(확인함 — 코드 경로; 위조 snapshot 은 B8 전에 derivation 에서 걸림).

## 3. 엔진 · 저널 수준 실측 (확인함)

하네스: `experiments/engine_zz_a220_probe_test.go.txt`(a218 시험의 `a218Harness` · `a218Cycle` · `h.entry` · `a094RecordSell` 재사용 — 실제 저널 · Guardian, 가짜 시세 · 전송). 원문: `experiments/probe-current-HEAD.txt`.

재현:
```bash
cp openspec/changes/a220-ratchet-one-r-crossing-keeps-judging/analysis/experiments/engine_zz_a220_probe_test.go.txt internal/app/engine/zz_a220_probe_test.go
rtk proxy go test ./internal/app/engine -run TestA220Probe -count=1 -v
rm internal/app/engine/zz_a220_probe_test.go
```

| 경우 | 가격열 | 결과(현재 HEAD) |
|---|---|---|
| E1 N2 OFF | 71700 · 71800 · 72100 · 69000 · 67000 | 3 주기: 격리 v1 `ambiguous_recovery` · selector_rev 2 · evidence 「equal policy stage has different derived next lines」, 알림 `exit.snapshot_quarantined` 1, 주문 0(부분익절 4 주 안 나감), 상태는 2 주기 값 그대로(hw 71800). 4 주기(69000 < 보호선 70351.4): 발의 0 · 주문 0 · `exit.judgement_refused` 알림 1. 5 주기(67000 < 초기 손절): 발의 0 · 주문 0 |
| E1b N2 ON(a218 토글) | 같음 | E1 과 같음(기존 a218 시험 10b 의 `OFF quarantined=true` 로그도 같음 — `experiments/existing-a218-10b.txt`) |
| E2 N2b OFF | 71700 · 71800 · [수동 매도 2] · 71850 · 69000 · 67000 | taken 0.2 → 3 주기 격리, 이후 발의 0 |
| E3 N2c OFF | 71200 · [수동 매도 3, 10 → 7 주] · 71240 · 67500 | 2 주기 격리(HALF_RISK), 67500 < 보호선 69000 에서 발의 0 |
| E3b 대조 | 71200 · [수동 매도 2, 10 → 8 주] · 71240 · 67500 | 격리 없음, 67500 에서 손절 8 주 무장 |
| C1 대조 | 71700 · 71800 · 71900 · 69000 | 격리 없음, 69000 에서 손절 10 주 무장 |
| C2 대조 | 71200(HALF_RISK) · 72100 | 단계가 같은 주기에 바뀜 → 격리 없음, 부분익절 4 주 |
| C3 대조 | 71700 · 71800 · 73000(BE → PARTIAL_LOCK) | 격리 없음, 부분익절 4 주 |
| C4 대조 | 72100(첫 관측, 저장 line 없음) | 격리 없음, 부분익절 4 주 |
| C5 대조 | 71200 · 72500(PL) · 74200(PROFIT_LOCK) | 격리 없음 |
| C6 대조 | 72100 · 69000 · 67000 | 격리 없음. 부분익절 대기 중 돌파 주기(69000)는 발의 0 · 대기 해제, 다음 주기(67000) 손절 — **현재 코드에도 있는 한 주기 지연**(하네스의 취소 정리 경로, 원인 미조사) |
| L1 대조 LADDER HYBRID_50 | 70500 → 75000 8 주기 | rung 0 → 3 승격 중 격리 없음 |

격리는 스스로 풀리지 않음: 현재 선택기 판(2)이 쓴 행은 `NeedsReJudgement` 가 거짓이라(L784-786 `SelectorRevision < RecoverySelectorRevision`) 운영자 해제나 선택기 판 올림 전까지 판정 정지 — 확인함(코드 · E1 4-5 주기 실측).

## 4. 범위 — 순수 함수 전수 (확인함)

하네스: `experiments/exitpolicy_zz_a220_sweep_test.go.txt`, 원문 `experiments/sweep-current-HEAD.txt`. 엔진과 같은 순서(첫 판정: 고점 = 진입 · 보호선 = 초기 손절 · NONE → 저장 → 그 출력이 다음 입력, 저장 line 에 발의가 있으면 다음 입력에 대기 발의)로 p1 · p2 ∈ 95.00…125.00(0.5 간격) × taken {0→0, 0→0.2, 0.4→0.4} × 본전 {100.5 고정, 100.5 → 100.7} = 22,326 쌍.

재현:
```bash
cp …/experiments/exitpolicy_zz_a220_sweep_test.go.txt internal/exitpolicy/zz_a220_sweep_test.go
rtk proxy go test ./internal/exitpolicy -run TestA220Sweep -count=1 -v
rm internal/exitpolicy/zz_a220_sweep_test.go
```

현재 선택기 거부(전부 B8):

| 개수 | 단계 | taken | 본전 | 다음 라인 저장 → 재계산 | 이름 |
|---|---|---|---|---|---|
| 16 | BE → BE | 0 → 0 | 고정 | 110/100.5 → 112/103 | N2(1.0R 통과) |
| 136 | BE → BE | 0 → 0.2 | 고정 | 110/100.5 → 112/103 | N2b(taken 이동) |
| 16 + 136 | BE → BE | 위 둘 | 상승 | 110/100.5 → 112/103 | N2 · N2b + 본전 이동 |
| 120 | BE → BE | 0 → 0 | 상승 | 110/100.5 → 110/100.7 | 본전(=보호선) 상승, 같은 목표 |
| 208 × 3 | HR → HR | 셋 다 | 상승 | 108/100.5 → 108/100.7 | N2c(본전 이동) |

- 거부 0: NONE · PARTIAL_LOCK · PROFIT_LOCK 의 같은 단계 쌍, 단계가 바뀐 쌍 전부(BE → PL 여러 단계 건너뜀, HR → BE, PL → PROFIT_LOCK 등) — 확인함.
- 「PartialLock → 다음」: PL 의 다음 후보 ProfitLock 은 목표 · 보호선이 고정이라 같은 단계 안에서 안 움직임(AST B10), 넘으면 단계가 바뀜 → 거부 0(전수 · 엔진 C5).
- LADDER: §2 서명 근거 + 엔진 L1. 순수 함수 전수는 래더에 대해 돌리지 않음(돌리지 않은 것).
- 본전이 실제로 움직이는 경로(§5): 수량 변화(수동 매도 · 추가 매수 — 추가 매수는 추정, 미실측)가 부동소수 끝자리를 바꿈. 이번 전수의 100.5 → 100.7 은 그 이동을 크게 잡은 합성값.
- a150 admitted floor 가 BE 단계 보호선을 올리면 `floorExpectedState` 가 있어 격리가 아니라 관측 충돌(B38)로 커밋 없음이 반복될 수 있음 — 추정(시험 미실행, a150 admitted stop 이 본전보다 높은 경우만).

## 5. 본전 매도가의 수량 의존 (확인함)

`costs.Model.BreakEvenSellPriceWithFloor`(costs.go L552-586)는 float64 산식이고 `breakEven`(exitloop.go L1090-1100)은 **현재 수량**으로 계산. 탐침 `experiments/costs_zz_a220_be_test.go.txt`, 원문 `experiments/be-by-quantity.txt`:
진입 70000 KR — 수량 1·2·3·5·6·8·10·13 → `70351.40562248995`, 수량 7·100 → `70351.40562248997`. 값 차이는 2e-11 이지만 snapshot 은 문자열 비교라 B8 이 다르다고 봄.

## 6. 수리 후보 비교

전수 실측(§4 같은 22,326 쌍, 후보는 시험 파일 안 사본) + 엔진 실측(후보 B · D · D2 를 **스크래치 소스 사본**에 적용 — `git archive HEAD go.mod go.sum internal cmd` 를 scratchpad 에 풀어 고침, worktree 생산 코드는 안 건드림. diff: `experiments/candidateB.diff` · `candidateD.diff` · `candidateD2.diff`, 원문 `experiments/probe-candidate{B,D,D2}.txt`).

| 후보 | 바뀌는 함수 | 전수 거부(1,048 중 남음) | 엔진 N2 / N2b / N2c | 손절 약화 · 지연 경로 | 진짜 identity 충돌 놓침(fail-open) | 토글 OFF 동작 변화 | a218 ON 영향 |
|---|---|---|---|---|---|---|---|
| A: B8 자리에서 「NextTarget 앞으로 + 보호선 · 고점 ≥」 만 재계산 채택 | `SelectRecoverySnapshot` | 744(N2 · N2b 304 만 해소) | 해소 / 해소 / **남음** | 없음 — 고르는 line 은 보호선 · 고점이 저장 이상인 재계산 line(추정, 전수 · 엔진에서 보호선 하락 0) | 위치 · 세대 · 정책 · 진입가 · 초기 손절 변이 5종 모두 여전히 거부(확인함) | 예(결함 수리 — 격리 → 판정) | 없음(같은 목표 · 다른 보호선은 계속 B8 → a218 D3 (b) 그대로) |
| B: `compareRecoveryStage` 에 같은 래칫 단계 안 NextTarget 하위 단계(빈 값 = +∞) | `compareRecoveryStage` | 744(A 와 같은 304) | 해소 / 해소 / **남음** | 없음(A 와 같음) | 5종 거부 유지 + 「목표 후퇴」 「고점 하락」 「보호선 하락」 변이는 ambiguous 거부(확인함) | 예 | 없음 |
| C: Manager 문구 그대로 — 「NextTarget 만 다르고 나머지 같으면 허용」 | `SelectRecoverySnapshot` | **1,048(하나도 못 고침)** | 남음 | — | — | 없음 | 없음 |
| D: B + 같은 NextTarget 에서 NextProtection 만 다른 래칫 쌍(RatchetLevel ≠ NONE; 래더는 늘 NONE)은 B8 로 거부하지 않고 보호선 · 고점 단조로 고름 | `compareRecoveryStage`, `SelectRecoverySnapshot`(B8 조건) | **0** | 해소 / 해소 / 해소 | 없음(A 와 같음). 단 a218 ON 에서 BE 단계 하한이 커밋되기 시작 — 보호선을 올리는 쪽 | 5종 거부 유지, 후퇴 · 하락 변이 ambiguous 거부. 「NextProtection 만 다름」 위조는 받아들임 — 생산 자리는 그 전에 derivation 재평가가 막음(§2 마지막 항목, 코드 경로 확인 · 위조 시험은 미실행) | 예 | **있음**: `trailingFloorMustYield` (b) 가 BE 단계 하한을 더는 빼지 않음 → a218 시험 10 의 기대(본전 유지)가 바뀜. a150 admitted floor(BE)도 관측 충돌 → 커밋으로 바뀜(추정) |
| **D2(추천)**: B + HALF_RISK 의 같은 NextTarget · 다른 NextProtection 만 보호선 · 고점 단조로 고름 | `compareRecoveryStage`, `SelectRecoverySnapshot`(B8 조건) | 120(BE 의 같은 목표 · 본전/보호선 상승만 남음) | 해소 / 해소 / 해소 | 없음(A 와 같음) | 5종 거부 유지, 후퇴 · 하락 변이 ambiguous, 「NextProtection 만 다름」 위조도 BE 에서는 B8 거부(HALF_RISK 에서만 받아들임 — 생산 자리는 derivation 재평가가 먼저 막음) | 예 | 없음(a218 · a219 엔진 시험 통과, §7) |
| E: 래칫이면 B8 을 아예 건너뜀 | `SelectRecoverySnapshot` | 0 | 해소 ×3 | D 와 같음 | 「목표 후퇴」 위조도 재계산으로 받아들임 — D 보다 넓음 | 예 | D 와 같음 |
| F: 결함 쪽이 아니라 `nextRatchetLine` 이 taken 0 이면 1.0R 넘어도 Partial 을 계속 다음 라인으로 | `nextRatchetLine` | 추정: 통과 주기는 풀리나 부분익절 **체결 뒤**(taken 0 → >0) 같은 단계 BE 에서 Partial → PartialLock 으로 바뀌어 같은 B8 — 결함을 체결 시점으로 옮길 뿐 | — | — | — | 예 + 다음 라인 표시값 변화 | — |

공통 필수(모든 후보):
- `RecoverySelectorRevision` 2 → 3(recovery.go L37-41 의 규칙: 선택기가 받아들이는 쌍이 바뀌면 올림). 그래야 이미 N2 로 격리된 행이 한 번 재판정됨. 부작용: 다른 사유의 기존 `ambiguous_recovery` 격리 행도 한 번씩 재판정됨(문서상 안전 — 같은 답이면 다시 격리). 운영 저널의 기존 격리 행 수는 보지 않음(사람이 확인).
- 되돌림 위험(추정): 수리 판이 쓴 N2 통과 주기의 exit_events 를 옛 이미지(판 2)가 읽으면 `validateExitEventArmSuppression` 이 거부 → 콘솔 계좌 이력에서 그 이벤트만 `invalid_event_evidence` 로 보임(account_views.go L348-351 이 건너뜀 처리, 판정 경로 무관).
- 깨지는 기존 시험(후보 B · D · D2 를 스크래치 사본에서 실측): §7 표.

### 추천: D2

1. 실측된 격리 모양 셋(N2 · N2b · N2c)이 모두 같은 원인(B8 의 「같은 단계 = 같은 다음 라인」 이 래칫에선 거짓)에서 나오고, A · B 는 N2c(HALF_RISK 수동 매도 10 → 7, 엔진 E3 에서 격리 = 손절 판정 정지 확인)를 남김 — 「첫 실패는 수리 범위가 아니다」.
2. D(BE 의 같은 목표 · 다른 보호선까지 허용)는 전수 거부를 0 으로 만들지만 a218 · a219 토글 ON 동작을 바꿈(BE 단계 하한이 커밋되기 시작 — `TestA218RatchetBreakevenStageCommitsWithoutTheFloor` · `TestA218RatchetPartialCrossingMatchesOff` · `TestA219USRatchetBreakevenStageCommitsWithoutTheFloor` 실패, §7). 그 구간은 a218 사용자 결정 ① 과 D3 (b) 가 B8 거부에 기대어 정한 동작이라 이번 결함 수리에 섞지 않는 것이 맞음. D2 는 그 셋을 그대로 통과시킴.
3. 생산 호출 자리에서 B8 의 위조 탐지 몫은 `ValidateRecoveryDerivation`(양쪽 재평가 · DeepEqual)이 이미 함 — HALF_RISK 의 다음 보호선 차이만 푸는 것은 탐지력을 잃지 않음(코드 경로 확인, 위조 주입 시험은 RED 단계에서 필요).
4. 목표 후퇴 · 고점 하락 · 보호선 하락은 ambiguous 로 거부(E 보다 좁음), 래더(RatchetLevel NONE · rung 비교)는 B8 · 순위 모두 그대로.
5. 남는 위험(D2): BREAKEVEN 단계에서 taken 변화 없이 본전 · 보호선만 오르는 쌍(전수 120). 생기는 경로 후보: 추가 매수로 본전 문자열 상승(추정, 미실측), a150 admitted floor 상향(격리가 아니라 관측 충돌 — 추정). 수동 매도는 taken 이 같이 움직여 NextTarget 이 바뀌므로 D2 가 처리함(엔진 E2 확인).

차선: B(N2 · N2b 만). N2c 는 별도 change — 본전을 결정적 십진 반올림으로 계산하는 근본 수리는 모든 포지션의 snapshot digest 를 바꿈(추정).

### 필요한 시험(RED 먼저)

1. 엔진 RED: E1 경로 → 격리 0 · 3 주기 부분익절 4 주 무장 · 이후 돌파 주기에 손절 무장(현재 하네스에선 C6 의 한 주기 지연이 끼어듦 — 대조로 같이 고정).
2. 엔진 RED: E2(수동 매도 BE) · E3(수동 매도 HALF_RISK 10 → 7) → 격리 0 · 손절 무장.
3. 재판정: 판 2 로 쓴 N2 격리 행 → 판 3 엔진이 한 번 재판정 → 격리 해제 · 판정 재개(a084 시험 모양), 그 주기 관측가가 보호선 아래면 손절 무장.
4. 순수: 같은 래칫 단계 NextTarget 앞/뒤/빈 값, NextProtection 만 다름(래칫 허용 · 래더 거부), identity 5축 거부 유지.
5. 위조: derivation 이 안 맞는 저장 line 이 선택 전에 거부되는지(B8 완화의 전제 고정).
6. `TestRecoveryRefusesCrossedAxesAndPolicyDrift` 의 sameStage 단언(래칫 BREAKEVEN · NextTarget 999 로 위조한 앞선 목표를 거부하라는 것 — 이 결함의 규칙 자체)을 재정의: 앞선 목표는 받아들이고 후퇴 목표 · HALF_RISK 외 같은 목표 다른 보호선은 거부. a218 시험 10b 는 D2 에서 ON = OFF 이고 둘 다 격리 없음(로그만 바뀜).
7. 변이: B8 조건 · 하위 단계 비교 · 판 상수.

## 7. 후보 적용 사본의 기존 시험 결과

스크래치 사본에서 실측(확인함). 원문: `experiments/regress-candidate{B,D,D2}.txt`(exitpolicy 전체 + engine `-run 'A218|A078|A084|A074|A079|A150|Quarantin|Recovery|Ratchet'`, D2 는 `A219` 추가) · `experiments/journal-candidate{B,D}.txt`(journal 전체, `-timeout 45m` — 첫 판 `regress-*` 의 journal 은 기본 10 분 시한에 걸려 중단됨).

| 패키지 · 시험 | B | D | D2 |
|---|---|---|---|
| exitpolicy `TestRecoveryRefusesCrossedAxesAndPolicyDrift`(L62 sameStage: 래칫 BE · 위조 NextTarget 999 를 거부하라) | FAIL | FAIL | FAIL |
| exitpolicy 나머지(a078 `TestEqualStageWithDifferentDerivedLinesIsStillRefused` 포함) | ok | ok | ok |
| journal 전체 | `TestA087ExitSlippageQuery…` 만 FAIL | 같음 | 미실행 |
| engine a218 `…RatchetBreakevenStageCommitsWithoutTheFloor` · `…RatchetPartialCrossingMatchesOff` | ok | FAIL(ON 에서 BE 하한 70364 커밋) | ok |
| engine a219 `TestA219USRatchetBreakevenStageCommitsWithoutTheFloor` | 미실행(-run 에 A219 없음) | FAIL | ok |
| engine 나머지 선택 시험 | ok | ok | ok |
| 탐침 `TestA220Probe`(결함 단언이라 FAIL = 결함 사라짐) | E1 · E1b · E2 격리 없음, **E3 격리 남음** | 전부 격리 없음 | 전부 격리 없음 |

- `TestA087ExitSlippageQueryBindsTheDecisionPriceToItsOwnFill` 실패는 사본에 `openspec/` 를 안 풀어서 생긴 환경 결과(시험이 `openspec/changes/…a087…/exit_slippage.sql` 을 읽음 — 메시지 「found [], want exactly one」). 후보와 무관(추정 아님 — 시험 L18 경로 확인).
- 수리 뒤 E1 경로(B · D · D2 같음): 3 주기 부분익절 4 주 무장, 4 주기(69000) 발의 0 · 대기 해제, 5 주기(67000) 손절 10 주. 4 주기의 한 주기 지연은 현재 코드 대조 C6 에서도 같음(수리 무관, 원인 미조사).
- 엔진 전체 · 다른 패키지는 사본에서 안 돌림.


## 8. 사람이 정할 것

1. 토글 OFF 동작을 바꾸는 High-risk 수리(격리 → 판정 계속, 그 주기 부분익절 무장)를 승인하는가 — 안전 불변식 3(토글 OFF = upstream 동작)과의 관계: 이 경로는 토글로 가려지지 않는 결함 수리임.
2. D2(N2c 포함, a218 ON 무변화)냐 B(N2 · N2b 만)냐 D(전부, a218 ON 의 BE 구간 하한이 커밋되기 시작 — a218 결정 ① 재결정 필요)냐.
3. `RecoverySelectorRevision` 3 으로 올리면 운영 저널의 기존 `ambiguous_recovery` 격리 행이 한 번씩 재판정됨 — 배포 전 그 행 수를 읽기 전용으로 확인할지.

운영 노출(Manager 2026-12-04 읽기 전용 측정 인용, 이 문서는 운영 저널을 읽지 않음): RATCHET exit_states 0 건, 열린 포지션 전부 LADDER(HYBRID_50) → 지금 노출 0. RATCHET 은 공통 정책이 비었을 때 기본이라 새 포지션이 생기면 노출.

## 9. 돌리지 않은 것 · not-applicable

- 전체 시험 · `make gate` · `make sdd-check` · 변이 시험: 안 돌림(증거 단계, 전체 시험 요청 없음).
- `make sdd-sync`: 안 돌림 — 이 단계는 생산 코드 편집이 없고 CodeGraph 질의는 HEAD 가 같은 primary 색인으로 함. 구현 단계에서 worktree 색인이 필요함.
- CodeGraphContext: `not-applicable: CGC 미가동(2026-12-02)`.
- FLM 번들(function-logic-map.md · branch-test-map.md): 이 단계는 AST 산출물(`ast-evidence/*.ast.json`)과 색인만 만듦. 편집 대상(`compareRecoveryStage` · `SelectRecoverySnapshot`)의 번들은 구현 전 `scaffold_analysis.py` 로 만들어야 함.
- D2 사본의 journal 전체 시험, 래더 순수 함수 전수, 추가 매수(scale-in)로 인한 본전 이동의 엔진 실측, a150 admitted floor × BE 단계 실측, 위조 snapshot 주입 시험, 되돌림(옛 이미지) 이벤트 읽기 실측: 안 함.
- 후보 D · B 의 a218 ON 경로 세부(시험 10 이 어떻게 바뀌는지)는 §7 원문의 실패 목록으로만 봄.
