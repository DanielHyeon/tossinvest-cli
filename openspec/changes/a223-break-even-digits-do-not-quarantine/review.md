# a223 review

## Proposal-freeze 적대 리뷰 r1 (2026-12-04) — BLOCKER 0 · P1 0 · P2 4 · P3 4

| ID | 요지 | 처분 |
|---|---|---|
| P2-1 | M3 `"2"` 는 IEEE 비트 동치(pow2Diff 0) — 잡을 수 없는 변이 | 수용. M3 = `"3"`, 시험 3 표본에 q=3 차이 KR 진입가 포함(design 변이 원장 · 시험 3) |
| P2-2 | 수량 공백 · 0 거절은 `workingSet` L636 이 먼저 걸러 생산 경로에서 닿지 않음 | 수용 (a): 가드 유지, 시험 5 는 `o.breakEven` 내부 직접 호출. spec 시나리오 2 를 「수량 감소」 시나리오로 교체, D1 원인 문장 정정 |
| P2-3 | KR 격자에서는 35 쌍 전부 「한 호가 늦은 손절」 — 불변식 6 관계 명시 필요 | **사용자 결정 「a223 1」(2026-12-04)**: 후보 c 유지. proposal Impact · design D5 에 근거(정확한 본전 · 엄격 `<` · 옛 값은 float 잡음) 기록, Pre-Edit 2.1 에 불변식 6 근거 문장 |
| P2-4 | 배포 · 롤백 순간 격리는 1회가 아니라 해제 전까지 손절 정지 | 수용. 「1회」 정정, 배포 · 롤백 전제 = 엔진 정지 뒤 · 기동 전 정지 저널 사본 Q2 = 0(절차 문장, 새 가드 아님). 시험 7 이 다음 주기 주문 0 도 고정 |
| P3-1 | 비용 비례 전제를 지키는 장치 없음 | 런타임 가드 없음(Manager). costs 비례 시험 하나(design D6 · 시험 8 · M4) |
| P3-2 | 주석 두 곳(exitloop L1083-1089, a218_giveback L98) | 수용. D1 에 명시, L98 이 함수 본문이면 FLM |
| P3-3 | 시험 보강: 수량 감소 · 시험 7 평가기 재봉인 · 시험 3 독립 기대값 | 수용(시험 1b · 7 · 3) |
| P3-4 | 운영 요율 override 는 생산 미배선 | 수용. Non-goals · 4.5 문장 정정 |
| 미확인 | US 0.0001 격자 · 1달러 미만 미측정, 후보 c 사본 엔진 시험 미실행 | 4.5 issues 로. 엔진 시험은 3.1 RED/3.3 에서 실행 |

리뷰 종료 시 worktree 미커밋 8줄은 병행 구현자(1.2 · 1.4)의 산출물이었고 `a748e8ef0` 으로 커밋됨(Manager 확인).
r1 에 BLOCKER · P1 이 없고 P2 처분이 문서 정정 · 시험 추가뿐이라 r2 는 돌리지 않는다(최대 2회 규칙 안, Manager 판단).

## Manager freeze (1.6) — 2026-12-04

- 처분 반영 확인, `openspec validate --strict` 는 아래 커밋 직전 실행.

## Pre-Edit 선언 (tasks 2.1, 2026-12-04, freeze `9862fc29e` 기준)

- **편집 함수(생산)**: `internal/app/engine/exitloop.go` 의 `ExitObserver.breakEven` — L1099 의 수량 인자만 `"1"` 로(D1). B1(시장 해석 실패) ·
  B2(수량 공백 · 해석 불가 · ≤ 0 거절) · 시그니처 · 호출자 무편집. 함수 doc 주석(L1083-1089, 함수 범위 밖)을 새 정의로 고침.
  `internal/app/engine/a218_giveback.go` 의 `ExitObserver.recordGivebackMarks` — 본문 안 L98 주석 한 줄만(「수량」 삭제, r1 P3-2). L98 은 함수 본문(L73-) 안이라
  gate ⑤ 대상 → 편집 전 번들 `analysis/function-logic/internal-app-engine--exitobserver.recordgivebackmarks/` 를 이 단계에서 만듦(`harness/gen_flm_preedit.py` 에 대상 추가, 커버리지 재측정).
  다른 생산 파일 편집 0(costs · risk · exitpolicy · journal · 스키마 · config · `RecoverySelectorRevision` 무변경).
