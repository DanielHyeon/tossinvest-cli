# a219 proposal-freeze 적대 리뷰 — 1회차

대상: `/home/daniel/tossos-work/a219` HEAD `66bb50a2d`(base `2a7fa2cad`). 읽은 것: proposal · design · specs/exit-policy · tasks · analysis/evidence.md · ast-evidence/branch-lines.txt,
a218 archive design · review, `a218_trailing_floor.go` · `a218_giveback.go` · `exitloop.go`(ObserveOnce 515-594 · workingSet 759-774 · judge 1034-1081 · breakEven 1090-1100 · sellIntent),
`costs.go`(DefaultModel · BreakEvenSellPriceWithFloor), `exitpolicy` ScaledPrice · formatPrice, a163 pin, a218 내부 시험, main spec L1194-1250.

실험(작업 트리 무편집, `go test -overlay` + 스크래치 GOCACHE, `GOFLAGS=-trimpath`): 탐침 `scratchpad/probe/a219_rev_probe_test.go`, rc 0.
`openspec archive` 를 스크래치 사본에서 돌려 delta 적용 결과를 main spec 과 diff(아래 5). 실행 뒤 `git status` 에 내 흔적 없음
(보이는 untracked `analysis/experiments/doc-comment-range.txt` · `analysis/harness/` 는 다른 에이전트 것).

판정 요약: **freeze after fixes** — P0/P1 없음. 문서가 구현 가능성과 「여유」의 뜻을 정확히 말하지 않는 P2 셋.

---

## P2-1 본전을 눌림 기록 경로로 넘기는 설계(D2)는 적힌 그대로는 구현할 수 없다 — 확인함

design D2: 「판정 진입 자리에서 모으는 `givebackCycle.judged` 항목에 그 판정이 쓴 본전을 함께 담아 … 새 계산 · 새 브로커 호출 없음」.

- 판정 진입 자리는 `ObserveOnce` L582 `giveback.judged[state.position.ID] = quote` 이고 `o.judge` 호출(L584) **앞**이다. 본전은 judge 안 L1067
  (`noteHeldProposal` · `identityErr` · `reJudge` stamp 실패 세 조기 반환 **뒤**)에서야 생긴다. 그 자리에는 「그 판정이 쓴 본전」이 없다.
- 구현 방법은 셋뿐이고 각각 design 문장 하나를 깨뜨린다.
  - (a) judge 가 본전을 cycle 로 돌려씀 → judge 본문 변경. judge 는 a163 렌더 해시 핀(`a163_judgement_pin_test.go:53`)이다. 재핀 · judge FLM 이 필요하다.
    조기 반환 주기(noteHeldProposal=true 등)에는 본전이 빈 채로 남는다. 그러면 KR 은 기록되는데(현재 동작) US 는 안 되는 비대칭이 생기고, 「같은 무장 판정」과도 어긋난다.
  - (b) ObserveOnce 에서 `o.breakEven(state)` 를 한 번 더 부름 → 「새 계산 없음」은 거짓이 되고 ObserveOnce FLM 도 필요하다.
  - (c) `recordGivebackMarks` 가 US 포지션에만 `o.breakEven(m)` 을 부름. 입력(`position.Market` · `position.Quantity` · `state.EntryPrice`)이 judge 의 m 과
    같다. workingSet(exitloop.go:762-768)과 `dropBreachedAdmittedFloor`(a218_trailing_floor.go:60-62)는 Baseline · 울타리만 바꾸기 때문이다.
    Costs 는 순수 함수라 값도 같다. 가장 작고 정확하지만 문구상 「새 계산」이다.
- `judged` 를 `map[string]observedQuote` 에서 구조체로 바꾸면 a218 시험 고정물 4곳(a218_trailing_floor_internal_test.go:295 · 324 · 400-402 · 440)을 고쳐야 한다.
  `givebackMarksFor` 시그니처가 바뀌면 L125 · L128 도 고쳐야 한다. 그러면 design D3 · 시험 8 「a218 시험 전부 무수정 통과」와 모순이다.
- **KR 바이트 동일의 실제 조건**: 기존 KR 기록 시험 고정물은 `Costs` 없이(영값 Model) ExitObserver 를 만든다. 영값 Model 의 US 본전은 오류 없이 `"100"`(= 진입가)이다(탐침).
  본전을 KR 에서도 계산하거나 요구하게 만들면 KR 기록 결과가 Costs 에 묶인다. 「US 일 때만 본전을 보고, 본전 오류 · 빈 값이면 US 만 무장 안 함」을 design 에 못 박아야 한다.
