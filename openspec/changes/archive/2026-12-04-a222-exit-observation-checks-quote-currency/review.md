# a222 review

## proposal-freeze 적대 리뷰 1회차 (2026-12-04, HEAD 7240183ec) — BLOCKER 0 · P1 1 · P2 2 · P3 6

| # | 발견 | 처분 |
|---|---|---|
| P1 | 꼬리표만 틀리고 숫자는 맞는 결함이 계속되면 C1 이 정상 손절을 사람 개입 전까지 끈다(scratch 실측: 60 초 알림 · 매도 0). 손 조립 틀 2 곳이 시장 무관 `"KRW"` 고정 — 현실적 결함 유형 | **수용 — C1′**: 꼬리표 불일치 AND 진입가 대비 규모 20 배 밖일 때만 거름, 꼬리표만 틀리면 판정 + 경고 로그(Manager 결정) |
| P2-1 | 비상 청산 `aggressivePrice`(flatten/liquidate.go L380-394) · tracer.go:385 도 통화 미대조 | issues(별도 change 후보) · proposal 고지 |
| P2-2 | 간헐 엇갈림은 a090 critical 로 안 올라감(150 초 교대 실측: 알림 0) — 손절은 격 주기 생존 | Non-goal 고지(횟수 경보 안 만듦) |
| P3-1 | M5 를 시험 5 가 못 잡음(원인 없이 continue 해도 `not_in_working_set` 으로 집계 같음) | 수용 — 시험 5 가 원인 문자열 단언 |
| P3-2 | spec 대소문자 · 공백 처리 미명시(design 은 정규화) | 수용 — spec 명시 |
| P3-3 | D4 구현 불가(`Prices(symbols)` 는 시장 모름) | 수용 — 명시 맵 + 규칙 고정 시험 |
| P3-4 | 증거 C1 실측은 금지된 M4 판(`currencyFor` · `no_quote`) | 수용 — RED/GREEN 에서 최종 술어로 재측정 |
| P3-5 | 롤백 대상 표기 불확실 | 수용 — 「a222 배포 직전 이미지」 |
| P3-6 | 「브로커 호출을 더하지 않음」 시험 없음 | 수용 — 시험 5c |

확인됨(문제없음): 시장 값 집합은 kr/us 뿐(`normaliseMarket` · `adoptionCurrency` · `ParseMarket`), fixture 거부 0, a090 이 새 원인을 받음(원인 소비자 시험 밖 0), 기호 충돌은 C1 이 개선, 거른 주기 부수효과 없음(reportSourceAge · giveback 은 judged 만), 소비 쪽 거름이 Retrier 재호출을 피함.


## 구현 1.2~1.4 보고 처분 (Manager, 2026-12-04)

| 보고 | 처분 |
|---|---|
| strict rc 1 — spec 요구 문장 506자(fa94fd271 이 늘림) | 요구를 둘로 나눔: 「…판정하지 않는다」(거름) · 「통화 대조가 거르지 않는 시세는 지금처럼 판정된다」(통과 · 경고). 시나리오 이동, 의미 불변. strict 통과 |
| `internal/obs/event.go` EventType 상수 1 필요 — Impact 누락 | proposal Impact 에 추가 |
| 경고 위치: 거름 자리(B6 뒤 · B7 앞)에서 내면 B7 에서 만료로 버려질 시세에도 경고 | **판정할 때만 경고**(spec 문장 그대로) — 경고는 B7(`quoteUsable`) 통과 뒤에 낸다. 거름(규모까지 엇갈림)은 B6 뒤 · B7 앞 그대로 |
| observe 미도달 분기 B6 · B11 · B15 | 이번 편집이 그 분기를 바꾸지 않으면 BTM 미도달 기록 유지, 바꾸면 RED 에서 시험 추가 |
| 전체 engine · tossctl 시험 미실행 | 3.3 에서 실행 |

C1′ 는 r1 P1 처분으로 생긴 설계 변경이라 r2 동결 리뷰를 C1′ 에 한정해 돌린다(최대 2회 안).