- **편집 함수(시험)**: `internal/app/engine/a220_same_stage_recovery_test.go` 의 `TestA220ScaleInBreakEvenRiseIsStillQuarantinedLoudly`(11b) — design 시험 4 로
  이름을 `TestA220ScaleInBreakEvenDigitsKeepJudging` 으로 바꾸고 기대를 격리 0 · 경보 0 · 셋째 주기 손절로 뒤집음. 이름이 바뀌므로 base 함수는 「삭제」 가 되고
  1.4 번들은 `revision: base`(base 소스 해시 그대로)로 남김 — 새 이름 함수는 base 에 없어 「수정된 기존 함수」 가 아님(WORKFLOW 「Function Logic Map」). 새 시험은 새 파일에만
  (`internal/app/engine/a223_*_test.go` · `internal/costs/a223_*_test.go`), 기존 헬퍼(`a220Run` · `a220ScaleIn` · `a219USEntry` · `exitHarness.entry`) 무편집.
- **FLM/BTM**: 위 생산 두 함수는 편집 전 번들이 있고 3.3 에서 편집 뒤 판(`revision: current`)으로 다시 만든다(ast → 커버리지 → render).
- **불변식**: 손절 · 비상 청산 즉시성 약화 0 — 격리를 줄이는 쪽(I1 해소). 수량 공백 · 0 거절 유지(`workingSet` 이 먼저 거르는 이중 방어). 사이징 · 익절 비율 · 목표가 ·
  주문 지정가 무변경(지정가는 `exitLimitPrice`/`exitFallbackLimit` 이 관측가 · 하한가로 정함). 저장 보호선은 max 단조라 내려가지 않음. 평가기 · 선택기 · derivation 검증 무편집
  (저장 snapshot 은 저장된 `RealBreakeven` 문자열로 재평가되므로 배포 순간 corrupt 경로 없음 — evidence X3).
- **안전 불변식 6 근거(design D5, 사용자 결정 「a223 1」 2026-12-04)**: 새 본전 BE(1) 은 Guardian · 순 RR · 진입 관측이 이미 쓰는 정의이고, KR 호가 격자에서 판정이
  달라지는 35 쌍(진입 9,960 · 99,600 · 996,000 원)에서는 BE(1) 이 정확한 본전과 같다. 평가기의 돌파 조건은 엄격한 `<`(관측가 < 보호선)이므로 관측가 = 본전은 순손익 0 이고
  돌파가 아니다. 옛 동작의 「한 호가 이른 손절」은 정책이 아니라 float 잡음(BE(q) 가 정확한 본전보다 2e-10 원 높게 나온 값)이 만든 것이다. 그래서 이 변경은 정책 값(본전 정의)을
  낮추지 않으며, 불변식 6 의 「보수 방향만」을 그 뜻으로 해석해 후보 c 를 유지한다(대안 = 후보 a 정확 유리수 올림 — Guardian · 순 RR 값까지 바뀜, 사용자가 고르지 않음).
- **토글 무관 동작 변화**: a218 토글 OFF · ON 모두 엔진 본전이 수량 1 값으로 고정 — 결함 수리(a220 과 같은 성격). LADDER 토글 OFF 는 본전을 판정에 안 씀(바이트 동일 대조 = a218 골든 시험).
- **스키마 · 마이그레이션**: 없음(schema 38 그대로).
- **롤백**: a220 이미지 핀(schema 38) — 백업 복원 불필요. 롤백 빌드는 다시 수량별 본전을 씀.
- **배포 · 롤백 전제(r1 P2-4)**: 엔진 정지 뒤 · 새(또는 옛) 엔진 기동 전, 정지된 운영 저널 사본으로 Q2(`analysis/ops-queries.sql`, RATCHET · BREAKEVEN · taken 0 열린 행) = 0.
  0 이 아니면 배포(롤백)를 보류하고 보고 — 그 행은 S1 모양 격리 후 운영자 해제 전까지 손절 정지 후보(시험 7 이 고정). 운영 배포 · 측정은 이 구현 범위 밖(별도 승인).
