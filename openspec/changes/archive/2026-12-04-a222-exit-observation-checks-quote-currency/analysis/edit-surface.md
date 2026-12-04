# a222 편집 표면(tasks 1.3)

- 기준: worktree `feat/a222-exit-observation-checks-quote-currency`, HEAD `fa94fd271`(freeze 리뷰 1회차 처분 — design C1′). Go 소스 = base `412636f8d` 와 같은 바이트(`git diff --quiet 412636f8d HEAD -- '*.go'` rc 0 — base 뒤 커밋은 문서뿐).
- 줄 번호는 전부 그 소스. 분기 번호는 이번 1.4 번들의 `ast.json`(`analysis/function-logic/*/ast.json`, tools/logic-map 산출물 — 1.1 `ast-evidence/` 와 `source_sha256` 같음 `4d7dd7832ada25a3…`).
- 검색: 문자열 · 정규식은 `rg`(archive 제외 전 저장소), 호출 관계는 CodeGraph(`codegraph_explore` — primary checkout 색인, Go 소스 동일)로 교차 확인. 운영 config · 저널 · 콘솔은 읽지 않았다.
- 실측: 스크래치 worktree(`/home/daniel/tossos-work/a222-scratch`, `7240183ec` detached, Go 소스 동일)에 design 모양 수리를 넣고 표적 시험만 돌림 — 두 판:
  - 판 1(design C1, freeze 전): 술어 = 꼬리표 불일치만(`adoptionCurrency`), D4 = 숫자 없는 기호 → USD. `experiments/edit-surface-scratch-c1-d4.diff` · `edit-surface-scratch-predicate-c1.go.txt` · 원문 `edit-surface-targeted-c1-{untagged,tagged}.txt`.
  - 판 2(design C1′, `fa94fd271`): 술어 = 꼬리표 불일치 AND 진입가 대비 1/20 미만 · 20 배 초과(진입가 판단 불가면 안 거름), 꼬리표 불일치 사건마다 `A222_TRACE` 파일에 한 줄(스크래치 전용 계측), D4 = 숫자로만 된 기호 → KRW · 그 밖 → USD · `currencies` 지정 우선. `experiments/edit-surface-scratch-c1prime-d4.diff` · `edit-surface-scratch-predicate-c1prime.go.txt` · 원문 `edit-surface-targeted-c1prime-{untagged,tagged}.txt` · 양성 대조 `edit-surface-trace-control-probe.txt`.
  - 생산 코드 · 시험은 이 worktree 에서 편집하지 않음.

## 결론

