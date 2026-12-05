# a223 변이 원장 (tasks 4.1, 2026-12-04)

- 실행: `analysis/harness/mutation_ledger.py`(a220 하네스를 옮겨 대상 · 선택 시험 · 변이만 바꿈). 사본은 `git archive 2b6779966`(3.3 커밋)의
  go.mod · go.sum · internal · cmd 를 worktree 밖 scratchpad `a223-mut-<pid>/` 에 풀어 만듦. 변이마다 대상 파일을 원본 바이트로 되돌리고(sha 확인)
  정확히 1 회 일치하는 치환 하나를 적용, 한 번에 한 판(순차). 실제 worktree 의 `exitloop.go` · `costs.go` sha 는 시작 · 끝 같음(`mutation/ledger.log`).
- 선택 시험(`-tags tossos_testseams`, 패키지 `./internal/costs/` · `./internal/app/engine/`):
  `^(TestA223|TestA220ScaleInBreakEvenDigitsKeepJudging|TestA218OffJudgementsMatchTheHeadGolden|TestA218AnUnpricedBreakEvenIsRefusedAsBefore|TestA219GivebackComputesEachUSBreakEvenOnly)`.
- **무변이 대조군: GREEN**(costs ok · engine ok) — 그 뒤에만 변이를 돌림.
- 원문: `mutation/ledger.json`(실패 시험 · 실패 줄) · `mutation/ledger.log`.
- M6(4.3 추가)은 같은 하네스에 대상 `recovery.go` 를 더해 따로 돌림: 사본 = 4.3 편집 작업 트리의 `git stash create` 스냅숏 `edba071aa`(커밋 전, 참조 없는 객체), 무변이 대조군 GREEN 뒤 M6 하나. 실제 worktree 의 `exitloop.go` · `costs.go` · `recovery.go` sha 시작 · 끝 같음. 원문 `mutation/ledger-m6.json` · `.log`.

| ID | 변이 | 판정 | 잡은 시험 |
|---|---|---|---|
| M1 | `breakEven` 마지막 return 의 수량 인자를 다시 현재 수량으로(옛 정의) | **CAUGHT** | `TestA223BreakEvenIsTheOneShareBreakEvenAtEveryQuantity`(3) · `TestA223ScaleInKeepsTheBreakEvenAndTheStop`(1) · `TestA223ManualSellKeepsTheBreakEvenAndTheStop`(1b) · `TestA223USScaleInKeepsTheBreakEvenAndTheStop`(2) · `TestA220ScaleInBreakEvenDigitsKeepJudging`(4) · `TestA223EngineBreakEvenEqualsTheNetRRBreakEven`(6) · `TestA223OldBuildPerQuantityBreakEvenQuarantinesLoudlyAtDeploy`(7) — design 요구(1 · 1b · 3 · 4) 전부 포함 |
| M2 | 수량 공백 · 0 거절(B2) 삭제 | **CAUGHT** | `TestA223BreakEvenStillRefusesAPositionWithoutQuantity`(5, 내부 직접 호출) · `TestA219GivebackComputesEachUSBreakEvenOnly`(기존 태그 시험 — US 수량 0 포지션 눌림 기록) |
| M3 | `"1"` → `"3"` | **CAUGHT** | `TestA223BreakEvenIsTheOneShareBreakEvenAtEveryQuantity`(3 — KR 1800 × 1 에서 BE(3) ≠ BE(1)) · `TestA223EngineBreakEvenEqualsTheNetRRBreakEven` · `TestA223USScaleInKeepsTheBreakEvenAndTheStop`(US 123.45 에서 BE(3) ≠ BE(1)) |
| M4 | costs `EstimateTradeCost` 에 최소 수수료 1(그 통화 단위): `commission := math.Max(value*commissionRate, 1)` | **CAUGHT** | `TestA223BreakEvenIsQuantityFreeBecauseExitloopBreakEvenPricesOneShare`(8 — US 0.5123 × 2 상대 차 0.33) · `TestA219GivebackComputesEachUSBreakEvenOnly`(US 본전 리터럴 대조) |
| M5 | (구현자 추가) `breakEven` B1(시장 해석 실패 반환) 삭제: `market, _ := clock.ParseMarket(…)` | **SURVIVED — 동등 변이** | 없음. 근거(scratch 탐침 실측): `ParseMarket` 은 실패 시 `""` 를 돌려주고 `costs.BreakEvenSellPrice(…, "", …)` 는 `costs: unknown market: market "" has no rates` 오류 — 변이 뒤에도 같은 입력에서 오류가 나 judge B6 거절 · giveback continue 로 같은 판정. 차이는 오류 문구뿐. 유효 시장(`kr`·`us`·대문자)은 두 판 모두 같은 값. 이 change 는 B1 을 편집하지 않음(BTM: B1 을 탄 시험 0 — 편집 전부터) |
| M6 | (4.3 구현 리뷰 P3-1) `internal/exitpolicy/recovery.go` a220 D2 끔: `halfRiskBreakEvenOnly := false && saved.ActiveRung …` | **CAUGHT** | `TestA223OldBuildHalfRiskRowIsRecomputedAtDeploy`(7b) 단독 — 실패 지점 `a223_break_even_quantity_test.go:370` 「toggle=false deploy cycle: quarantine active=true」(옛 BE(5) HALF_RISK 행이 배포 주기에 격리됨). 다른 선택 시험은 이 변이에 GREEN — 리뷰 실측(N2c 가 더는 D2 에 안 닿음)과 같음 |

- `recordGivebackMarks` 는 주석 한 줄만 바뀌어 실행문 변이 대상이 없음(not-applicable: 실행 바이트 무변경).
- 변이 원장 · 다중 리뷰 의무 판정: High-risk(손절 판정 경로 본전) — 비례 원칙상 의무 대상.