- **CodeGraphContext**: `not-applicable: CGC 미가동(2026-12-02)`. CodeGraph 호출자 증거는 1.3 edit-surface(1.6.7).
- **금지 유지**: 실계좌 주문 자동 시험 0, 픽스처 합성 값만, 운영 config · 저널 · 콘솔 접근 0, 새 가드 · 정책 0.

---

## 부록: r1 리뷰 원문

## 결론
**BLOCKER 0 · P1 0 · P2 4 · P3 4.** 후보 c(`breakEven` 의 수량 인자를 `"1"` 로)의 전제는 코드로 확인됐다. 비용 모형은 순수 비례이고, 수량을 넣는 소비자는 하나뿐이며, 배포 순간 corrupt 경로는 없다. I5 를 만들지 않는 근거도 독립적으로 다시 세어 맞았다.

다만 문서 네 곳이 사실과 어긋나거나 시험으로 지킬 수 없다.
- 변이 M3 은 비트 단위 동등 변이라 무의미하다.
- 수량 0 거절(시험 5 · M2 · spec 시나리오 2)은 생산 경로에서 닿지 않는다.
- KR 호가 격자에서는 이번 변경의 효과가 「반반」이 아니라 「늘 한 호가 늦은 손절」 쪽이다(안전 불변식 6 을 명시해야 함).
- 배포 순간 격리는 「1회」가 아니라 사람이 풀 때까지 이어지는 손절 정지다.

worktree 와 원본 저장소는 편집하지 않았다. 실측은 scratch 사본(`/tmp/claude-1000/-mnt-D-Axipient-workspace-TossOS/301659bc-5238-4fe8-bdaf-873fdfb91f01/scratchpad/a223-review/src`, `git archive HEAD`)에서만 했다. 리뷰 종료 시점 worktree `git status --short` 는 0줄이 아니라 8줄이다. 내용은 `docs/pm/**` M 5개, `STORY-TOS-a223.yaml` ??, `analysis/function-logic/` ??, `analysis/harness/` ?? 이다. 이 리뷰의 명령은 scratch 에만 썼으므로 병행 구현자(1.2 · 1.4)의 작업으로 보인다. Manager 가 확인해 주기 바란다.

---

## 발견

### P2-1 변이 M3(`"1"` → `"2"`)은 동등 변이가 보장된다. 변이 원장을 다시 고를 것
- 근거: `costs.go` L552-586 의 본전 식은 2 의 거듭제곱 배율에 대해 IEEE 연산이 정확하다. price×2, value×rate, 합, `formatAmount` 왕복, (2a)/(2b) 가 모두 그렇다.
- 실측(scratch `zz_review_test.go`, DefaultModel):

  ```
  KR entries=6300 pow2Diff=0 q3Diff=1876
  US entries=49901 pow2Diff=0
  ```

  - KR 호가 격자 1,000~999,000 에서 q=2,4,8,16,32,64 는 BE(1) 과 차이 0건이다.
  - US 1.00~500.00 에서 q=2,4,8 도 0건이다.
  - q=3 은 KR 1,876 진입가에서 BE(1) 과 다르다.
- 실패 시나리오: design 은 M3 을 「시험 3 이 잡으면 수량 1 정의 고정, 못 잡으면 동등 변이로 기록」이라고 적었다. 이대로면 어떤 시험으로도 잡히지 않는 변이를 원장에 적는 셈이다.
- 제안: M3 을 `"3"`(또는 거듭제곱이 아닌 수)으로 바꾼다. 시험 3 의 진입가 표본에는 q=3 차이가 나는 진입가를 넣는다.

### P2-2 수량 공백 · 0 거절(design D1 · 시험 5 · M2 · spec 시나리오 2)은 생산 판정 경로에서 닿지 않는다
- 근거: `exitloop.go` L636 의 `workingSet` 이 `if p.State == journal.PositionClosed || isZeroQuantity(p.Quantity) { continue }` 로 공백 · 0 · 해석 불가 수량을 먼저 걸러낸다.
  - `isZeroQuantity`(L2099-2106)는 공백, 파싱 오류, ≤0 을 모두 참으로 본다.
  - `recordGivebackMarks` 의 `g.states` 도 같은 작업 집합이다.
  - 그래서 `breakEven` L1095-1098 의 가드는 `ObserveOnce` 로는 도달할 수 없는 이중 방어다.