| 항목 | 판정 |
|---|---|
| §1 D1 거름 자리 | **`ObserveOnce` B6(L567, `!ok` → `no_quote`) 의 `continue` 뒤 · B7(L575, `!o.quoteUsable(quote)`) 앞.** 시세 · 포지션 시장 · 진입가가 함께 손에 있는 첫 자리. `observe` 안은 시장 · 진입가를 모르고, B8 EvidenceInvalid 재시도를 열 수 있어 안 됨. |
| §1 (가) 진입가 출처 | **`state.state.EntryPrice`**(`managed.state` = `journal.ExitState`, exit_state.go L108) — `workingSet` 이 이미 읽어 `managed` 에 실음(exitloop.go L770-774 · 격리 행 L707 · L718 · L754). **새 저널 읽기 0 → 정지 사유 없음.** |
| §1 (나) 경고 로그 | 기존 로거 **`o.opts.UnobservedLog`**(생산 = 엔진 로거, cmd/tossctl/engine.go L684; 계좌 없는 필드만 쓰는 a090 전용 싱크, nil 이면 버림). 형식: `Warn(<새 EventType>, "position_id", id, "market", 시장, "currency", 정규화 꼬리표, obs.FieldDetail, 고정 문장)`. 새 이벤트 타입 상수 1 이 `internal/obs/event.go` 에 필요 — **design Impact 파일 목록 밖(다른 점 2)**. 기존 함수 편집 0. |
| §2 D2 원인 문자열 소비자 | **닫힌 enum · 스키마 CHECK · 골든 고정 0 → 정지 사유 없음.** 원인 값은 자유 문자열로 a090 로그 줄 `cause` 필드 · critical 알림 본문 · payload(`alert_outbox` TEXT, CHECK 없음)로만 흐름. 콘솔 · 골든 · spec 문자열 0. 기존 원인 값 단언 시험 5 자리는 값 불변. |
| §3 `observedQuote` | 생산 생성 1 자리(L948), 소비 함수 14 — 구조체 전체를 해시 · 비교하는 소비자 0(observation id 는 명시 필드만). 시험 리터럴 전부 키 지정. census 2 개(a111 · a163) 영향 0. |
| §4 `fakePrices` 꼬리표 의존 · D4 뒤 깨질 시험 | 꼬리표에 기대는 시험 = 증거 C1 전체 engine 실측의 **8**(전부 a219, US 기호에 기본 `KRW`). 판 1 · 판 2 모두 그 8 포함 표적 무태그 111 · 태그 64 **PASS, FAIL 0**. 판 2 계측: 표적 175 시험에서 꼬리표 불일치 사건 **0**(양성 대조 탐침은 12). **D4 뒤 깨질 기존 시험 0**(실측 범위 §4.3). |
| §4 (다) D4 명시 맵 | 명시 맵은 **이미 있음** — `fakePrices.currencies`(exitloop_test.go L44, 지정 우선 B4 L60-62), 채우는 자리 `driverHarness.holdsMarket`(reconcileloop_test.go L193-203). D4 = 맵에 없을 때의 기본값(L59)만 규칙으로 바꿈 + 규칙 고정 시험(새 시험 함수). 새 필드 불요. |
| §5 편집할 기존 함수 | `ExitObserver.ObserveOnce` · `ExitObserver.observe` · `fakePrices.Prices` **셋뿐**(C1′ 로 늘지 않음). 원인 상수 · 이벤트 타입 상수(const) · `observedQuote`(타입) · 술어 · 경고 헬퍼(새 함수)는 gate ⑤ 의 「수정된 기존 함수」 아님. 1.4 번들 = 이 셋. |

## §1 D1 — 거름 자리(AST)

`ExitObserver.ObserveOnce` 번들 `ast.json`(L515-594) 의 분기 열거:

| 분기 | 줄 | 조건 | 이 자리에서 아는 것 |
|---|---|---|---|
| B1 | 528 | `o.opts.SLO != nil && o.opts.SLO.FillDetectionBehind()` → return 534 | 포지션 · 시세 둘 다 없음 |
| B2 · B3 | 538 · 543 | `workingSet` 오류 → return 540 / 빈 목록 → return 553 | 포지션(시장 · exit 상태 포함)만 |
| B4 | 556 | `observe` 오류 → return 559 | 포지션만(시세 없음) |
| B5 | 565 | `for _, state := range states` | `state.position.Market` · `state.state.EntryPrice` |
| B6 | 567 | `!ok`(기호로 찾은 시세 없음) → `noteUnobservedCause(no_quote)` · continue | 시세 없음 |
| — | 573/575 사이 | (새 갈래 자리) | **시세(`quote.Price` · D3 `quote.Currency`) + 포지션 시장 + 진입가 — 셋이 함께 있는 첫 자리** |
| B7 | 575 | `!o.quoteUsable(quote)` → `noteUnobservedCause(quote_expired)` · continue | 시세 · 시장 · 시계 |
| — | 581-583 | `cycle.Judged++` · `giveback.judged[id] = quote` · `noteJudged` | 판정 진입 |
| B8 | 584 | `o.judge(...)` 오류 → 첫 오류 보존 | — |

`observe`(번들 L915-986)는 `symbols []string` 만 받아 시장 · 진입가를 모르고, 응답 순회(B3 L935) 안에서 거르면 유일 관리 기호가 걸러질 때 `len(next) == 0` → B8 L951 `execgw.NewEvidenceInvalidError` 가 되어 `Retrier.Query`(L919) 의 재시도 규칙으로 들어간다 — 브로커 호출이 늘 수 있어 spec 「브로커 호출을 더해서는 안 된다」 와 부딪친다. 그래서 거름은 소비 쪽(`ObserveOnce`)이다(재시도 횟수는 재지 않음).

