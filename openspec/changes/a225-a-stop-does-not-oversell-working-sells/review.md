# a225 review

## proposal-freeze 적대 리뷰 r1 (원문)

### a225 proposal-freeze 적대 리뷰 r1 — 판정: **이대로는 freeze 불가.** BLOCKER 0 · P1 3 · P2 7 · P3 7

기준: worktree `/home/daniel/tossos-work/a225` HEAD d0bcd2df7(base c95e5c8dc). a221은 `/home/daniel/tossos-work/a221` HEAD 1924faaf4에서 읽었다. 읽기만 했고 시험은 돌리지 않았다.

**worktree 상태 주의.** 끝에 잰 `git status --short`가 비어 있지 않다(7건). 바뀐 파일은 다음과 같다.
- `docs/pm/generated/00~02` M
- `_registry.yaml` M
- `FEAT-TOS-009.yaml` M
- `STORY-TOS-a225.yaml` ??
- `analysis/harness/`(`btm_coverage.py`, `gen_flm_preedit.py`) ??

mtime은 23:28:55~23:30:04이고, 잰 시각도 23:30:04다. 지금 그 worktree에서 1.2·1.4를 진행하는 다른 세션의 쓰기다. 나는 읽기 명령만 썼다. primary는 깨끗하다(c95e5c8dc, status 0건).

---

### P1-1 (신뢰도 높음) D5 「매도가능 0이면 제출 안 함」이 HEAD보다 손절을 늦추는 유일한 길이다. 거짓 0과 낡은 0이 세 경로로 들어온다

- 자리:
  - `design.md` D5 · D7
  - `internal/official/sellable_qty_reads.go:16-18, 40-46`
  - `internal/official/market_reads.go:15-24`
- **(a) 해석 실패가 0이 된다.** `parseDecimal`은 빈 문자열이나 파싱 실패에서 오류 없이 `0`을 돌려준다. 필드가 없을 때도 `SellableQuantity:""`가 되어 0이다. design이 재사용하겠다는 판독기로는 D7의 「해석 불가면 기억하지 않는다」를 구현할 수 없다. 해석 불가가 매도가능 0으로 읽혀 D5 억제로 간다. 전제가 틀렸다.
- **(b) 낡은 0.**
  - 사람의 앱 매도가 전량을 잡은 상태에서 주기 k 끝에 0을 읽는다.
  - 사람이 그 직후 앱 매도를 취소한다.
  - k+1에서 HEAD라면 전량이 접수되지만, a225는 제출 0이다.
  - 늦어지는 폭은 한 번 쓰기면 한 주기(약 2초), 10초 창 동안 재사용하면 최대 10초다.
- **(c) 장 시간 밖.**
  - D1은 거절 사유를 가리지 않으므로 `422 order-hours-closed`에도 열린다(M1, 목록 밖 code → `dispatch_rejected_by_broker`, `dispatch.go:349-355`).
  - 장 밖에서 매도가능 조회가 무엇을 돌려주는지는 **미측정**이다.
  - 그래서 개장 직전 거절 → 0 판독 → 개장 첫 주기 손절 억제(2~10초)가 가능하다.
- 수정안(design 문구):
  - D5를 「0 < floor(매도가능) < 판정 수량일 때만 상한. 매도가능 0이나 1 미만이면 상한 없음(판정 수량 = HEAD) + 경보」로 바꾼다.
  - D5를 유지하려면 다음 셋이 모두 필요하다.
    - 엄격한 원시 해석: 필드 없음 · 빈 값 · 숫자 아님은 판독 실패로 본다.
    - 한 번 쓰기.
    - 나이 ≤ 한 관측 간격.

### P1-2 (높음) 기억의 수명이 문서마다 다르다

- 세 문서의 서술이 각각 다르다.
  - D3: 「다음 판정에서 쓰면 지움(한 번 쓰기)」
  - 시험 2: 「c2 제출 0 … **10초 뒤** 다시 전량 제출」. c3~c5에도 억제가 이어진다는 뜻이다.
  - spec: 「그 주기에 제출하지 않고」
- **한 번 쓰기로 구현하면:**
  - c1 거절 · 판독 0
  - c2 억제
  - c3~c5 전량 거절(재판독 간격 10초 때문에 판독 생략)
  - c6에서 판독
  - 따라서 D5는 거절 POST를 5번 중 1번만 줄인다.