## Proposal-freeze 적대 리뷰 r2 (최종, C1′ 한정, HEAD 71a6f65eb) — BLOCKER 0 · P1 0 · P2 2 · P3 5

| ID | 요지 | 처분 (Manager) |
|---|---|---|
| P2-1 | 문턱이 방향을 안 가려 US 갭 하락(−96%) + 꼬리표만 틀림에서 손절이 꺼짐(실측) | 수용 — 방향 술어(KR·USD → 1/20 미만만, US·KRW → 20 배 초과만). spec · design D1 · proposal, 시험 5b 반대 방향 둘, M11 |
| P2-2 | 「판정할 때만 경고」를 시험 · 변이가 고정 안 함 | 수용 — D1 에 B7 뒤 · L581 앞 명시, 시험 5e, M10. FLM 문장은 구현자가 Pre-Edit 에서 고침 |
| P3-1 | float 경계 오차(정확히 20 배인데 거름 40,551 · 1/20 37,646, 실측) | 수용 — `math/big.Rat` 정확 비교, 소수 경계 시험, M12 |
| P3-2 | `Inf` 진입가가 거름으로 감 | 수용 — `big.Rat.SetString` 로 유한 양수만, 시험 5d 확장 |
| P3-3 | M6 매핑 오류 | 수용 — 시험 5g(`" usd "`), M6 재매핑 |
| P3-4 | 「늘 걸린다」 문구 과장 · 20 배 넘게 오른 장기 보유 | 수용 — 문구 정정, US 위쪽 기준 max(진입가, 고점)(유한 양수일 때만), 시험 5b 고점, M13 |
| P3-5 | 경고 줄 양(하루 43,200) · 내용 시험 없음 | 수용 — 포지션별 연속 구간마다 1 번(메모리 래치), 시험 5e · 5f, M14 |
| 미확인 | 20 배 근거 데이터 없음 · 진입가 Inf 저장 거부 여부 · LADDER HighWater 의미 | 근거 데이터 없음은 proposal 에 고지. HighWater 는 구현 1.3 보강에서 LADDER · RATCHET 둘 다 「관측 고점」인지 확인 — 아니면 보고 후 entry 만 |

r2 가 최종 회차(최대 2회). 처분이 술어 정밀화 · 시험 추가뿐이라 Manager freeze.

### 부록: r2 리뷰 원문

## a222 proposal-freeze 적대 리뷰 2회차(최종, C1′ 한정) — HEAD 71a6f65eb

**결론: BLOCKER 0 · P1 0 · P2 2 · P3 5.** C1′가 시장 통화와 다른 꼬리표에 규모까지 틀린 시세(오규모)를 거르는 방향은 맞습니다. 다만 위아래 문턱이 방향을 가리지 않아서, 꼬리표만 틀린 결함과 US 폭락(−95% 넘게)이 겹치면 손절이 사람 개입 전까지 멈추는 자리가 남습니다. 비용 없이 고칠 수 있고 spec 문장을 바꿔야 하므로 freeze 전에 결정해야 합니다.

### P2-1 문턱이 방향을 가리지 않음 — US 폭락 손절을 끄는 자리가 남는다
- **근거**
  - 오규모는 한쪽으로만 생깁니다. KR 포지션에 USD 숫자가 오면 진입가의 약 1/1400로 **작아지고**, US 포지션에 KRW 숫자가 오면 약 1400배로 **커집니다**.
  - 그래서 「US 포지션 + KRW 꼬리표 + 진입가/20 미만」과 「KR 포지션 + USD 꼬리표 + 진입가×20 초과」는 오규모일 수 없습니다. 걸리는 것은 꼬리표만 틀린 정상 숫자뿐입니다. 이것이 r1 P1이 막으려던 바로 그 경우입니다.
  - 증거 문서도 같은 위험을 적어 두었습니다(`analysis/evidence.md:141`): 「US 는 가격 제한폭이 없어 실제 폭락(−80% 이상) 시세를 거르면 그 주기 손절이 사라짐(안전 불변식 4). 비율 문턱의 근거 데이터가 저장소에 없음」.
