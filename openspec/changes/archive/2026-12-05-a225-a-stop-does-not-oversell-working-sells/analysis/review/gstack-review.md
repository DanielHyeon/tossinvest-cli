# a225 gstack review (읽기 전용, HEAD 887b3c03b, base 1f1a82fa0)

## 1. 판정

- BLOCKER 0 · P1 0 · P2 0 · P3 4 (모두 관측 · 문서 · 시험 공백, 돈 경로 회귀 없음)
- 머지 가능: 예. P3 는 머지를 막지 않음 — 처분(수리 또는 issues 기록)은 Manager 결정.
- Pre-Landing Review: 4 issues (0 critical, 4 informational). 완료 범위 제한은 4 절 참고.

## 2. 발견

### P3-A 쓰이지 않은 만료 줄은 래치가 소비 전까지 안 풀려 두 번째부터 안 찍힘 — 운영 집계(issues #13)가 과소 집계됨 (신뢰도 9, 재현)

- 자리: `internal/app/engine/a225_sellable_cap.go` runSellableStage 머리 루프
  `o.sellableWarn(sellableStageExpired, mem.item, "the sellable quantity read for this stop expired unused ...")`.
  `expired` 래치를 푸는 곳은 capAtSellable 의 기억 있음 갈래(`o.sellableUnlatch(sellableStageExpired, id)`) 하나뿐임. 기억 없는 submit 은 `cap` 래치만 풀고, 판독 성공은 `read_failed` 래치만 풂.
- 실패 시나리오: c1 손절 거절 → 판독 1 → c2 시세 회복(제출 없음) → 만료 줄 1 → c3 다시 이탈 · 전량 거절 → 판독 2(간격 11 s) → c4 제출 없음 → 만료 줄이 **안 찍힘**.
  `docs/operations.md` 표는 「운영에서 이 줄의 빈도로 10 초 창을 재평가한다」, design D3 은 「효과를 운영에서 셀 수 있게 한다」 라고 함 — 실제로는 포지션별 「소비 사이 첫 만료」 횟수만 나옴.
  (10 초 초과 갈래는 capAtSellable 이 warn 직전에 풀어서 매번 찍힘 — 미사용 갈래만 과소.)
- 근거: 사본(`git archive 887b3c03b`) 탐침 `/tmp/claude-1000/-mnt-D-Axipient-workspace-TossOS/301659bc-5238-4fe8-bdaf-873fdfb91f01/scratchpad/a225-gs-copy-696343/internal/app/engine/zz_gs_probe_test.go`
  ```
  zz_gs_probe_test.go:17: reads=2 expired lines=1
  zz_gs_probe_test.go:22: expired lines = 1, want 2 (one per unused memory)
  --- FAIL: TestGSProbeUnusedExpiryCountsEveryOccurrence (0.29s)
  ```
  (로그 `/tmp/claude-1000/-mnt-D-Axipient-workspace-TossOS/301659bc-5238-4fe8-bdaf-873fdfb91f01/scratchpad/a225-gs-probe.txt`)
- 수리 제안 한 줄: 판독 성공(기억 새로 씀) 자리에서 `o.sellableUnlatch(sellableStageExpired, item.positionID)` 도 부르거나, 만료 줄은 래치 없이 `sellableLog` 로 씀(판독은 이미 10 초에 한 번이라 유계). 또는 문서를 「연속 구간 수」 로 정정.

### P3-B design D7 문구가 r1 P3-2 수리 전 그대로 (신뢰도 9)

- 자리: `openspec/changes/a225-a-stop-does-not-oversell-working-sells/design.md:52-53`
  「원장 밖 매도(앱 주문 등)가 매도가능을 묶어 손절을 N 주만 냈다(판정 M 주) — 남은 몫은 그 주문이 덮는다」.
  코드(`a225_sellable_cap.go` capAtSellable)와 `docs/operations.md` 는 「… 원장 밖 매도(앱 주문 등) · 원장 매도 · 원장/브로커 보유 표류일 수 있음, 남은 몫은 덮는 주문이 없으면 다음 판정 전까지 보호되지 않음」.
- 영향: 정본 문서 · 코드 불일치(판정 무변). 수리 제안: D7 문구를 코드 문구로 맞추거나 「r1 P3-2 로 정정」 주석.

### P3-C 「남은 몫은 상한 주문 종결 뒤 다음 판정이 다시 손절로 낸다」 를 재는 시험 없음 (신뢰도 8, 적대 리뷰 에이전트)

- 자리: `internal/app/engine/a225_sellable_cap_test.go` 통합 시험 전부가 c2(상한 x6 접수)에서 멈춤. 공시 문장(design 남는 위험 · `docs/operations.md`)이 시험 없이 서 있음.
- 동작은 맞음: 사본 탐침 `zz_adv_remainder_test.go` — c1 x10 거절 → c2 x6 접수 → 6 주 종결 체결 → c3 `005930 sell x4`, 원장 qty 4 · 무장. PASS.
- 위험: 레벨 소비 규칙이 바뀌면 남은 몫이 손절되지 않는 회귀를 못 잡음. 수리 제안: 그 탐침을 a225 시험으로 커밋.

### P3-D `TestA225RefusalsOutsideTheOpenConditionReadNothing` 은 제출 · 거절 발생을 단언하지 않음 (신뢰도 7, 적대 리뷰 에이전트)

- 자리: `internal/app/engine/a225_sellable_cap_test.go:452-453` — `f.cycle(...)` 반환값을 버리고 `len(reader.calls) != 0` 만 봄. 하네스가 바뀌어 손절이 안 나가면 「판독 0」 이 공허하게 참.
- 지금은 공허하지 않음(탐침 `zz_adv_outside_test.go`: 네 갈래 모두 c1 `sell x10`). 수리 제안: c1 에 `a225Want(... "sell x10")` 한 줄.