- **10초 창으로 구현하면:** P1-1 (b)의 지연이 10초가 된다.
- 「판정에서 소비」인지 「제출에 적용할 때 소비」인지도 정해지지 않았다. 판정에서 소비하면, 시세 미관측 주기나 a221 첫 판 보류 뒤 재판정 판에서 상한이 사라진다.
- 수정안: 「기억은 제출 수량을 실제로 상한하거나(또는 억제할) 때만 소비하고, 나이 > 관측 간격+ε이면 버린다」. 시험 2를 그에 맞춰 고친다.

### P1-3 (높음) 0주 경보의 등급과 종류를 구현 단계로 미뤘다. 정본 SHALL에 걸린다

- 자리:
  - `design.md` D5 「구현 1.3에서 정함」
  - `openspec/specs/engine-safety/spec.md:258`
  - `openspec/specs/engine-safety/spec.md:260-283`
- :258은 critical 목록에 「알림이 켜진 엔진에서 **보호 청산의 0주 제출**」을 일반 문장으로 넣는다. 알림이 꺼진 엔진은 critical이 아니어야 한다는 예외(:266-270)도 있다. a091 종류의 규칙도 걸린다.
  - 에피소드당 key 하나
  - 첫 원인과 시각
  - 원문 오류 금지
- 이 결정은 freeze 전에 design과 델타(engine-safety MODIFIED 또는 명시적 대응)로 정해야 한다.
- P1-1 수정안(0이면 억제 없음)을 고르면 「0주 제출」 자체가 생기지 않아 이 문제가 사라진다.

---

### P2-1 (높음) 판독 경로가 지정되지 않았다. exit goroutine 규칙이 걸린다

- 자리:
  - `exitwiring.go:325-326`
  - `exit_record_only.go:15-22`
  - `retry.go:353-360, 405-425`
- D2는 「확정 하한과 같은 판독기」라고만 쓴다. 공유 Retrier를 쓰면, 401에서 원격 통지를 동기로 기다리게 되어 engine-safety의 exit goroutine SHALL 위반이다. 반드시 `opts.Retrier`(exitSideRetrier, 기록 전용)여야 한다.
- D1은 `broker_auth_rejected` · `interactive_auth_required` · `fx_consent_required` · `funding_required`(`failclosed.go:157-189`)에서도 열린다. 그러면 포지션마다 10초에 한 번 `Gate.Block`과 `escalateCredentialFailure`가 되풀이된다.
- 성공한 `QueryHoldings` 판독은 holdings 신선도 도장을 찍는다. 확정 하한에도 같은 선례가 있다.
- 수정안:
  - 「`opts.Retrier.Query(ctx(3s), QueryHoldings, …)`」로 명시한다.
  - `ClassifyBrokerRefusal` 사유(사유 분류이지 code가 아님)는 대기열에서 빼거나, 빼지 않는다면 그 비용을 적는다.

### P2-2 (중) 주기 끝 체류가 a197과 더해진다

- 같은 주기에 a197 대상 포지션과 a225 대상 포지션이 있으면 3초 + 3초에, 시한으로 끊을 수 없는 토큰 대기까지 더해진다. 그만큼 **모든 포지션**의 다음 주기가 늦어진다.
- a197 spec(`exit-policy/spec.md` 「주기당 한 건」 요구 끝)은 이 성질의 운영 문서 공시를 SHALL로 요구한다. 그런데 a225 tasks에는 `docs/operations.md` 항목이 없다.
- 수정안:
  - 주기 끝 단계 전체가 공유하는 시한을 두거나, a197 단계가 판독한 주기에는 a225를 건너뛴다.
  - a225 시한은 ≤ 1.5초로 한다(단건 GET p99 ≤ 0.6초 인용).
  - 공시 task를 추가한다.

### P2-3 (중) 소수 매도가능(US)

- 판독값은 float이다(`domain/models.go:453-458` → `decimalOf`). 엔진 손절 수량은 정수다(`ProjectWholeShares`, `exitpolicy/snapshot.go:73-94`).
- 그래서 min(10, 5.5) = 5.5가 되고, 소수 지정가 매도가 나간다(`sellIntent`, `exitloop.go:1916-1940`). 이 주문이 접수되는지는 미측정이다.
- 수정안: 상한 = floor(매도가능). 1 미만이면 0 처리(P1-1 규칙을 따름). 시험을 추가한다.

### P2-4 (중) D4의 자리가 부정확하다. 「순서 무관」은 틀렸다