**B7 앞 · 뒤 중 앞을 고른 이유.**
1. 두 검사 모두 쓰기 · 브로커 호출이 없다(B7 `quoteUsable` L1265-1274 는 시계 읽기 둘, 술어는 문자열 · 숫자 비교). 순서가 바꾸는 것은 **「거를 시세인데 임대도 끝난」 경우의 원인 표기**뿐이고, a090 집계는 원인과 무관하게 센다(exit_unobserved.go L185 `cycle.Unobserved++` 가 원인 읽기 L186 앞). 안전 차이 0.
2. 앞이면 원인은 `quote_currency_mismatch`(시세 내용의 성질 — 다음 주기에 같은 시세가 오면 다시 걸림), 뒤면 `quote_expired`(이번 묶음의 시간 성질). 반복 원인을 운영자가 보려면 앞이 맞다.
3. B7 은 판정 진입(L581-584) 바로 앞의 임대 확인이다(`judge` B1 L1036 이 다시 확인). 내용 검사를 그 사이에 끼우지 않으면 「시간 검사는 판정 직전」 모양이 남는다.
4. 증거 단계 탐침 · 후보 회귀(`experiments/candidate-common.diff`)와 이번 판 1 · 판 2 가 정확히 이 자리였다.

**C1′ 의 경고 갈래에 대한 주의(리뷰 참고 — 문서 무편집).** 같은 자리에서 「꼬리표만 엇갈림(규모 맞음 · 진입가 판단 불가)」 경고를 내면, 그 시세가 바로 뒤 B7 에서 임대 만료로 거부될 때도 경고 줄이 남는다(판정은 안 됨). spec 은 「꼬리표만 엇갈린 시세로 **판정할 때** 경고」 라 적었다. 임대가 같은 주기 안에 끝나는 경우만 해당하는 드문 모양이고 경고 줄은 시세의 성질을 적을 뿐이라 안전 영향은 없다. 줄을 판정에 정확히 맞추려면 경고만 B7 뒤(L581 앞)로 옮기면 되지만 술어를 두 자리에서 읽게 된다 — 구현 · Manager 선택.

거른 포지션은 L581-583 에 닿지 않으므로 `cycle.Judged` · `giveback.judged` · `noteJudged` 에 들어가지 않는다(design D2 를 자리가 저절로 만족). 자리가 만드는 그 밖의 결과(편집 없음):
- `cycle.Observed = len(quotes)`(L563)는 거른 시세도 센다 — 「가격이 돌아온 기호 수」 뜻 그대로.
- 계정 두절 시계(L561-562)는 `observe` 가 성공하면 리셋된다. 모든 시세가 걸러져도 계정 사다리는 안 울리고 포지션 단위 a090(spec L510)이 울린다 — spec 「보유 종목이 하나도 응답하지 않은 주기」 는 `observe` 오류(B4) 경로라 이 경우 아님. delta spec 「엇갈림이 계속된다」 와 맞음.
- `reportSourceAge`(L590)는 판정된 포지션만 읽는다(exit_source_age.go L100-103 `tally.judged`) — 거른 포지션 제외, 편집 불요.

### (가) 진입가를 어디서 읽나