- 수리: D2 에서 하나를 고르고(권고 (c)) 「새 계산 없음」 · 「무수정」 문구를 실제와 맞춘다. 예: 「KR 단언 무수정, 호출 인자만 추가」.
  1.3 으로 미뤘지만 이 선택이 KR 불변 주장과 시험 8 의 진위를 결정하므로 freeze 전에 정해야 한다.

## P2-2 「0.7% 여유」는 watermark 와 본전의 거리이지 관측가와 본전의 거리가 아니다 — 확인함(식 · 탐침), 빈도는 추정

proposal 「남은 문제」는 문제를 **관측가** 틈(탐침 0.002%, 「한 틱 되돌림에 본전 매도」)으로 적었다. 사용자 결정 「1」은 그것의 해법으로 읽힌다.
그러나 새 무장식은 `watermark ≥ BE × 1.007` 이고, 하한 = max(BE, wm × 0.98) 은 「< 관측가」만 요구한다. 관측가가 BE 를 겨우 넘어도 wm 이 과거에 BE × 1.007 을 넘었으면 BE 가 커밋된다.

탐침(현재 HEAD 식, 진입 100, US 본전 102.12335692618807, 무장선 102.83822042467138649):
- 저장 고점 103.5 · 관측가 102.1240 → US 무장 참, 보호선 95 → **102.12335692618807**(틈 0.00064 USD ≈ 0.0006%).
- 저장 고점 102.84 · 관측가 102.13 → 같은 결과.

이렇게 되는 경로(코드상 전부 가능):
1. **배포 순간**: 이미 열린 US 포지션(proposal 「현재 LADDER 1」)의 저장 HighWater 가 +2.84% 이상이고 지금 관측가가 BE 바로 위인 경우.
2. 얇은 시간외 체결 한 번이 wm 을 무장선 위로 올린 경우.
3. 무장 주기에 하한이 양보한 경우. 양보 사유는 D3 발의 · 복구 충돌 · 재판정 · 거절 · 시세 만료이고, 그 뒤 관측가가 BE 근처로 내려온다.

이것은 a218 KR 도 같은 성질이고 보호선은 오르기만 한다. 안전 불변식 위반은 아니다(보수 방향).
하지만 proposal · design U2 의 「KR 의 무장 시 틈(≈ 0.7%)과 같은 수준」은 무엇과 무엇 사이의 틈인지 말하지 않는다. 그래서 사용자 결정 「1」이 관측가 틈 0 문제를 없앤다고 오해하게 한다.

수리:
- design D2 · D4 에 「여유는 고점 기준. 단조 상승 경로에서는 첫 커밋 때 관측가−BE ≈ 0.7%. 고점이 과거 · 튄 값이면 0 에 가까울 수 있음」을 적는다.
- 위 경로 1을 시험으로 고정한다(우연이 아닌 알려진 동작으로).
- 배포 전에 Manager 가 열린 US 포지션의 저장 고점과 BE × 1.007 · 현재가 위치를 직접 확인하고(Manager 전용 읽기), 배포 즉시 BE 하한이 붙는지 사용자 고지에 넣는다.
- 새 가드는 제안하지 않는다.

## P2-3 정규장 밖 세션의 **매도** 노출이 D4 고지에서 빠졌다 — 추정(브로커 동작 미측정), 코드 사실은 확인함

D4 는 「얇은 시간외 시세가 고점을 올릴 수 있다」만 적는다. evidence Q3 가 확인한 나머지 절반도 있다.
루프는 24시간 돌고 세션 게이트가 없다(Run B1-B3, judge · observe 무분기). 그래서 데이 · 프리 · 애프터 세션의 체결가가 하한(고점 −2% 또는 BE)을 깨면 그 세션에서 **전량 보호 매도**를 낸다.
US 청산 지정가는 그때의 관측가다(`exitLimitPrice` B1 → `exitFallbackLimit`). 브로커가 그 세션 주문을 받는지 · 거절하는지 · 거절 뒤 엔진 상태가 어떻게 되는지는 미측정이다
(`docs/operations.md:347-351`, `internal/verifylive/hours.go:133-135`).
기존 US 손절도 같은 노출이다. 다만 하한은 고점 2% 아래에 붙으므로 시간외 발의 빈도가 크게 늘어난다.
수리: D4 · 사용자 고지에 「시간외 세션 매도 발의 · 브로커 처리 미측정」 한 줄을 넣는다. 코드 변경은 요구하지 않는다(세션 거르기는 범위 밖으로 명시됨).