- **실측**: 구현자 판 2 술어(`experiments/edit-surface-scratch-predicate-c1prime.go.txt`)에서 계측 줄만 뺀 사본을 돌렸습니다(`scratchpad/a222-review-r2/exp2/main.go`).

  | 경우 | 결과 |
  |---|---|
  | US 진입 10 → 실제 0.40(−96% 갭), 꼬리표만 KRW | `filter=true` |
  | 같은 숫자, 꼬리표 정상 | `filter=false` |
  | KR 진입 1000 → 실제 25000, 꼬리표만 USD | `filter=true` |

- **실패 시나리오**: 꼬리표 고정 결함(r1이 짚은 손 조립 틀이 시장과 무관하게 `"KRW"` 고정)이 이어지는 중에 US 종목이 갭 하락합니다. 손절이 가장 급한 주기에 그 포지션은 미관측이 되고, 60초 뒤 a090 critical 알림이 올 때까지 사람만 막을 수 있습니다. 불변식 4(손절 즉시성)를 약하게 합니다.
- **제안**: 방향을 가리는 술어로 바꿉니다.
  - KR 포지션 + USD 꼬리표 → `price < entry/20` 일 때만 거름.
  - US 포지션 + KRW 꼬리표 → `price > entry×20` 일 때만 거름.
  - 오규모를 잡는 범위는 그대로이고, 위 두 잔여 위험만 사라집니다.
  - 고칠 곳: spec SHALL 문장, design D1, proposal What Changes. 시험 5b에 반대 방향 두 경우(판정 + 경고)를 넣고, 변이 원장에 「방향 검사 삭제」를 추가합니다.

### P2-2 「판정할 때만 경고」 SHALL을 시험·변이가 고정하지 않는다
- **근거**
  - spec(`specs/exit-policy/spec.md` 둘째 요구)은 「만료 등으로 판정에 쓰이지 않는 시세는 제외」라고 적었고, `review.md` 처분은 경고를 B7(`quoteUsable`) 통과 뒤에 내기로 했습니다.
  - 그런데 `design.md` D1과 시험 목록은 갱신되지 않았습니다. 시험 5b는 「경고 로그 1」만 단언하고, 만료와 겹친 경우의 음성 시험이 없으며, 변이 원장에 「경고를 B7 앞으로」 항목도 없습니다.
  - FLM(`function-logic/internal-app-engine--exitobserver.observeonce/function-logic-map.md:12`)도 여전히 「B6 뒤 · B7 앞 … 경고 1 줄」이라고 적고 있습니다.
- **실패 시나리오**: 구현이 거름 자리(B6 뒤 · B7 앞)에서 경고를 내도 모든 시험이 초록입니다.
- **제안**
  - design D1에 「경고는 B7 뒤 · `cycle.Judged++`(L581) 앞」을 명시합니다.
  - 시험 5e: 꼬리표만 엇갈림 + 임대 만료 → 경고 0, 원인 `quote_expired`.
  - 변이 M10: 경고를 B7 앞으로 옮기기 → 5e가 잡아야 합니다.
  - FLM 문장도 고칩니다.

### P3
1. **float 경계 오차가 spec의 배타 경계를 어깁니다.** 판 2 술어는 `ParseFloat` 후 `p > ref*20`, `p < ref/20` 으로 비교합니다.
   - 실측(`scratchpad/a222-review-r2/exp/main.go`, 소수 4자리 진입가 285,715개): **정확히 20배인데 걸러지는 경우 40,551개**(예: 진입 0.0029 → 시세 0.0580), **정확히 1/20인데 걸러지는 경우 37,646개**(예: 0.0015 → 0.000075).
   - design 5b가 정수값(100/2000)을 쓰면 이 오차가 시험에 드러나지 않습니다.
   - 제안: 표준 라이브러리 `math/big.Rat` 으로 정확히 비교하고(`Inf`·16진 표기도 거부됩니다), 경계 시험에 위 소수 예를 넣습니다.