## 3. r1 수리 확인

| r1 | 판정 | 근거 |
|---|---|---|
| P1-1 submit 안 동기 로그 | **닫힘** | capAtSellable 의 `sellableWarn` → `sellableLog` 는 `o.sellableLines = append(...)` 만. 쓰기는 `runSellableStage` 의 `defer o.flushSellableLines()` → 줄마다 `writeSellableLine`(`defer func() { _ = recover() }()`). submit 을 부르는 곳은 `record`(exitloop.go:1554) 하나, record 는 ObserveOnce 본문(judge · a221 judgeAfterClear)에서만 → 그 주기 끝 defer(endExitOrderCycle → runSellableStage)가 반드시 비움. runSellableStage 는 로거 조기 반환 앞이라 매 주기 돎(SLO 양보 · workingSet 실패 주기 포함). 대기열 누수 · 다음 주기로 밀림 없음. 시험 `TestA225TheSubmitPathLinesAreWrittenAfterThePlace`(줄 쓸 때 places=1) · `TestA225APanickingSinkDoesNotStopTheStop` PASS. |
| P2-1 recover 처리기 재패닉 | **닫힘** | 처리기는 `o.sellableLog(...)`(append) 만. defer 순서: recover(나중 등록) → flush(먼저 등록) LIFO — 패닉 줄도 flush 됨. `TestA225APanickingSinkStaysInsideTheStage` PASS. ObserveOnce 자체 패닉을 이 recover 가 삼키지 않음(적대 에이전트 Go 실측 — 바깥으로 전파). |
| P3-2 문구 | 코드 · operations.md **닫힘**, design D7 은 낡음(P3-B) | |
| P3-1 a197 판독 굶김 | 공시 확인 | `docs/operations.md` 남는 위험 · issues #15 |
| P3-3 · P3-4 | issues 확인 | issues #16 · #17 |

새로 연 결함: 위 P3-A(래치 · 만료 집계) 외 없음 — 수리 자체(대기열 · flush)는 이것과 무관, 래치 규칙은 r1 전부터 있던 것.

## 돈 경로 점검(불변식 4 · 6)

- 수량: capAtSellable 은 기억이 `1 ≤ floor` 정수이고 `CompareDecimal(mem, qty) < 0` 일 때만 교체 → 결과 ∈ [1, 판정). NaN · +Inf · 0 · 음수 · <1 은 기억 안 함. 판정 수량은 정수(`ProjectWholeShares`, design :18)라 소수 판정에서 엉뚱한 상한 없음.
- 확정 하한: `applyFloor` 의 새 `applies` 는 "0" 을 돌려주는 모든 갈래에서 참 → RECONCILE 0 주 경로 · 하한 경보 무변.
- 지연: submit 안 a225 는 메모리 · 대기열 조작만(브로커 0). 주기 끝 판독 ≤ 1.5 s(+ 토큰 획득, 공시). 재시도 잠도 같은 ctx(`sleepWithin`).
- 다른 청산: 익절은 기억만 소비 · 상한 없음(`TestA225ATakeProfitConsumesTheMemoryButIsNotCapped`). 사다리는 isProtective 로 같은 규칙. 수동 flatten-all 은 submit 을 안 지남.
- 동시성: sellable* 상태는 ObserveOnce goroutine 만 만짐(submit 호출자 1, ObserveOnce 는 Run · tracer 순차).

## 4. 돌린 명령 · rc · 안 본 것

- `go test ./internal/app/engine/ -run '^TestA225' -count=1 -v` → rc 0, `ok … 15.126s` (로그 `…/scratchpad/a225-gs-test-untagged.txt`)
- `go test -tags tossos_testseams ./internal/app/engine/ -run '^TestA225' -count=1 -v` → rc 0, `ok … 15.079s` (`…/a225-gs-test-tagged.txt`)
- `go test ./internal/execgw/ ./internal/reconcile/ -run 'TestA225' -count=1 -v` → rc 0, 둘 다 ok
- `go test ./internal/app/engine/ -run '^(TestA129|TestA197|TestA221|TestA091|TestA090)' -count=1` → rc 0, `ok … 71.263s`
- `go vet ./internal/app/engine/` → rc 0
- 사본 탐침 `GOFLAGS=-trimpath go test ./internal/app/engine/ -run '^TestGSProbe' -count=1 -v` → rc 1(P3-A 재현, 의도된 실패)
- 적대 에이전트(별도 Agent, 「Think like an attacker and a chaos engineer」): `-run '^TestA225'` ok 16.0 s, 사본 탐침 둘 PASS.
- 안 본 것: 전체 `go test ./...` · `make gate` · `make lint` · `-race`(r1 이 사본에서 돌림 — 이번엔 안 돌림) · 변이 원장 재실행 · gstack Review Army 전문가 배치 · Step 4.7 탐색 QA(브라우저 · 실브로커 대상 없음) · gstack review-log/telemetry 기록 · Aside 웹 검색 · 엔진 길 치우기 취소 뒤 브로커 매도가능 반영 지연(측정 불가, 추정 신뢰도 3).
- Gate edits: 시험 파일 추가만(완화 · skip · 타임아웃 늘림 없음 — 사람이 읽은 범위), gstack-gate-diff 도구는 안 돌림 → UNAVAILABLE(미실행).

## 상태

`git -C /home/daniel/tossos-work/a225 status --short` → 빈 출력, HEAD `887b3c03b`. worktree 편집 · 커밋 · push · 체크아웃 0. 탐침은 사본(`…/scratchpad/a225-gs-copy-696343`)에만.