---

## P3

- **P3-1 영값 Costs 고정물은 US 여유를 공허하게 만든다 — 확인함.** `costs.Model{}` 의 US 본전은 진입가 그대로다(탐침 `"100"`, 오류 없음).
  그러면 BE × 1.007 = 진입 × 1.007 < 진입 × 1.012 라 여유 조건이 묶이지 않는다. a218 내부 시험은 `ExitObserver{opts: {TrailingFloor: true}}`(Costs 없음)를 쓴다.
  P2-1 (c)처럼 기록 쪽이 `o.breakEven` 을 부르면, 그 고정물을 베낀 US 기록 시험(시험 1 · 6)은 「US 여유 제거」 변이를 못 잡는다.
  US 시험은 `costs.DefaultModel()` 을 주입하고 본전 값을 양성 대조로 단언해야 한다.
- **P3-2 동등 변이 미선언 — 확인함(산술).** DefaultModel 에서 US 의 BE × 1.007 = 진입 × 1.02838 > 진입 × 1.012 라 US 의 `진입 × 1.012` 항 제거는 동등 변이다.
  원장에 동등으로 적거나, 낮은 요율 Model(`costs.NewModel`)로 그 항이 묶이는 경우를 하나 둔다.
- **P3-3 시험 10 뒤집기 고정물의 함정 — 확인함(탐침).** `TestA218OnlyAToggledKRJudgementTakesTheFloor` 의 `us` 경우는 **KR 본전**(L97 `a218BreakEven(..., costs.MarketKR)`)을 US 포지션에 넣는다.
  그대로 뒤집으면 US 포지션에 70658(×0.98)을 고정하게 된다. US 본전이면 무장선 71986.75 < 72100 이고 하한 = **71486.34984833165**(본전)이다. 본전을 US 로 바꿔 단언해야 한다.
- **P3-4 한 주기에 KR · US 가 섞인 경우의 시험 · 변이가 없다.** 본전이 포지션마다 다르다(KR ×1.00502 · US ×1.02123).
  기록 경로가 다른 포지션의 본전을 쓰는 변이(맵 키 · 루프 변수)를 잡을 시험이 목록에 없다.
- **P3-5 「여유를 KR 에도 적용」 변이는 0.0055% 창에서만 잡힌다 — 확인함(산술).** KR BE × 1.007 = 진입 × 1.012055 이다.
  `a218_trailing_floor_test.go:80` 의 정확히 +1.20% 경계 시험이 유지돼야 잡히고, +1.21% 이상 고정물로는 생존한다. 시험 8 에 「정확히 +1.200% 에서 KR 무장」을 명시한다.
- **P3-6 운영자에게 보이는 문구가 KR 한정으로 남는다 — 확인함.**
  - 운영자 문구: `schemas/config.schema.json:116` 「For KR positions only …」.
  - 코드 주석: `internal/config/engine.go:69`, `internal/audit/audit.go:114`, `exitloop.go:265 · 1072`, `exitwiring.go:362`, `a218_trailing_floor.go:3 · 66` 및 `a218_giveback.go:5 · 34` 의 doc 주석.
  - spec: `openspec/specs/common-exit-policy/spec.md` L46 · L56 「KR 추적 하한」.
  - proposal 이 고칠지 말지 결정하지 않았다. judge · Context.ExitObserver 본문 주석을 고치면 gate ⑤ 가 그 함수 FLM 을 요구한다(evidence Q1). 고칠 범위를 tasks 에 정한다.
- **P3-7 범위가 넓어진 사실이 audit 에 남지 않는다.** 토글 값은 이미 참이라 a218 의 「값이 바뀐 기동에만 한 행」 audit 이 생기지 않는다. US 적용 시작은 이미지 교체 기록에만 남는다.
  배포 기록(5.2)에 「이 이미지부터 US 포함」을 적는다. US 만 끄려면 이미지 롤백뿐이고 토글을 끄면 KR 도 꺼진다. proposal 에 롤백 문장은 있으나 이 비대칭은 없다.