2. **진입가 판단 불가의 범위가 좁습니다.** `ParseFloat("Inf")` 와 `"+Infinity"` 는 오류 없이 +Inf가 되어 거름 쪽으로 갑니다(실측 `filterIfP=1:true`). 즉 「진입가를 알 수 없으면 판정한다」를 어깁니다.
   - 닿는 곳은 손상 행(거절 행) 정도라 영향은 작습니다.
   - 시험 5d·M9는 「빈 · 0」만 다룹니다. `"-5"` · `"abc"` · `"Inf"` 를 더하고, 유한 양수만 판단 가능으로 보도록 합니다(P3-1의 `big.Rat` 으로 함께 해결).
3. **M6 매핑이 틀렸습니다.** design 변이 원장은 「시험 4(소문자로 맞는 꼬리표)」가 M6을 잡는다고 적었습니다. 하지만 정규화를 없애면 `"usd"` 는 모르는 통화가 되어 원래대로 판정되므로 그 시험은 통과합니다. 실제로 잡는 것은 「KR 포지션 + `" usd "` + 오규모 → 거름」 하나인데, 이 시험이 번호 붙은 시험 목록(1~6)에 없습니다. 목록에 올립니다. `" usd "` 하나로 대문자화 제거와 공백 제거 변이를 둘 다 잡습니다.
4. **잔여 위험과 문구.**
   - proposal L27의 「20 배 문턱에 늘 걸린다」는 사실이 아닙니다. 실측상 US가 진입가 대비 −98.6%보다 더 떨어졌거나 KR이 70배 넘게 오른 뒤에는 오규모 시세도 창 안에 들어와 판정됩니다(exp2: `US 0.1→KRW 140 filter=false`, `KR 80배→USD 57 filter=false`). HEAD 동작보다 나빠지지는 않으니 문구만 고칩니다.
   - P2-1을 고친 뒤에도 「US + KRW 꼬리표만 틀림 + 진입가 20배 넘게 오른 장기 보유」는 남습니다(사용자 장기 보유 계획과 맞물림). 위쪽 기준을 `max(EntryPrice, HighWater)` 로 하면 닫히고 비용도 작습니다(`ExitState.HighWater` 는 양수로 검증됨, `exitpolicy/snapshot.go:314`). 채택하거나 고지 중 Manager가 정합니다.
5. **경고 줄 양과 내용 시험.**
   - 주기가 2초라(`exitloop.go:101`) 꼬리표 결함이 이어지면 포지션당 하루 최대 43,200줄입니다. 연속 구간마다 한 번만 내거나, 횟수 무제한을 명시해 수용합니다.
   - 경고에 가격·수량이 없고 `position_id` 가 가려지는지, 맞는·빈·모르는 꼬리표나 거른 경우에 경고가 없는지를 단언하는 시험이 없습니다(시험 4에 음성 단언 추가).