- 상한은 `submit`의 `applyFloor`(L1578) **뒤**, `IssueReduction`(L1597) **앞**이어야 한다. Guardian 결정 수량과 Place 수량이 같아야 하기 때문이다.
- 발의는 `RecordExitJudgementResult`(L1510-1535)가 submit **전에** 무장한다. 그래서 D5의 「발의 남기지 않음」은 실제로 `release(ProposalRefused)`이다.
  - PROPOSAL_REFUSED 이벤트가 남는다.
  - a207 연속 해제 셈이 올라간다(`a207_unblock_notice.go:31-47`).
  - 주문 줄 사유를 `exitOrderFloorZero`(L1586-1593)로 재사용하면 원인이 거짓이 된다.
- `applyFloor`는 경보에 `proposed`를 싣는다(L1857-1864, 1888-1891). 그래서 둘의 적용 순서에 따라 보고 내용이 바뀐다.
- 수정안: 이 세 줄을 design에 명시한다.

### P2-5 (중) spec 델타의 빈칸과 충돌

- **요구 1 대 요구 2.** 요구 1의 「읽어 기억해야 한다(SHALL)」는 무조건이다. 요구 2의 「주기당 한 포지션 · 10초에 한 번」과 D2의 재확인(닫힘 · 세대 변경이면 생략)과 맞지 않는다. 「차례가 온, 아직 열린 같은 세대 포지션에 한해」로 고친다.
- **빠진 시나리오:**
  - 판독 전에 닫힘 · 세대 변경
  - 여러 포지션
  - 정수 내림
  - a197과의 순서
  - 남은 몫의 운명: 상한 주문이 종결된 뒤 다음 판정이 재유도한다. 상한 주문이 작업 중인 동안 남은 몫은 무보호다. `applyFloor`와 같으며, 이 경우는 :64의 RECONCILE 문장 밖이다.
- **main :599.** 「손절 경로에 브로커 조회를 더하지 않는다」에는 예외가 a197 하나만 적혀 있다. a197은 예외 문장을 넣은 선례다. a225도 MODIFIED로 같은 예외 문장을 넣어야 한다. a221 델타 L78의 사본도 마찬가지다.
- **a221 ADDED L7-8.** 「재판정 손절 수량은 새로 읽은 보유 수량이어야 한다(SHALL)」는 상한과 문자 그대로 충돌한다. 늦게 착지하는 쪽이 「판정 수량. 제출 상한(확정 하한 · 매도가능 상한)은 그 뒤에 적용」으로 고친다.
- 반대로 :953(첫 제출 앞 조회 금지)과 :951(「유일한 경우」 — 취소)은 a225와 충돌하지 않는다.

### P2-6 (중) 낡은 낮은 값으로 덜 파는 잔여 위험이 공시되지 않았다(후보 1에 내재)

- proposal은 「보수 방향(더 파는 쪽)」이라고 적는다. 이것은 브로커가 거절하는 경우의 HEAD 대비로만 참이다.
- 판독 뒤 앱 매도가 취소되면 a225가 HEAD보다 덜 판다.
- 창은 판독부터 제출까지 약 2~3초다(재사용 창이면 ≤ 10초).
- 남은 몫은 상한 주문이 종결된 뒤 한 주기 더 기다린다. 지정가가 안 맞으면(시세가 지정가 아래로 떨어지면) 무기한이다(a167 미구현).
- 수정안: Impact · 불변식 6 문단과 issues.md에 수치와 함께 적는다.

### P2-7 (높음) 시험과 변이 원장의 빈칸

- **빠진 시험:**
  - 생산 배선: `Context.ExitObserver`가 판독기를 호출자 값과 무관하게 덮는지(`exitwiring.go:361`의 `OpenOrders` 선례, 존재 검사가 아닌 역할 검사).
  - 시험 6(판독 0)은 시험 1과 **같은 하네스**의 양성 대조(거절 뒤 판독 > 0)와 짝지어야 한다. 그렇지 않으면 공허하다.
  - a197과 a225가 같은 주기에 걸림.
  - 판독 응답에 필드가 없음(P1-1 a).
  - 소수 매도가능.
  - 소비 의미(P1-2).
  - 0 경로의 원장 발자국과 줄 사유.
  - 인증 거절 경로.
  - 전용 로거 없이 단계가 도는지(a197 §4-13 대응).
- **빠진 변이:**
  - 상한의 `isProtective` 제거(익절에 상한)
  - 상한을 `IssueReduction` 뒤로 옮김
  - 정수 내림 삭제
  - D2 판독 전 재확인 삭제
  - 판독을 submit 거절 갈래 안으로 옮김(판정 경로에서 브로커 호출)
  - 단계를 로거 조기 반환 뒤로 옮김

---