- **P3-8 spec 시나리오 「US 무장」 전제 누락.** 「트리거 경계」에는 있는 「비용 포함 본전이 현재 보호선보다 높다」가 빠졌다. 토글 참은 본문에 있다.
- **P3-9 비교 기준 계산의 순환.** 시험 2 의 「정확히 BE × 1.007」을 생산 `ScaledPrice` 로 만들면 그 함수 결함을 못 잡는다. 문자열 리터럴(예 `102.83822042467138649`)이나 `big.Rat` 독립 계산으로 기대값을 쓴다.

## 공격 항목별 확인 결과(결함 아님)

1. 무장식 수치 — 확인함.
   - US BE = 진입 × 1.0212335692618806(수량 무관, 탐침 일치). × 1.007 = 1.028382204…, BE / 0.98 = 1.042075070…, 모두 design 수치와 일치한다.
   - BE 는 `FormatFloat('f', -1)` 라 지수 표기가 없다. `ScaledPrice(BE, "1.007")` 은 종결 소수라 정확 표기다(`102.83822042467138649`).
   - `CompareDecimal` 은 문자열 자릿수 비교라 1달러 미만 · 센트에서도 정확하다.
   - floor 경로에서 BE 가 비거나 오류인 경우: judge B6 가 먼저 `alertRefused` 후 반환하므로 overlay 에 오지 않는다. 기록 경로는 P2-1 의 선택에 달렸다.
     빈 문자열은 `parseRat` B1 오류로 이어진다. 이를 「무장 안 함」으로 처리하면 크래시 경로는 없다.
2. KR 바이트 동일 — 반올림 · 비교 순서는 바뀌지 않는다(KR 식 그대로, `ParseMarket` 은 KR · US 외에는 오류라 B2 수리 = `err != nil` 만 남김).
   KR 동일성을 흔들 수 있는 것은 P2-1 의 본전 전달 방식 하나뿐이다.
3. 첫 하한 여유 — P2-2.
4. US 노출.
   - 세션: P2-3.
   - 통화: `observe` 가 `q.Currency` 를 안 본다. 단위가 틀린 시세가 와도 결정 ② 「하한 < 관측가」와 다음 주기 정상가 때문에 하한이 정상가를 깨는 일은 없다
     (하한 ≥ 정상가면 미적용). 대신 그 포지션의 하한이 영구히 무력해지는 쪽이라 새 손실 경로는 아니다(추정, 기존 고점 갱신 동작).
   - RATCHET US: D3 경로는 시장 무관이다. 레벨 BE 와 하한 BE 가 같은 `breakEven` 값이다(확인함).
   - 편입 진입가 = 편입 관측가: KR D8 과 같다. 고지는 이미 있다.
   - 주문가: US 청산 지정가 = 관측가이고, 15자리 BE 문자열은 주문가로 쓰이지 않는다(sellIntent 의 Baseline 대체는 관측가가 비었을 때뿐인데 judge 는 빈 관측가로 오지 않는다).
5. spec delta — 스크래치 사본에서 `openspec archive` 실행 결과 「~ 2 modified, → 1 renamed」로 적용됐다.
   - main spec diff 는 의도대로다(헤더 이름 변경, 본문 MUST NOT US 삭제, 「고점 추적」에 KR 명시, 「US 포지션」 교체, 「US 무장」 · 「US 무장 전」 추가).
   - `openspec validate --specs --strict` 는 적용 전후 같다(1 passed / 41 failed — 기존 부채).
   - 「추적 하한은 손절을 늦추거나 일괄 매도를 만들지 않는다」 · 「추적 하한 토글」은 시장 무관 문장이라 US 에도 참이다.
6. 시험 · 변이 목록 — P3-1~P3-5, P3-9.

## 판정

**freeze after fixes** — P2-1(본전 전달 자리 결정 + 「무수정 · 새 계산 없음」 문구 정정 + KR 은 본전 미참조 명시), P2-2(여유의 정확한 정의와 배포 순간 경우의 고지 · 시험),
P2-3(시간외 매도 노출 고지)을 문서에서 고친 뒤 freeze. 재설계는 불필요하다.