### 확인됨(문제없음)
- **거름 자리**: ObserveOnce AST 번들 B6(L567) 뒤 · B7(L575) 앞. 걸러진 포지션은 `cycle.Judged` · `giveback.judged` · `noteJudged` · `judge` 에 닿지 않습니다. judge AST(`ast-evidence/engine--ExitObserver_judge.ast.json`)의 B2 `noteHeldProposal`(1043), B3 `alertRefused`(1046), B5 재판정 표시(1060)를 건너뛰는 것도 `no_quote` 경로와 같은 종류라 새 위험이 아닙니다. 특히 재판정 기회가 소모되지 않아 개정 2 D8 원칙과도 맞습니다.
- **이중 집계 없음**: `noteUnobservedCause` 는 1회만 호출됩니다. `reportSourceAge` 는 판정된 포지션만 읽습니다. giveback 메모리 키는 전체 states 기준(`a218_giveback.go` `managedNow`)이라 걸러진 포지션의 키가 지워지지 않습니다. 추적 하한·고점은 judge 안에서만 갱신되므로 바뀌지 않습니다.
- **진입가 단위**: 편입 진입가는 편입 시점 관측가입니다(`journal/adoption.go:273,288`). 이 관측은 통화를 대조하는 `observeCandidates` 를 거치고, 전략 진입가는 지정가입니다. 즉 진입가는 시장 통화이고, 오래전 매입 원가가 아니라서 「편입 시점에 이미 −96%」 같은 경우는 생기지 않습니다.
- **해석 실패는 판정 쪽으로 갑니다**: `""` · `"1,000"` · `"-5"` · `"NaN"` 은 거르지 않습니다(실측). 예외는 Inf(P3-2).
- **브로커 호출 불변**: 거름은 소비 쪽이고 `observe` 는 필드 하나만 더합니다. `fakePrices.calls` 가 있어 시험 5c를 만들 수 있습니다.
- `adoptionCurrency` 는 시장 값을 정규화하고, 시장 값은 kr/us뿐입니다(r1 확인).
- `review.md` r1 처분 P2-1 · P2-2 · P3-1~6은 문서에 반영돼 있습니다. 예외는 위 P2-2(경고 위치가 design·FLM에 미반영)와 P3-3(M6 매핑)입니다.

### 확인하지 못한 것
- 20배 문턱의 근거 데이터: 저장소에 없습니다(evidence.md:141 자체가 그렇게 적음). 실제 일간·보유 기간 변동은 측정하지 않았습니다.
- `OpenRatchetState` 등이 진입가 Inf를 저장 시점에 거부하는지는 읽지 않았습니다(손상 행 외 도달 가능성 미확인).
- LADDER의 `HighWater` 의미가 P3-4 제안에 맞는지 상세 검증하지 않았습니다.
- Go 시험·게이트는 실행하지 않았습니다(구현 전 단계 — 실험은 독립 Go 스크립트 두 개뿐). 액면분할·병합으로 진입가와 시세 규모가 어긋나는 경우는 a222 이전부터 있던 문제라 범위 밖입니다.
- 실험 사본: `/tmp/claude-1000/-mnt-D-Axipient-workspace-TossOS/301659bc-5238-4fe8-bdaf-873fdfb91f01/scratchpad/a222-review-r2/` (`src/` = HEAD archive, `exp/main.go` = 경계, `exp2/main.go` = 시나리오 표).

`git -C /home/daniel/tossos-work/a222 status --short` 출력은 비어 있습니다(clean). worktree와 primary 저장소는 편집하지 않았습니다.
---

## Pre-Edit 선언 (tasks 2.1, 2026-12-04, freeze `99df104b4` 기준)