### P3
1. 기억 map에서 닫힌 포지션을 정리한다(a218 `givebackMarked` 선례).
2. `FetchedAt`이 `time.Now()`다(`sellable_qty_reads.go:44`). 신선도는 `o.clk`로, 요청 시작 시각 기준으로 잰다.
3. 상한이 걸린 부분 접수에서 a207 해소 알림 「막힘이 풀려」가 오해를 낳는다. D6 문구와 짝지어 정리한다.
4. SLO 양보로 미룬 주기에도 defer가 돌아 판독이 일어난다(`exitloop.go:521-535`). 생산에서 SLO는 nil이다.
5. 토글 없이 새 브로커 판독이 들어간다. 되돌리는 길은 이미지 롤백뿐이다(a197은 토글 선례). 사용자 결정은 재론하지 않고 기록만 한다.
6. 상한 체결 뒤 `TakenRatioTotal`이 이동한다(`apply_hook.go:997-1011`). LADDER 뒤 단계의 계산이 바뀐다. `applyFloor` 선례와 같다.
7. `exitloop.go:521` 주석 「브로커 호출 0」은 a197 이후로 이미 낡았다.

---

### 확인됨 (OK)

**D1 거절 판정**
- 타입 불일치는 없다. `out.Reason`은 `execgw.ReasonCode`다(`gateway.go:310`, `:756` 변환). `ReasonOppositePendingOrder`도 같은 타입이다(`refusal_code.go:29`).
- default 갈래의 FAILED_CONFIRMED는 브로커 응답에서만 나온다.
  - 400 · 401 · 403 · 404 · 405 · 415 · 422(`dispatch.go:349-355`). 호가 단위, order-hours-closed, insufficient-sellable이 여기에 든다.
  - `ClassifyBrokerRefusal` 사유.
- a198 취소 거절은 Place 경로에 오지 않는다.
- 브로커 전 해제 갈래(L1591, L1610, L1627)는 Place가 없어 대기열에 들어가지 않는다.
- IN_DOUBT(L1650)와 NOT_DISPATCHED는 제외된다.

**409 응답**
- 409는 `DispatchAmbiguous`(`dispatch.go:337-343`) → IN_DOUBT 갈래 → D1이 열리지 않는다.
- resolver의 FAILED_CONFIRMED(`indoubt.go:339`)는 submit default를 지나지 않는다.
- 따라서 그 응답 모양에서 a225는 무력하다. tasks 4.5에 이미 적혀 있다.

**판독 실패와 이중 차감**
- 판독 실패 → 전량 = HEAD와 같다(HEAD에는 판독이 없음). 종목 동결 · park도 없다.
- 이중 차감이 없다. min(qty, 매도가능)은 원장 매도를 다시 빼지 않는다(`ConfirmedFloorQuantity`의 `confirmed_floor.go:165-180`과 대조).
- 제출 시점에 남아 있을 수 있는 원장 매도(B8에서 건너뛴 다른 intent, flatten-all)는 브로커 매도가능이 이미 예약한다. 브로커가 매도가능을 지키는 한 초과 매도는 없다.

**신원 · a221 · 동시성**
- 상한을 submit 안에 두면 DecisionID · ProjectedQuantity · intent는 그대로다(L1397, L1513). `applyFloor` 선례와 같다.
- a221 재판정은 `judge → record → submit`이다. 상한이 submit에 있으면 자동으로 적용된다. 메모리 읽기라 「원장만 읽음」과 충돌하지 않는다.
- 단일 goroutine이다. `Run`(L460)과 tracer(별도 관측기, `tracer.go:300`). defer도 같은 goroutine이라 새 map에 잠금이 필요 없다.
- 순서: a197 → a225 → `flushUnblockNotices` → 줄 쓰기 → `followExitFills`. 두 대기열은 사유로 배타다.

**도달 범위**
- flatten-all 원장 경로(P2)도 같은 장치로 덮인다(시험 9).
- 시장가 손절은 HEAD에서 해당 없다. `sellIntent`가 늘 LIMIT이고(L1936), a087은 미병합이다.

---

### 측정과 가정의 구분 (Q6)

**저장소 측정(사람 승인):**
- M29(US), M33(KR): 공식 API로 건 작업 중 지정가 매도가 매도가능을 예약한다.
- M30, M33: 매도가능 = 보유인 상태에서 보유+1 매도 → `422 insufficient-sellable-quantity`. 부분 매도는 수락된다.
- M1: 휴장일 `422 order-hours-closed`.

**코드로 확인:**
- 422 + 목록 밖 code → FAILED_CONFIRMED `dispatch_rejected_by_broker`.
- 409 → IN_DOUBT.
- 판독 응답의 빈 값 · 파싱 실패 → 0.