- 실패 시나리오:
  - spec 시나리오 「보유 수량이 비었거나 0 인 포지션이 판정된다 → 본전 계산은 지금처럼 거절」은 그런 포지션이 애초에 판정되지 않으므로 종단 시험으로 만들 수 없다.
  - M2(가드 삭제)는 judge 경로 시험에서 살아남는다.
  - design D1 의 「없으면 judge 가 지금처럼 그 포지션을 판정하지 않는다(FLM 으로 확인)」는 원인을 잘못 짚었다. 판정되지 않는 이유는 workingSet 이다.
- 제안(Manager 결정 필요): 아래 둘 중 하나를 고른다.
  - (a) 가드를 유지하고 시험 5 는 내부 시험으로 `o.breakEven(managed{quantity "0" / "" / "abc"})` 를 직접 불러 오류를 단언한다. spec 시나리오는 「작업 집합이 거르고, 본전 함수도 거절한다」로 고친다.
  - (b) `"1"` 이후 이 가드는 「본전과 무관한 보유 검사」로 의미가 없으니, 지울지 Manager 가 결정한다.
- 덧붙여, 해석 불가 · 음수 수량을 지금은 `parsePositive` 가 거절한다. 변경 뒤에는 `isZeroQuantity` 가 같은 집합을 잡으므로 fail-closed 범위는 줄지 않는다. 확인했다.

### P2-3 KR 호가 격자에서는 변경 효과가 한쪽(손절 한 호가 늦음)뿐이다. 안전 불변식 6(보수 방향만)과의 관계를 명시해야 한다
- 근거: proposal Impact 는 「값 차이 … 방향은 반반」이라고 쓴다. 그러나 실제 관측가는 호가 격자 위에 있다.
- 실측(scratch): 「관측가 격자 P 가 [BE(1), BE(q)) 안에 있음」은 옛 빌드(수량 q)가 P 에서 손절하고 새 빌드는 하지 않는 경우다.

  ```
  KR laterPairs(tick)=35 earlierPairs(tick)=0 laterEntries(tick)=3
  US laterPairs=500 earlierPairs=861 laterEntries=30
  entry=9960   BE(1)=10010   exact=10010.000000000000 sample BE(q)=10010.000000000002 qs=[17 34 37 65 68 71 74 77]
  entry=99600  BE(1)=100100  exact=100100.000000000000 sample BE(q)=100100.00000000001 qs=[11 22 27 ...]
  entry=996000 BE(1)=1001000 exact=1001000.000000000000 sample BE(q)=1001000.0000000001 qs=[7 14 17 ...]
  ```

  - KR(DefaultModel)에서 격자에 닿는 차이는 35/35 전부 「새 빌드가 한 호가 늦게 손절」 쪽이다.
  - 이때 BE(1) 은 정확한 본전과 같다. 평가기의 돌파 조건은 엄격한 `<`(ratchet.go 「observed.Cmp(baseline) < 0」)이다.
  - 따라서 새 동작은 수학적으로 맞다(P=본전이면 순손익 0, 돌파 아님). 옛 동작의 「더 이른 손절」은 잡음이 만든 것이다.
- 실패 시나리오: 진입 9,960 · 99,600 · 996,000 원 포지션은 특정 수량에서 옛 빌드라면 10,010 에서 나갔을 손절이 10,000 에서 나간다(한 호가, 0.1%). 크기는 작지만 방향은 불변식 6 이 막는 쪽이다.
- 제안(Manager 결정 필요): 아래 둘 중 하나를 고른다.
  - (a) proposal Impact 의 「방향은 반반」을 「float 값은 반반, KR 호가 격자에서는 정확한 본전과 같아져 한 호가 늦어지는 경우만 있음(DefaultModel 3 진입가 · 35 쌍), 옛 값이 잡음이었음」으로 정정한다. 불변식 6 의 근거 문장(정확한 본전 = 정책 정의, 엄격 `<`)을 Pre-Edit 2.1 에 남긴다.
  - (b) 보수 쪽을 요구한다면 결국 후보 a(정확 유리수 올림)가 된다. Q2=0 이면 a 의 배포 순간 노출도 0 이 되지만, Guardian · netrr 값이 바뀌고 costs 상한 시험이 실패한다(evidence A-5).