```text
Pre-Edit Gate:
- change id / task id: a222-exit-observation-checks-quote-currency / 2.1 (구현 3.1~4.2)
- 대상 심볼(패키지.함수):
  생산 — engine.ExitObserver.ObserveOnce(거름 갈래 1 · 경고 호출 1), engine.ExitObserver.observe(L948 리터럴 키 `Currency` 1).
  생산(함수 아님) — 타입 observedQuote 필드 `Currency`, 타입 ExitObserver 필드(경고 래치 map 1), exit_unobserved.go 원인 상수
  `unobservedQuoteCurrencyMismatch`, obs/event.go EventType 상수 1(`exit.quote_currency_mismatch`, normal), 새 파일
  internal/app/engine/exit_quote_currency.go(술어 · 십진 판독 · 경고 래치 — 새 함수).
  시험 — engine_test.fakePrices.Prices(L59 기본 꼬리표 → 숫자로만 된 기호 KRW · 그 밖 USD, 명시 맵 `currencies` 우선은 무편집).
  새 시험은 새 파일에만(internal/app/engine/a222_*_test.go).
- CodeGraph definition/callers/callees/impact: (primary checkout 색인, Go 소스 = base 412636f8d 바이트, 2026-12-04 조회)
  ObserveOnce 호출자 27(exitloop.go Run · tracer.go + 시험 19 파일), observe 호출자 1(ObserveOnce), observedQuote 참조 27
  (생산 생성 L948 1 곳 — edit-surface §3), ExitObserver 참조 40. 새 갈래는 쓰기 · 브로커 호출 0 — 호출 사슬 불변.
- CodeGraphContext 후보와 evidence reconciliation: not-applicable(CGC 미가동)
- 기존 동작 파악 근거: edit-surface.md §1~§5(AST 번들 · 소비자 전수 · 사본 실측), 1.4 pre-edit FLM/BTM 3 번들, 증거 evidence.md.
- Function Logic Map / Branch Test Map: analysis/function-logic/ 의 ObserveOnce · observe · fakePrices.Prices (편집 전 판).
  ObserveOnce FLM 의 경고 위치 문장을 「B7 통과 뒤 · cycle.Judged++(L581) 앞」으로 고침(r2 P2-2, gen_flm_preedit.py 재생성).
  고점 기준은 이미 실린 `state.state.HighWater` 를 읽을 뿐이라 새 기존 함수 편집 0 → 번들 추가 없음.
- upstream 상속 테스트 영향: yes — fakePrices 기본 꼬리표가 US 기호에서 KRW → USD. 실측(edit-surface §4.3): 표적 무태그 111 ·
  태그 64 PASS, 꼬리표 불일치 사건 0. 3.3 에서 engine 패키지 전체로 다시 잼.
- 실패 테스트 선행 작성: yes(3.1 RED — analysis/tdd/red.txt)
- 설정·DB·journal 변경과 rollback: 없음(schema 38 · config · 저널 무변). 롤백 = a222 배포 직전 이미지 핀(schema 38, 백업 복원 불필요) —
  꼬리표 무관 판정으로 돌아갈 뿐 저장 상태 호환 문제 없음(거른 주기는 아무것도 쓰지 않음).
- 안전 불변식 §0 위반 여부 검토: 통과(아래)
```

- **고점 기준 확인(Manager 지시 — LADDER · RATCHET 의 `ExitState.HighWater` 가 「관측 고점」인가): 맞음.**
  - 시작값: 둘 다 열 때 진입가(`exitpolicy/ladder.go:294` `HighWater: formatPrice(e)`, `ratchet.go:328` 같음 → `journal/exit_state.go:186` INSERT).
  - 갱신: 둘 다 「이전 고점과 이번 관측가 중 큰 값」(`ladder.go:351-361` · `ratchet.go:365-383` `probe := previousHigh; if observed > probe { probe = observed }` → `HighWater: formatPrice(probe)`),
    저장은 `recordExitJudgementTx` 가 낮아지는 값을 거부(`exit_state.go:524` `notBelow("high water", …)`). a217 재적용은 현재 고점을 그대로 씀(`journal/a217_reapply.go:76` · `positionpolicy/a217_reapply.go:148`).
  - 그래서 HighWater = max(진입가, 판정된 관측가들) — 판정을 거친 관측가만 들어가는 「관측 고점」. 고점 기준을 빼지 않음.
  - 한계(범위 밖 — Story limits 「이미 저장된 거짓 고점 정리」): a222 이전에 엇갈린 시세로 판정돼 이미 저장된 거짓 고점이 있으면 그 포지션의 US 위쪽 기준이 커져 거름이 약해짐(HEAD 보다 나빠지지는 않음).
    운영 저널 사본(Manager, design 근거): 158 행 중 고점/진입 > 3 은 0.