- `ObserveOnce` 의 `state` 는 `managed`(exitloop.go L597-) 이고 `state.state` 가 `journal.ExitState` — `EntryPrice string`(exit_state.go L106-108 「position's cost basis」). 같은 필드를 판정 경로가 이미 씀: `breakEven` L1099 · `judgeRatchet` L1123 · `judgeLadder` L1186 · `ladderLock` L1334 · a218 `trailingFloorWatermark` a218_trailing_floor.go L129.
- `workingSet`(L620-)이 모든 `managed` 에 `state` 를 채움: 정상 행 L770-774, 격리 · 거부 행 L707 · L718 · L754(그 행들도 순회에 들어와 `judge` 가 거부함 — 그 행의 `EntryPrice` 가 비면 술어는 「판단 불가」 로 안 거름).
- **새 저널 읽기 · 새 브로커 호출 0.** 시세 숫자는 `quote.Price`(L948 `decimalOf(q.Last)` 십진 문자열). 둘 다 문자열이라 술어는 파싱이 필요 — 기존 `floatOf(field, s)`(L2115-2121, `strconv.ParseFloat` + 오류) 또는 같은 표준 함수. 파싱 실패 · 0 이하 = 판단 불가 = 안 거름(design 5d · M9).
- 판 2 실측 술어는 `strconv.ParseFloat` 로 진입가 · 시세를 읽어 `p < ref/20 || p > ref*20` 를 씀(경계 등호는 design M8 이 시험으로 정함).

### (나) 경고 로그 — 로거 · 형식

관측자 로거 필드(exitloop.go L196-271): `Log`(생산 nil — 「기존 줄이 계좌 원문을 실음」, L229 주석 · cmd/tossctl/engine.go L683), `UnobservedLog`(a090, 생산 = 엔진 로거 engine.go L684), `ZeroFloorLog` · `GivebackLog`(exitwiring.go L366-368 `c.Log`), `ExitOrderLog`, `SourceAgeLog`. 각 기능이 「계좌 없는 필드만 쓰는 전용 싱크 + 자기 이벤트 타입」 을 갖는 것이 관례다.

| 선택지 | 판정 |
|---|---|
| `Log` | 생산 nil → 줄이 안 남음. 탈락 |
| `UnobservedLog` + 기존 `exit.position_unobserved` | 판정된 포지션을 「미관측」 이벤트로 적음 — 운영자 집계(a090 시작 · 해제 줄)를 흐림. 탈락 |
| **`UnobservedLog` + 새 `EventType` `exit.quote_currency_mismatch`(normal — `criticalEvents` 에 안 넣음)** | **추천.** 같은 관측 품질 계열 · 생산 배선 있음 · nil 이면 버림(a090 관례 `logUnobserved` L310-319 와 같은 nil 처리). 등급은 normal — 판정은 계속되므로 보호 상실이 아님(obs/event.go exit 계열 규칙 L195-200) |
| `SourceAgeLog` | 보고 토글(`SourceAgeReport`)과 묶인 a163 싱크라 토글 OFF 면 의미가 섞임. 탈락 |

형식(design D1 「포지션 id · 시장 · 꼬리표 — 가격 · 수량 없음」):
`o.opts.UnobservedLog.Warn(obs.EventExitQuoteCurrencyMismatch, "position_id", id, "market", <소문자 시장>, "currency", <정규화 꼬리표>, obs.FieldDetail, "<고정 문장>")` — `position_id` 는 로거가 가림(a090 시험 L262 이 `redact.String(target.ID)` 로 단언하는 것과 같은 경로). 줄은 주기마다(엇갈린 시세가 올 때마다) 1 줄 — 횟수 제한은 design 에 없음.

필요한 편집: `internal/obs/event.go` 에 상수 1(a102 `TestNoTwoEventsShareAValue`(a102_event_values_are_unique_test.go L47)가 값 중복만 봄 — 새 값 유일). **design Impact 는 exitloop.go · exit_unobserved.go · 시험만 적음 → 다른 점 2**(Manager 확인). 쓰는 코드는 `ObserveOnce` 안 인라인 또는 새 헬퍼 — 기존 함수 편집 추가 0(`logUnobserved` 는 이벤트 타입이 고정이라 재사용하지 않음).

## §2 D2 — 미관측 원인 문자열이 닿는 소비자 전수

검색: `rg -n --hidden -g '!.git' -g '!openspec/changes/archive/**' -e 'no_quote|quote_expired|not_in_working_set|unobservedNoQuote|unobservedQuoteExpired|unobservedNotWorkingSet'`(a222 문서 제외 13 줄), `rg -l 'exit\.observation_outage|exit\.position_unobserved|ExitObservationOutage|ExitPositionUnobserved'`(20 파일), CodeGraph `noteUnobservedCause`(호출자 1 — `ObserveOnce`) · `unobservedEvent`(호출자 1 — `raiseUnobserved`).

| # | 소비자 | 자리 | 형태 | 닫힌 값? |
|---|---|---|---|---|
| 1 | 주기 집계 | exit_unobserved.go L128-130 `noteUnobservedCause` → `tally.causes[id]`(map[string]string) | 자유 문자열 | 아님 |
| 2 | a090 연속 시작 로그 줄 | L186-194 `settleUnobserved`: 빈 원인 → `not_in_working_set`, `logUnobserved(false, …, "cause", cause, …)` → `opts.UnobservedLog`(cmd/tossctl/engine.go L683-684, `exit.position_unobserved` normal) | 로그 필드 값 | 아님 |
| 3 | 연속 상태 | L195 `rec.streak.cause = cause`(매 주기 덮어씀 — 임계 도달 주기의 원인이 알림에 실림) | 자유 문자열 | 아님 |
| 4 | critical 알림 | L246-263 `unobservedEvent`: Body `…(원인 %s)…`, Fields `"cause"` → `obs.Notifier.RecordCritical`(record_only.go L86-100: 로그 줄은 `withoutFields`) → `journal.Alert{Body, Payload: encodeFields}` → `alert_outbox`(outbox.go L45-65: `body TEXT` · `payload TEXT`, **CHECK 없음**) | 본문 · payload JSON | 아님 |
| 5 | 원격 전송(배달 실행자) | outbox title · body 그대로 | 자유 문자열 | 아님 |
| 6 | 운영 모드 강화 | L229-230 `EscalateOperatingMode(…, ModeTriggerExitObservationOutage, …)` — 트리거 `EXIT_OBSERVATION_OUTAGE` 고정, **원인 값을 싣지 않음** | — | 해당 없음 |
| 7 | 콘솔 | `internal/console` 에 원인 문자열 · `exit.observation_outage` · alert payload 해석 0(`rg`) | — | 해당 없음 |
| 8 | 골든 | 저장소(archive 제외) 골든 · testdata 에 원인 문자열 0. engine testdata 는 `a218_off_golden.txt` 하나(KR 판정 줄 — 원인 없음) | — | 해당 없음 |
| 9 | spec | `openspec/specs/exit-policy/spec.md` L512 는 원인을 「원인과 무관하게(…응답에 없거나 쓸 수 없는 시세 · 임대가 끝난 시세 · 판정 목록에서 빠진 경우)」 로 예시하는 산문 — 문자열 값 목록 아님 | 산문 | 아님 |
| 10 | 시험 단언 | a090_unobserved_position_test.go L262 · L281 · L318(`no_quote`) · L830(`quote_expired`) · L943(`not_in_working_set`). 원인 상수를 나열 · 세는 census 시험 0 | 값 단언 | 기존 값 불변 → 영향 0 |

판정: **원인 값은 닫힌 enum · 스키마 CHECK · 골든 어디에도 고정돼 있지 않다. design D2 그대로 새 상수 `unobservedQuoteCurrencyMismatch = "quote_currency_mismatch"` 로 진행 가능 — 정지 · 대체안 불필요.** 새 값은 2 · 4 · 5 에 그대로 실린다(계좌 정보 없음).

## §3 `observedQuote` 생성 · 소비 자리 전수

검색: `rg -n 'observedQuote' internal/app/engine`, `rg -n 'quote\.\w+'`(필드 읽기), CodeGraph `observedQuote`.

생성(생산): **exitloop.go L948 한 자리**(`observe` B3 안). L518 `map[string]observedQuote{}` · L934 `make(map…)` 는 빈 map.

| 소비 함수 | 자리 | 읽는 필드 |
|---|---|---|
| `ObserveOnce` | exitloop.go L566-584 | (D1 뒤 `Currency` · `Price` 새로 읽음) — 지금은 통째 전달 |
| `judge` · `judgeRatchet` · `judgeLadder` | L1034 · L1102 · L1161 | `Price` |
| `refreshObservation` · `record` | L1243 · L1375 | `Price` · `FetchedAt` · `Source`(id 경유) |
| `quoteUsable` | L1265 | `FetchedAt` · `leaseAnchor` |
| `snapshotContext` · `stableObservationID` | L1276 · L1288 | `Price` · `FetchedAt` · `Source` — **명시 필드만 해시**(L1301-1306). 새 필드는 observation id 에 안 들어감 |
| `dropBreachedAdmittedFloor` · `raiseTrailingFloor` · `trailingFloorWatermark` | a218_trailing_floor.go L56 · L74 · L124 | `Price` |
| `givebackMarksFor` · `givebackCycle.judged` | a218_giveback.go L36 · L66 | `Price` |
| `reportSourceAge` | exit_source_age.go L71 | `FetchedAt` · `SourceTimestamp` |

필드 읽기 집계(위 네 파일): `Price` 8 · `FetchedAt` 8 · `Source` 6 · `SourceTimestamp` 3 · `leaseAnchor` 1. 구조체 전체 비교(`==` · `DeepEqual`) 0.

시험 생성: a150 11 · a218_trailing_floor_internal 5 · a163_judgement_pin 5 · exit_observation_identity 3 · a219_us_trailing_floor_internal 2 · a111 · a159 · a163_source_age_report · a218_admitted_floor_breach 각 1 — 전부 키 지정 리터럴.

census:
- `TestA163TheBrokerDataTimeIsReadOnlyWhereTheDesignAllows`(a163_judgement_pin_test.go L250-262): `SourceTimestamp` 출현만 셈 — 불변.
- `TestA111ObserverUsesClockLeaseHelpersForTheUseLease`(a111 L1000-): `observe` 안 `leaseAnchor` 대입 1 · 키 1 — `Currency: q.Currency` 는 다른 키라 불변. L1179- 대체 복구 census 무관.
- 두 census 시험은 판 1 · 판 2 에서 PASS.

## §4 `fakePrices` 꼬리표에 기대는 시험 · D4 뒤 깨질 시험

### 4.1 꼬리표를 읽는 생산 자리

engine 생산 코드에서 `domain.Quote.Currency` 를 읽는 자리는 **adoption.go L341 한 곳**(`observeCandidates` B11; `rg -n '\.Currency\b'` 의 나머지는 `Limits.Currency` 등 다른 타입). D1~D3 뒤 `ObserveOnce` 의 새 갈래가 둘째 소비자.

### 4.2 `fakePrices` 구성 자리 · 명시 맵 (다)

- 생성 5 자리: exitloop_test.go L221(`newExitHarness`) · reconcileloop_test.go L148(`newDriverHarness`) · L613(`inner`, 005930) · a201_stale_quantity_comparison_repro_test.go L126(빈 map) · a110_adoption_recovery_test.go L112(005930).
- **명시 맵은 이미 있다**: `fakePrices.currencies map[string]string`(exitloop_test.go L44), 지정이 기본을 이김(B4 L60-62). 채우는 자리는 `driverHarness.holdsMarket`(reconcileloop_test.go L193-203) 하나이고 `holds`(L189-191)는 `"kr"` · `"KRW"` 로 부름. 편입 US 시험 3 자리(adoption_include_test.go L67 · L96 · L130)는 전부 꼬리표를 지정.
- 따라서 D4 = **기본값 L59 한 줄의 규칙화**(맵에 없을 때 숫자로만 된 기호 → `"KRW"`, 그 밖 → `"USD"`) + 규칙 고정 시험(새 시험 함수). 새 필드 · 새 맵 불요.
- 기호 census(engine 시험 리터럴): 숫자 없는 기호 AAPL · MSFT · SUBD(a219 US 포지션 — `fakePrices` 경유) · PLTR · DUPL · UNRELATED · OTHER · TSLA(자체 가짜 · 라벨 · 대사 기호 — `fakePrices` 경유 아님). 숫자 · 문자 섞인 기호 SYN201* · SYNA01-SYNF04 · SYN001 · Z00001 · Z00002 — `holds`(지정 KRW) 또는 자체 가짜(a095 · a194 · a193)로만 씀. **design 규칙과 증거 판 규칙(숫자 없는 기호 → USD)이 갈리는 혼합 기호가 `fakePrices` 기본값에 닿는 자리 0**(존재 검사 — 4.3 계측으로 보강).

### 4.3 실측

- **꼬리표에 기대는 시험(증거 §5.2, 전체 engine 무태그, C1 · `currencyFor` 판)**: 깨지는 기존 시험 **8**, 전부 a219 — `TestA219USBoundaryRaisesToTheBreakEven` · `TestA219USFloorTracksTheHighWater` · `TestA219USRatchetBreakevenStageCommitsWithoutTheFloor` · `TestA219USGivebackMarksStartOnlyAfterArming` · `TestA219USSubDollarBoundaryRaisesToTheBreakEven` · `TestA219OffLeavesUSPositionsAlone` · `TestA219MixedCycleUsesEachPositionsOwnBreakEven` · `TestA219DeploymentMomentPutsTheFloorJustUnderTheQuote`. 원인 US 기호에 붙은 기본 `"KRW"`(exitloop_test.go L59).
- 명령(스크래치, `nice -n 15`):
  - 무태그 `rtk proxy go test -count=1 -timeout 50m ./internal/app/engine/ -run '^(TestA219|TestA218|TestA111|TestA110|TestA090|TestA163|TestUS|TestObserveCandidates|TestAnIncludedSymbol|TestStableObservationID|TestExitObserverConcurrent)' -v`
  - 태그 `rtk proxy go test -count=1 -timeout 40m -tags tossos_testseams ./internal/app/engine/ -run '^(TestA218|TestA219|TestA150|TestA159)' -v`

| 판 | 무태그 | 태그 | 꼬리표 불일치 사건(계측) |
|---|---|---|---|
| 판 1(C1 · D4 숫자 없음 → USD) | rc 0, `ok … 130.525s`, 최상위 PASS 111 · FAIL 0 | rc 0, PASS 64 · FAIL 0 | (계측 없음) |
| 판 2(C1′ · D4 design 규칙) | rc 0, `ok … 120.479s`, PASS 111 · FAIL 0 | rc 0, `ok … 70.890s`, PASS 64 · FAIL 0 | **0**(`A222_TRACE` 파일이 생기지 않음) |
| 양성 대조(판 2 + 증거 탐침 `TestA222Probe`) | rc 0, `ok … 28.370s` | — | **12**(005930 kr USD 거름 4 · AAPL us KRW 거름 8) — 계측이 눈멀지 않음 |

  무태그 111 내역: a090 31 · a110 1 · a111 19 · a163 26 · a218 15 · a219 9 · 편입 US 4 · `TestAnIncludedSymbolIsAdoptedWithTheSwitchOff` 1 · `TestObserveCandidates*` 2 · `TestStableObservationID*` 2 · `TestExitObserverConcurrentSameQuoteArmsAndMutatesOnce` 1. 위 8 은 두 판 모두 PASS.
- **D4 뒤 깨질 기존 시험: 0**(실측 범위 안). 판 2 에서 표적 시험이 엇갈린 꼬리표를 한 번도 만들지 않았으므로 C1′ 의 거름 · 경고 갈래는 기존 시험 결과를 바꾸지 않음(경고 줄이 `UnobservedLog` 줄 수를 세는 a090 · a163 시험에 끼어들 자리도 0).
- 범위 밖(돌리지 않음): 전체 engine 무태그 · 태그의 나머지, `cmd/tossctl` · `internal/position`. 증거 C1 전체 판에서 그 둘은 통과했고, D4 는 engine 시험 파일만 바꿈. 전체 engine 은 3.3 GREEN 뒤.

## §5 편집할 기존 함수(gate ⑤)

판 2 사본 diff 가 바꾼 기존 함수: `ExitObserver.ObserveOnce`(D1 갈래) · `ExitObserver.observe`(D3 키) · `fakePrices.Prices`(D4 기본값). 그 밖 변경은 const 블록(exit_unobserved.go L44-55) · `type observedQuote` · 새 술어 함수, 그리고 §1(나) 의 `internal/obs/event.go` 상수 1 · 경고 헬퍼(새 함수) — 전부 base 에 없는 이름이거나 함수가 아님(WORKFLOW 「Function Logic Map」). C1′ 의 진입가 · 경고는 `ObserveOnce` 안에서 끝나 새로 편집할 기존 함수 0. 기존 시험 함수 편집 0(§4.3). → 1.4 번들 3 개.

## design 과 다른 점(문서 무편집 — Manager 결정)

1. **경고 이벤트 타입**: design D1 은 「구조화 경고 로그 1 줄」 만 적고 로거 · 타입을 정하지 않았다. 기존 이벤트 타입 중 맞는 것이 없어(§1 나) `internal/obs/event.go` 상수 1 이 필요 — proposal · design Impact 의 파일 목록(exitloop.go · exit_unobserved.go · 시험) 밖.
2. **경고 자리**: B7 앞 한 자리에 두면 임대가 같은 주기에 끝난 시세에도 경고 줄이 남는다(spec 「판정할 때」 와 미세 차이, §1 주의).
3. (해소) freeze 전 D4 전제(「하네스가 이미 아는 시장 정보」)는 fa94fd271 에서 명시 맵 + 규칙으로 바뀜 — 명시 맵은 기존 `currencies` 필드로 충분(§4.2).