### P2-4 배포 · 롤백 순간의 격리는 「1회」가 아니라 사람이 풀 때까지 이어지는 손절 정지다
- 근거: proposal 의 「한 번 `ambiguous_recovery` 격리될 수 있다(A-3 S1)」와 롤백 「같은 S1 모양 1회 격리 가능」.
  - `ExitSnapshotQuarantine.NeedsReJudgement`(journal/exit_snapshot.go L783-786)는 `Reason == ambiguous_recovery && SelectorRevision < RecoverySelectorRevision` 일 때만 재판정한다.
  - design D3 은 개정 상수를 올리지 않는다.
  - 그러므로 한 번 격리된 행은 운영자가 해제할 때까지 손절이 판정되지 않는다. 시험 11b 의 3~4 주기도 `placedAt(... )` want 없음, 즉 주문 0 을 단언한다.
- 실패 시나리오:
  - Manager 측정(Q2=0, 2026-12-04 15시대) 뒤 배포 전에 RATCHET 포지션이 BREAKEVEN 에 들어설 수 있다. 메모리의 a216 정책 재적용 계획처럼 LADDER→RATCHET 로 다시 적용될 수도 있다.
  - 그러면 새 빌드 첫 주기에 격리되고 손절은 무기한 멈춘다.
  - 롤백은 사고 대응 중에 일어나므로 Q2 재확인이 빠지기 쉽다.
- 제안: proposal · design 의 「1회 격리」를 「격리 후 운영자 해제 전까지 손절 정지」로 정정한다. 배포 전제를 「엔진 정지 뒤 · 새 엔진 기동 전, 정지된 저널(사본)로 Q2 = 0」으로 좁혀 측정과 기동 사이 창을 없앤다. 롤백 절차에도 같은 Q2 를 넣는다. 새 가드가 아니라 절차 문장 수정이다.

### P3-1 비용 비례 전제를 지키는 장치가 없다
- 근거: costs.go L485-514 는 지금 최소 · 고정 수수료 · 반올림이 없다. 그러나 `DefaultModel` 의 요율은 전부 「`[미검증 — 2b 실측 대체 대상]`」이다.
- 실패 시나리오: 2b 실측 등으로 최소 수수료가 들어오면 BE(1) 이 실제 보유 수량의 본전보다 낮아진다. 소량에서는 BE(1) 이 크게 높아지고 대량에서는 낮아진다. 그 결과 엔진 본전이 조용히 비보수 쪽으로 틀어지는데, 어떤 시험도 실패하지 않는다. spec 의 「비용이 금액에 비례하는 동안」 조건이 깨졌다는 것을 알릴 곳이 없다.
- 제안(Manager 결정 필요 · 새 가드): costs 쪽에 「BE(q) 와 BE(1) 의 상대 차 ≤ 1e-12(q 표본)」 고정 시험을 두거나, `EstimateTradeCost` 주석에 exitloop `breakEven` 의 의존을 적는다.

### P3-2 바뀌어야 하는 주석 두 곳
- `exitloop.go` L1083-1089: 「priced against … the position's *current* quantity, because that is what a sale would actually be charged on」은 변경 뒤 거짓이 된다.
- `a218_giveback.go` L98: 「judge 와 같은 입력(시장 · 수량 · 진입가)으로」도 「수량」이 빠져야 한다.
- design D1 은 한글 주석만 말하므로 이 두 곳을 명시한다.

### P3-3 시험 목록 보강
- (a) 시험 1 에 수량 **감소**(엔진 밖 수동 매도, taken 0 유지) 변형을 추가한다. I1 모양은 감소 쪽에도 있다(q2<q1 이면서 BE(q2)>BE(q1)).
- (b) 시험 7(옛 빌드식 저장)은 저장 line 을 JSON 문자열 편집으로 만들면 derivation 검증에 걸려 `stored_snapshot_corrupt` 로 간다. 그러면 S1 과 다른 결론을 고정하게 된다. 옛 `RealBreakeven` 을 넣은 `RatchetSnapshotInput` 을 평가기로 돌려 snapshot · 평탄화 열 · digest 를 일관되게 만들어야 한다(a220 시험 10 의 재봉인 방식 + 평가기 출력).
- (c) 시험 3 의 「수량 1 결과」 기대값은 `costs.DefaultModel().BreakEvenSellPrice(entry, "1", market)` 를 시험 안에서 독립적으로 부른다. 엔진 출력끼리 비교하면 순환이 된다.