- **손절 관측을 끄지 않는 근거.**
  1. 방향 술어(r2 P2-1): KR · USD 꼬리표는 시세 < 진입가/20 일 때만, US · KRW 꼬리표는 시세 > max(진입가, 고점)×20 일 때만 거름. 반대 방향(꼬리표만 틀린 US 갭 하락 등)은 거르지 않음 → 그 주기 손절 판정 유지.
  2. 경계 배타 · 정확 비교(r2 P3-1): `math/big.Rat`. 입력은 먼저 기존 `riskcalc.CanonicalDecimal`(부호 · 숫자 · 점 하나만)로 판독 — 아래 「design 과 다른 점」.
  3. 판단 불가 = 거르지 않음(r2 P3-2): 진입가 · 시세가 유한 양수 십진이 아니면(빈 · 0 · 음수 · `abc` · `Inf` · `NaN` · 16진 · 지수 표기) 지금처럼 판정. 고점이 판독 불가면 진입가만 기준.
  4. 빈 · 모르는 꼬리표, 시장을 모르는 포지션은 거르지 않음(`adoptionCurrency` — `currencyFor` 를 쓰지 않음).
  5. 거른 포지션은 a090 미관측(원인 `quote_currency_mismatch`)에 들어감 — 지속되면 60 초 critical 알림 · 진입 강화(조용한 건너뛰기 없음).
  6. 경고(r2 P2-2 · P3-5): B7 통과 뒤 · `cycle.Judged++` 앞, 포지션별 연속 구간마다 한 번(메모리 래치), 필드 position_id · market · currency 만. 판정 순서 · 결과에는 영향 없음(로그만).
- **토글 무관 동작 변화**: 토글 OFF · ON 모두 — 오규모 방향의 엇갈린 꼬리표 시세 주기는 판정 대신 미관측. 그 밖 시세의 판정 결과는 HEAD 와 같고, 꼬리표만 엇갈린 시세에는 경고 줄이 추가됨.
- **스키마 · 마이그레이션**: 없음.
- **금지 유지**: 실계좌 주문 · 실 시세 API 자동 시험 0, 합성 값만, 운영 config · 저널 · 콘솔 접근 0, 새 가드 · 정책은 design 범위 밖 0.
- **design 과 다른 점(문서 무편집 — 보고)**: design D1 「`SetString` 이 `Inf` · `NaN` · 16진을 거부」 중 16진은 사실이 아님.
  실측(go1.26.5, `analysis/experiments/preedit-ratprobe.go.txt` · 원문 `preedit-ratprobe.txt`): `new(big.Rat).SetString` 은 `"0x10"`→16 · `"0x1p4"`→16 · `"0b101"`→5 · `"1/20"` · `"1e3"` · `"1_000"`→1000 을 받고,
  `"Inf"` · `"+Inf"` · `"NaN"` · `"abc"` · `""` · `" 100"` · `"1,000"` 만 거부. 그래서 술어는 저장소 관례대로 먼저 `riskcalc.CanonicalDecimal`(부호 · 숫자 · 점 하나만 — `exitpolicy/decimal.go` 머리 주석과 같은 규칙)로
  평범한 십진만 받고, 비교만 `big.Rat` 으로 함. 결론(유한 양수 십진만 판단 가능)은 design 과 같음.

## 구현 적대 리뷰 · 처분 (tasks 4.3, HEAD 6fbab530b 리뷰 — BLOCKER 0 · P1 0 · P2 1 · P3 5, Manager 처분)

수리 커밋은 모두 `b627e00b0`(검증 산출물 `10042732b`). 변이 원장 `analysis/mutation/ledger.md` — M1~M20 재실행 + N 변이, CAUGHT 29 · SURVIVED 0.