**가정(미측정):**
- 「보유 이하 · 매도가능 초과」 매도가 `isDefinitiveRejection` status로 오는지. 409 · 부분 접수 · 전량 접수가 아닌지.
- 앱(MTS) 매도가 공식 API 매도가능에 반영되는지. 근거는 042660 운영 관찰 문서뿐이다.
- 장 시간 밖 매도가능 조회의 값.
- US 소수 매도가능의 처리.

### 안 본 것
- 시험 · logic-map 실행
- ai-memory · Hindsight recall(코드 근거 리뷰로 갈음)
- a091 critical 수 핀 파일과 a090 · a163 census 파일 본문
- accountbudget 우선순위 의미
- `docs/operations.md`

남은 위험: P1-1이 고쳐지기 전 설계는 HEAD보다 손절을 2~10초 늦출 수 있다. 세 경로 모두 구체 입력으로 도달 가능하다.

## r1 Manager 처분 (2026-12-04)

| 항목 | 처분 | 반영 자리 |
|---|---|---|
| P1-1 거짓 · 낡은 · 장 밖 0 이 손절 억제 | 수용 — 억제 경로 삭제. 상한은 `1 ≤ floor(매도가능) < 판정 수량` 일 때만, 그 밖은 판정 수량(HEAD) | design D4 · D5, spec 요구 2, proposal What Changes |
| P1-2 기억 수명 불일치 | 수용 — 제출 수량 자리에 닿을 때만 소비(걸리든 안 걸리든 지움), 판독 요청 시작(`o.clk`)부터 5 초 | design D3, spec 「상한은 한 번만」, 시험 6 |
| P1-3 0 주 경보 미정 | 해소 — 0 주 제출이 생기지 않아 engine-safety :258 에 새로 닿지 않음. 새 critical 0, 상한 warn 줄(래치) | design D5 · D7 |
| P2-1 판독 경로 · 인증 거절 | 수용 — `opts.Retrier.Query(ctx 1.5 s, QueryHoldings)`(기록 전용). D1 을 `out.Reason == ReasonDispatchRejected` 로 좁혀 `ClassifyBrokerRefusal` 사유 제외. 신선도 도장은 선례대로 | design D1 · D2, 시험 5 · 10 |
| P2-2 주기 끝 체류 합 | 수용 — a197 판독 주기엔 건너뜀, 시한 1.5 초, operations.md 공시 task | design D2 · D8, tasks 3.4 |
| P2-3 소수 매도가능 | 수용 — floor, 1 미만은 상한 없음 | design D4, spec 「소수 매도가능」 |
| P2-4 자리 · 순서 | 수용 — `applyFloor` 뒤 · `IssueReduction` 앞, 확정 하한 경보 `proposed` 불변, release(ProposalRefused) 경로 없음(억제 없음) | design D6, 시험 8, M16 |
| P2-5 spec 빈칸 · 충돌 | 수용 — 요구 1 을 「차례가 온, 아직 열린 같은 세대 포지션에 한해」로; 시나리오 4 개 추가(닫힘 · 여러 포지션 · a197 같은 주기 · 남은 몫); main :599 예외 문장을 MODIFIED(a221 6판 위 7판); a221 ADDED 수량 문장은 a221 착지 뒤 MODIFIED | spec 델타, tasks 5.0 |
| P2-6 덜 파는 잔여 위험 | 수용 — 공시(≤ 5 초 창, 한 번 쓰기, 남은 몫 재판정) | design 「남는 위험」, proposal Impact, tasks 4.5 |
| P2-7 시험 · 변이 빈칸 | 수용 — 시험 1~12(양성 대조 짝 · 생산 배선 역할 검사 · 빈 값 · 소수 · 소비 · 인증 · 전용 로거 없음), 변이 M1~M18 | design 시험 · 변이 원장 |
| P3-1 닫힌 포지션 정리 | 수용 | design D3 |
| P3-2 `FetchedAt` | 수용 — `o.clk` 요청 시작 기준 | design D3 |
| P3-3 a207 문구 | 구현 1.3 에서 확인 후 보고(문구만) | design D7, tasks 4.5 |
| P3-4 SLO 양보 주기 defer | 기록 — 생산 SLO nil, 판독은 대기열이 있을 때만 | 처분 없음 |
| P3-5 토글 없음 | 기록 — 사용자 결정, 이미지 롤백 | design D8, proposal Impact |
| P3-6 `TakenRatioTotal` 이동 | 기록 — `applyFloor` 선례와 같음 | 처분 없음 |
| P3-7 낡은 주석 | issues | tasks 4.5 |