### P3-4 운영 비용 요율 override 는 생산에 배선돼 있지 않다(evidence D · proposal Non-goals 정정)
- 근거: 생산 경로의 비용 모형은 전부 `costs.DefaultModel()` 이다(`cmd/tossctl/engine.go:679`, `internal/app/engine/gateway.go:210`, `guardian_wiring.go:105`). `costs.NewModel` 의 비시험 호출은 0이다.
- 따라서 「운영자가 비용 요율을 바꿔 재기동」하는 경로는 지금 없다. 같은 모양의 격리는 **요율을 바꾼 릴리스 배포**에서만 생긴다. issues 문장을 그렇게 고친다.

---

## 확인했고 문제없던 항목
1. **비용 모형의 비례성**: `EstimateTradeCost` 의 commission · tax · fx 는 모두 `value × rate` 다. 최소 · 고정 · 구간 요율 · 반올림 · 통화 변환 단계가 없다(fx 는 요율 곱일 뿐). override 는 `parseRate` 로 비음수 실수 요율만 받는다. 다른 Model 구현이나 래퍼는 없다. `ExitObserverOptions.Costs` 는 구체 타입 `costs.Model` 이다(exitloop.go L203).
2. **수량을 넣는 소비자**: `rg BreakEvenSellPrice` 비시험 결과 exitloop.go:1099 하나뿐이다. risk/contract.go:222 · netrr.go:98 은 이미 `"1"` 이다. `exitpolicy.BuildCandidates` 는 생산 호출이 없다. 소비자(`raiseTrailingFloor`, `trailingFloorWatermark`, `judgeRatchet`, `judgeLadder`, `recordGivebackMarks`) 가운데 수량별 본전에 의도적으로 기대는 곳은 없다. 주문 지정가는 `exitLimitPrice`/`exitFallbackLimit` 이 관측가 · 하한가에서 정하므로 본전 잡음과 무관하다.
3. **배포 순간 corrupt 경로 없음**: `ValidateRecoveryDerivation`(recovery.go L106-137)은 **저장된** 입력의 `RealBreakeven` 문자열로 재평가하므로 엔진 쪽 변경과 무관하다. 저장 snapshot 을 읽는 경로(`decodeStoredSnapshot` → `validate`, exit_snapshot.go L177-199 · L694-713, exit_state.go L708)도 저장값만 쓴다.
   - 격리 모양은 `nextRatchetLine`(snapshot.go)을 단계별로 보면 「BREAKEVEN · taken 0 · r<Partial 이고 BE(1) > 저장 보호선」 하나뿐이다. 이 모양에서는 다음 보호선 = `decision.Baseline` 이다.
   - HALF_RISK 는 다음 보호선 = `RealBreakeven` 원값이지만 a220 D2 가 받는다.
   - PARTIAL_LOCK 이상과 taken>0 은 다음 보호선이 설정값이라 보호선만 오르고 recomputed 가 선택된다.
   - Q2 질의는 이 집합의 상위집합이다(r 조건 없음).
4. **LADDER**: 평가 입력에 본전이 없다(`judgeLadder` 의 `LadderInput`). a218 하한(토글 ON)으로만 닿고, 그 경로도 보호선을 올릴 뿐 격리하지 않는다(evidence S5 와 일치).
5. **I5 재계수**: `SelectRecoverySnapshot(` 비시험 호출은 4곳이다. exit_snapshot.go:179(nil) · :502, exit_state.go:548, a218_trailing_floor.go:169. 저장 후보는 모두 `decodeStoredSnapshot`(derivation 포함) 또는 평탄화 열 대조를 거친다. 검증 없이 선택기에 닿는 경로는 0이므로 evidence §B 와 같다.
6. **안전 불변식**: 손절 즉시성은 격리를 줄이는 쪽이라 개선이다. 주문 · 사이징 · 익절 값은 불변이다. 토글 OFF 동작이 바뀌는 점은 a220 선례와 같은 결함 수리로 proposal 이 이미 밝혔다(Pre-Edit 2.1 에 남길 것). 보수 방향 문제는 P2-3 으로 따로 적었다.
7. **spec 「바이트 단위로 같다」**: 진입가 · 시장 · 모형이 같으면 결정적이다. 추가 매수가 `exit_states.entry_price` 를 바꾸지 않음은 11b 하네스로 확인했다. 진입가를 바꾸는 `resetExitStateForReadoptTx` 는 새 세대라 선택기 신원 검사 대상이 아니다. 지킬 수 있는 문장이다.