| 지적 | 처분 | 수리(`b627e00b0`) | 잡은 시험 · 변이 |
|---|---|---|---|
| P2-1 거름 갈래 `continue`→`break` 변이가 스위트 통과(같은 주기 다른 포지션 손절 소실) | 수리 | 거른 포지션 + 보호선 아래 포지션, 거르는 쪽을 바꿔 두 순서 모두 같은 주기 매도 1 · Judged 1 · Unobserved 1 단언 | `TestA222FilteredPositionDoesNotBlockAnotherStop` — N1 CAUGHT(이 시험 하나) |
| P3-1 KR 은 고점을 보지 않음이 고정 안 됨 | 수리 | 술어 표 행 `{"USD","kr","1000","100000","4000", TagOnly}` | `TestA222QuoteCurrencyCheckTable` — N7 CAUGHT |
| P3-2 거름 자리(B6 뒤 · quoteUsable 앞)가 고정 안 됨 | 수리 | 만료 + 오규모 시세의 원인이 `quote_currency_mismatch` 임을 단언 | `TestA222AnExpiredMisScaledQuoteIsCausedByTheCurrency` — N4 CAUGHT |
| P3-3 경고 currency · market 정규화가 고정 안 됨 | 수리 | 꼬리표 `" krw "` · 저장 market `" US "` 행, 경고 currency == "KRW" · market == "us" 단언 | `TestA222TagOnlyMismatchIsJudgedAndWarned` — N2 · N8 CAUGHT |
| P3-4 경고 래치 map 이 정리되지 않음(latch prune) | 수리 | `pruneQuoteCurrencyWarned` — 이번 주기 a090 held 밖 id 삭제(형제 래치 `reportSourceAge` 와 같은 기준), ObserveOnce 의 `reportSourceAge` 앞 호출 한 줄(분기 없음), ObserveOnce 번들 재생성 | `TestA222ClosedPositionLeavesTheQuoteCurrencyLatch` — N9(호출 삭제) · N10(held 무시) CAUGHT |
| P3-5 원인 상수가 원인 목록 밖(상수 이동) | 수리 | `unobservedQuoteCurrencyMismatch` 를 `exit_unobserved.go` 원인 const 블록으로 이동(기존 줄 정렬 무편집, quote_expired 주석 B7→B8). 값 무변 | 행동 무변 — 원인 문자열을 문자로 고정한 a222 시험 전부(`a222Cause`) · 빌드. proposal Impact 는 Manager `146bceede` |
| P3-5 Story acceptance[0] 이 방향 술어와 다름(Story) | 수리 | `STORY-TOS-a222.yaml` acceptance[0] 을 spec 방향 술어 문구로(KR · USD 1/20 미만, US · KRW max(진입가, 고점) 20 배 초과, 배타, 정확한 십진) | `generate_master_tracker.py` 재생성 diff 0 · `--check` rc 0 |

## gstack 리뷰 (HEAD 10042732b) — PASS(P1 0 · P2 0 · P3 3 · ADVISORY 5), Manager 처분

| 지적 | 처분 |
|---|---|
| P3-1 KR · 꼬리표만 USD 로 굳은 결함 중 실제 −95% 초과 하락이면 MisScaled 로 걸러져 손절 판정이 멈춤 | 수용 · 고지 — proposal 「범위 밖 · 고지」 문장 추가, `issues.md` |
| P3-2 래치가 position id 만 키로 쓰고 InstanceSeq 를 보지 않음, 정리가 `len(states)==0` 조기 반환 · 주기 사이 재개 때 빠짐 | 수용 · 고지 — 영향은 로그 경고 한 줄 누락뿐, 판정과 무관. 형제 래치 `sourceAge` 와 같은 규칙이고, 고치면 ObserveOnce 번들 · 변이를 다시 만들어야 함. `issues.md` |
| P3-3 구현 리뷰 처분 기록이 review.md 에 없음 | 수리 — 위 「구현 적대 리뷰 · 처분」 절 |
| ADVISORY-1 design D1 의 분기 번호가 편집 전 번호 | design 「결정」 머리 주석 |
| ADVISORY-2 · 3 · 5 | `issues.md` |
| ADVISORY-4 토글 없이 OFF 동작이 바뀜 | 수용 — proposal Impact 에 명시, 사용자 「모두 다 진행」(US 통화 후보 포함, 2026-12-04)이 덮음 |

- 게이트 편집: 없음(a222 diff 에 `tools/` · Makefile · CI 편집 0) — 처분 대상 없음.