## 미확인 · 위험
- 후보 c 사본에서 엔진 시험을 다시 돌리지 않았다. 11b 가 뒤집히는 결과는 evidence 원문을 믿었다.
- US 호가는 0.01 격자만 쟀다. 0.0001 격자와 1달러 미만은 보지 않았다.
- `cmd/tossctl` 시험은 evidence 와 마찬가지로 실행하지 않았다.

## 구현 적대 리뷰 (4.3, HEAD dc5e89c87) — BLOCKER 0 · P1 0 · P2 0 · P3 4

| ID | 요지 | 처분 (Manager) |
|---|---|---|
| P3-1 | a220 HALF_RISK 면제(D2)가 엔진 수준 시험을 잃음(N2c 가 더는 D2 에 안 닿음, 변이 실측) · 근거 주석 · main spec 시나리오 낡음 | 수용 — 시험 7 HALF_RISK 변형(옛 BE(q) 재봉인 HALF_RISK 행 → 격리 0 · recomputed), spec delta 에 a220 요구 MODIFIED(시나리오 WHEN 을 배포 · 롤백 순간 모양으로). 주석 `recovery.go:170` · a220 시험 L159 는 함수 본문 밖이면 고치고, 본문 안이면 FLM 대신 issues.md 에 기록 |
| P3-2 | exitloop.go:1089 「청산을 막지 않음」 절대문장 | 수용 — 배포 · 롤백 순간 S1 격리 예외 구절 |
| P3-3 | 삭제된 11b 번들의 미래형 문장 | 수용 — 「새 이름 함수로 대체, 대응은 red/green」 |
| P3-4 | ops-queries.sql Q2 주석 「1 회 격리」 | 수용 — 「해제 전까지 손절 정지」 |

원장 밖 변이 6(KR/US 만 "1" · 시장 고정 · 가드 축소 · "10" CAUGHT, "1.0" 동등) — 리뷰 확인. 11b 이름 변경은 WORKFLOW L203-205 에 맞음(게이트 우회 아님).

## gstack 리뷰(2차, HEAD 4fd579c8b) — P1 0 · P2 0 · P3 4

| ID | 요지 | 처분 (Manager) |
|---|---|---|
| P3-1 | ops-queries.sql Q2 주석의 행별 비교 문장(BE(1) > 저장 baseline)은 배포 방향만 맞음 — 롤백(a220 이미지)은 옛 빌드가 BE(현재 수량)을 재계산해 저장 next_protection 보다 크면 격리되는 반대 모양이라 그 문장대로 세면 롤백 위험 행이 늘 0 | 수리 — 행별 비교 문장 삭제, design 「롤백 · 배포」 와 같은 문장(Q2 ≥ 1 이면 보류 · 보고, 행별 비교로 통과시키지 않음). SQL 불변 |
| P3-2 | a218 · a219 시험 기대값 헬퍼가 옛 정의(현재 수량) | 기록 — `issues.md` I2(기존 시험 함수 본문 편집 = FLM 번들 3+, 고정력 영향 없음) |
| P3-3 | PM yaml · generated 파일 정리 | 종결 순서에서 처리 — PM yaml 두 개는 a223 · a224 둘 다 남김, generated 3 개는 생성기로 재생성 |
| P3-4 | US 호가 격자 방향(늦음 500 · 이름 861)이 사용자 결정 근거(KR 35 쌍)에 없음 | 기록 — `issues.md` I3, Manager 가 배포 승인 요청 때 사용자에게 US 범위를 명시해 확인 |

- ADVISORY simplification 5 건: 불채택 — 기존 헬퍼 무편집 의도(I2 와 같은 이유).
- 게이트 편집 2 건(`a220_same_stage_recovery_test.go` 11b 재정의 · 주석 hunk): 유지 — 정당. 단언을 느슨하게 한 것이 아니라 새 규칙으로 뒤집음(design 시험 4).

