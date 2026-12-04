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

## proposal-freeze 적대 리뷰 r2 (최종, 원문)

### a225 proposal-freeze 적대 리뷰 r2(최종): 조건부 freeze 가능

판정은 BLOCKER 0 · P1 0 · P2 5 · P3 8이다. r1의 P1-1~3과 P2-1~6은 v2 문서로 실제로 닫혔다. 예외는 P2-7(시험 빈칸)의 「소수」 항목 하나로, 처분 표의 주장이 사실과 다르다(아래 P2-B).

v2가 HEAD보다 손절을 늦추거나 0주로 만들거나 억제하는 **새 경로는 설계 문구상 없다**. 상한은 1 이상이고 HEAD 수량은 넘지 않는다. 다만 다음 둘은 안전 회귀를 통과시킬 수 있으니 구현 전에 고쳐야 한다. 둘 다 문구와 시험만 추가하면 되고, 재설계도 r3 리뷰도 필요 없다.
- 주기 끝 판독의 1.5초 시한이 spec·변이·시험 어디에도 고정되어 있지 않다(P2-A).
- 상한이 「판독값 그대로」로 구현되는 변이를 잡을 시험이 없다. spec 문장은 문자 그대로 읽으면 확정 하한 위로 올리는 것까지 허용한다(P2-C).

기준은 worktree `/home/daniel/tossos-work/a225`, HEAD 8ed17867a다. a221은 `/home/daniel/tossos-work/a221` HEAD d755e85ee에서 읽었다. 읽기만 했고 생산 코드는 c95e5c8dc 대비 무변이다(시험 탐침 4파일만 있음). worktree의 미커밋 파일(PM yaml, `analysis/edit-surface.md`·`function-logic/`·`harness/`)은 읽지도 만지지도 않았다.

**`openspec validate a225-… --strict`: rc 0** — "Change '…' is valid".

**MODIFIED 블록 diff 결과**
- a221 판과의 차이는 정확히 두 곳이다: 「손절 경로에 브로커 조회를 더하지 않는다」 문단 끝의 a225 예외 문장 하나, 그리고 7판 줄 하나. 그 밖의 차이는 0이다. a221 파일 뒤쪽의 별도 요구 「길 치우기의 취소는…」은 MODIFIED 블록 밖이다.
- main(:576-705)과의 차이는 위 둘에 a221의 6판 줄과 시나리오 1줄(:105 → 「처음 그 포지션을 판정하는 주기(같은 주기 안의 재판정 포함…)」)이 더해진 것이다. 그래서 착지 순서 문제가 생긴다(P3-1).

---

### r1 처분 검증

| r1 | 판정 | 근거 |
|---|---|---|
| P1-1 거짓·낡은·장 밖 0이 억제 | **닫힘** | D5와 spec 요구 2(:39-41)가 「1 ≤ floor < 판정 수량」에서만 줄인다. `parseDecimal`이 빈 값·해석 실패를 0으로 돌려주는 것(`market_reads.go:15-24`)은 상한 없음으로 이어지고, 결과는 HEAD와 같다. `isZeroQuantity` → `release(ProposalRefused)`(exitloop.go:1585-1593)에 a225가 닿을 길이 없다. NaN·+Inf·음수도 `1 ≤ s < q`를 통과하지 못한다. |
| P1-2 수명 불일치 | **닫힘** | D3, spec :40(「제출 수량을 정하는 한 번」), 시험 6. 소비 자리를 submit 안으로 정해서 미관측 주기와 a221 첫 판 보류에서는 소비되지 않는다. |
| P1-3 0주 경보 | **닫힘(해소)** | 0주 제출이 생기지 않는다. engine-safety :258의 대상은 확정 하한의 0이다. |
| P2-1 판독 경로·인증 사유 | **닫힘** | D1은 `out.Reason == journal.ReasonDispatchRejected`(lifecycle.go:94, 타입 없는 상수)다. `ClassifyBrokerRefusal` 사유는 `firstNonEmpty(outcome.ReasonCode, …)`(journal/dispatch.go:159)로 따로 나와 제외된다. D2는 `opts.Retrier`를 쓴다(exitwiring.go:334·338, exit_record_only.go:15-22). |
| P2-2 체류 합 | **닫힘(조건부)** | a197 판독 주기에는 건너뛰고, 1.5초 시한과 tasks 3.4 공시가 있다. 시한의 고정 문제는 P2-A, 토큰 대기 공시는 P3-6. |
| P2-3 소수 | 설계는 **닫힘**, 시험은 **안 닫힘** | P2-B |
| P2-4 자리·순서 | **닫힘** | applyFloor(:1578) 뒤 · IssueReduction(:1596) 앞. `line`·`capped`는 :1584에서 만들어지므로 상한 뒤로 옮겨야 한다(구현 세부). |
| P2-5 spec 빈칸 | **닫힘(조건부)** | 시나리오 4개, :599 예외 MODIFIED, a221 수량 문장은 tasks 5.0(b)가 맡는다. 착지 순서는 P3-1, 문장 모순은 P2-C·P3-4. |
| P2-6 덜 파는 위험 | **닫힘** | design 「남는 위험」, proposal Impact, tasks 4.5에 있다. |
| P2-7 시험·변이 | **부분** | 소수 시험이 빠졌다(P2-B). |
| P3-1~7 | 처분대로 | P3-2 `o.clk` 요청 시작 기준은 D3에 반영됐다. 다만 변이가 없다(P3-7). |

### D1–D8 코드 전제 검증

전제가 틀린 것은 0이다. 인용 줄이 조금 어긋난 곳만 있다.
- D1:
  - 422 `insufficient-sellable-quantity` → FAILED_CONFIRMED `dispatch_rejected_by_broker`. 근거는 `refusal_code.go`의 `definitiveRefusalCodes`에 `opposite-pending-order-exists` 하나뿐이라는 점과 evidence의 execgw 탐침이다.
  - 브로커 문구 「주문수량이 일반매도가능수량을 초과하였습니다」에는 `classifyRefusalBody`(failclosed.go:233)의 「입금」 표지가 없다. 그래서 funding 사유로 새지 않는다.
- D2:
  - 「a197 단계 바로 뒤 · 로거 조기 반환 앞」은 맞다(exit_order_log.go:235-241).
  - 단 `runExternalBuyStage`는 판독 여부를 돌려주지 않는다(a197_external_opposite_buy.go:104-117). 그래서 a225가 그 사실을 알 신호(플래그)를 새로 만들어야 한다.
  - a197은 대기열을 「언제나 비움」(:105)으로 처리하지만, a225는 「유지」다. 정당한 차이지만 시험이 없다(P3-5).
- D2 판독기:
  - 확정 하한과 같은 `Retrier.Query(QueryHoldings, …SellableQuantity)` 모양이다(exitwiring.go:231-241).
  - ExitObserver에는 지금 매도가능 판독기 필드가 없다. `opts.OpenOrders` 선례(:361)처럼 새 필드를 무조건 덮는 방식이 필요하고, 시험 10이 그것을 덮는다.
- D3: 「FetchedAt = time.Now()」(sellable_qty_reads.go:44)가 맞다. 그래서 `o.clk` 요청 시작 기준이 옳다.
- D6:
  - DecisionID·intent가 무변이라는 주장과, a221 재판정이 같은 submit을 지난다는 주장은 맞다.
  - 「확정 하한 경보 `proposed` 불변」은 applyFloor가 원 `quantity`를 받는다는 점(:1863·:1899)으로 맞다.
- 인용 어긋남(P3): `exitwiring.go L325-326` → 실제 :334·:338이고, `RecordExitJudgementResult(L1510-1535)` → 실제 :1506-1533이다.

### 새 경로 점검 (지시 2의 항목별)

- **소비 의미**: submit 자리에서만 소비하므로 미관측 주기나 a221 첫 판 보류로 잃지 않는다.
  - 익절 submit이 기억을 지우는지는 문서에 없다(P3-8). 지워지더라도 결과는 HEAD와 같다.
- **5초 신선도(`o.clk`)**: 안전 회귀는 아니다(만료하면 HEAD로 돌아간다). 다만 효과가 의심된다(P2-D).
- **applyFloor와 min**: 설계는 min인데 spec 문구는 아니다(P2-C).
  - RECONCILE에서는 같은 submit의 더 새로운 매도가능 판독(확정 하한)보다 이전 주기의 낡은 값이 더 작을 수 있다. 그러면 min이 그 낡은 값을 고른다(P3-3).
- **같은 주기 a221 재판정**: 메모리 읽기라 「원장만 읽음」과 충돌하지 않는다.
  - 그러나 a221 시나리오 「재판정은 집계를 중복하지 않는다 — 브로커 조회 호출 수 … 같다」와는 문자상 충돌한다. 재판정한 손절이 거절되면 a225 판독이 1 늘기 때문이다(P3-4).
- **상한 주문이 작업 중일 때 다음 판정**: 손절 발의가 pending이라 억제된다(ratchet.go:422-425, ladder.go:440-443).
  - 그 주문이 종결된 뒤에는 남은 몫이 다시 발의된다. 근거는 `ResolvePending`(apply_hook.go:1012-1023)이고, `Completed`는 CLOSED에서만 켜진다(apply_hook·exit_state.go:986).
  - 그래서 spec :33-35는 코드와 맞다.
- **세대**: D2 재확인과 D3 키의 「세대」가 `InstanceSeq`인지 `LifecycleGeneration`인지 정해지지 않았다(P3-8). a197 선례는 `InstanceSeq`다.
- **여러 포지션**: 주기당 하나, 10초 간격이다. 늦게 읽히는 포지션은 HEAD처럼 거절이 반복되는 정도이고 그보다 나빠지지는 않는다.
- **재시작**: 기억과 간격 맵이 사라지므로 HEAD 동작으로 돌아간다. 안전 영향은 없다.

---

### 지적

### P2-A 판독 시한 1.5초가 안전을 떠받치는데 spec·변이·시험 어디에도 고정되어 있지 않다
- 자리: design D2. spec 요구 2(:39-41)에는 시한이 없다. 변이 M1~M18에 「시한 삭제」가 없다. 시험 3은 「시한 초과 → 전량」만 본다.
- 실패 입력: 구현이 `ctx(1.5s)`를 빠뜨리거나 넓힌다. 그러면 `Retrier.Query`가 `DefaultRetryPolicy`(retry.go:129-137: 3회 · Budget **8초** · backoff 최대 3초)대로 돈다.
  - 브로커가 느릴 때 거절된 손절 하나마다 주기 끝이 ~8초 이상 머문다(10초마다 반복).
  - 그동안 **모든 포지션의 다음 관측이 늦어진다**. 즉 다른 포지션의 손절이 늦어진다.
  - 시험 3의 흉내 판독기가 즉시 `DeadlineExceeded`를 돌려주면 이 변이는 살아남는다.
- 수정(문구):
  - spec 요구 2에 「판독은 1.5초 이하의 유한한 시한을 가져야 하고, 시한을 넘기면 판독 실패로 처리해야 한다(SHALL). 이 단계가 도는 시간만큼 다음 주기가 늦어질 수 있음은 운영 문서에 공시되어야 한다(SHALL)」를 넣는다(a197 요구 「주기당 한 건만」·「목록 조회는 유한한 시한」과 같은 모양).
  - 변이 M19를 추가한다: 판독 시한 삭제·확대.
  - 시험 3에 ctx가 끝날 때까지 막히는 판독기를 쓰고, 단계 소요가 1.5초 이하인지(`o.clk` 또는 실시간)를 단언하는 항목을 더한다.

### P2-B 정수 내림(M6)을 죽이는 시험이 없다. 처분 표 「P2-7 … 소수」는 사실과 다르다
- 자리:
  - design 시험 2는 「1 미만 소수」만 다룬다.
  - spec 시나리오 「소수 매도가능」(:51-53, 5.5 → 5)에 대응하는 시험이 1~12에 없다.
- 실패 입력: 매도가능 "5.5", 판정 10. M6(floor 삭제)이면 5.5주 지정가 매도가 나간다(`sellIntent`는 수량 문자열을 그대로 쓴다).
  - 시험 2의 0.5는 floor가 있든 없든 `1 ≤` 검사에서 상한 없음으로 끝나므로 M6이 살아남는다.
- 수정: 시험 2b 「매도가능 5.5 · 판정 10 → c2 sell x5」를 추가하고, M6의 처치 시험으로 지정한다.

### P2-C 「판독값 그대로」 변이(M4)를 죽이는 시험이 없고, spec 문장은 확정 하한 위로 올리는 것을 허용한다
- 자리:
  - spec :6 「그 정수 값이 1 이상이고 판정 수량보다 작으면 손절 수량을 **그 값으로 줄여야 한다**」.
  - design D6 「결과는 둘의 min」.
  - 시험 8은 「결과 min」이라고만 하고 순서를 정하지 않았다.
- 실패 입력 (a): 계좌 보유 15(사람 몫 5 포함), 엔진 포지션 10, 매도가능 15. M4(`1 ≤ s`이면 s 그대로)이면 15주를 내서 **사람 주식까지 판다**.
  - 시험 1(6 < 10)에서는 min과 「그대로」가 같아서 살아남는다.
- 실패 입력 (b): RECONCILE 확정 하한 4, 매도가능 6, 판정 10.
  - spec :6을 문자 그대로 구현하면(「판정 수량보다 작으니 6으로」) 확정 하한 4를 넘는 6이 나간다.
  - 시험 8이 「하한 > 매도가능」 순서만 쓰면 이것도 살아남는다.
- 수정(문구):
  - spec :6을 「제출 수량은 그 정수 값을 넘어서는 안 된다(SHALL NOT) — 다른 상한(확정 하한)이 이미 줄였으면 더 작은 쪽」으로 고친다.
  - 시나리오 「매도가능이 판정 수량 이상 → 판정 수량 그대로(늘지 않음)」를 추가한다.
  - 시험 8은 두 순서(하한 < 매도가능 < 판정, 매도가능 < 하한 < 판정)를 모두 고정한다.
  - 시험 2c 「매도가능 ≥ 판정(10·15) → x10」을 M4의 처치 시험으로 지정한다.

### P2-D 5초 창의 산정이 관측 fan-out과 앞선 포지션 처리 시간을 뺐다. 생산에서는 조용히 효과가 없을 수 있다
- 자리: design D3 「관측 간격 2초 + 판독 시한 1.5초 + 여유」.
- 실제 경로는 `Run`(exitloop.go:455-465)이 주기를 **끝낸 뒤** 2초를 잔다. 판독 시작부터 다음 제출까지는 다음을 모두 합한 시간이다.
  - 판독(≤1.5초)
  - 꼬리 defer(`followExitFills`·눌림 기록)
  - 2초 잠
  - `workingSet`, 시세 `observe`(브로커 GET fan-out)
  - 앞선 포지션들의 판정과 Place
- 판독 1.2초에 앞 포지션 두 개가 제출하면 5초를 쉽게 넘는다. 그러면 전량 → 거절 → 10초 간격 때문에 판독 생략이 반복된다.
  - 안전 회귀는 아니다(결과는 HEAD와 같다). 그러나 수리가 운영에서 작동하지 않아도 드러나지 않는다.
  - fake clock 시험은 이 지연을 재지 않아서 통과한다.
- 수정(문구): 둘 중 하나를 고른다.
  - (1) 기억을 「판독한 주기의 바로 다음 주기 한 번(주기 번호) ∧ 판독 요청 뒤 N초 이내」로 묶고, N은 시험 1에 실제 지연(시세·앞 포지션 Place)을 흉내 내 정한다.
  - (2) 5초를 유지하고 「쓰이지 않고 만료된 기억」을 warn 줄로 남겨(래치) 운영에서 효과를 셀 수 있게 한다.
  - 어느 쪽이든 낡은 낮은 값의 창(남는 위험)과 맞바꾸는 것이니 Manager가 정한다.

### P2-E 착지 순서가 게이트가 아니라 가정이다
이 항목은 P3-1과 같은 문제다. 하나로 다루도록 P3-1에 합쳤다. 그래서 P2는 사실상 4건이다.

---

### P3-1 a225가 a221보다 먼저 archive되면 main에 a221의 6판과 시나리오가 코드 없이 들어간다
- MODIFIED 블록에는 a221 6판 줄과 :109 시나리오(「같은 주기 안의 재판정 포함 — 「같은 관측 주기에…」」)가 있다. 이 시나리오는 a221 ADDED 요구를 가리키는데, 그 요구가 아직 main에 없다.
- 반대로 a221이 a225 뒤에 rebase 없이 archive되면 a225의 예외 문장이 지워진다.
- design의 「a221 이 먼저 착지하면…」은 조건문이고, tasks 5.0은 제목으로만 순서를 가정한다.
- 수정: tasks 5.0에 「a221 archive 전에는 a225를 archive하지 않는다. a221이 막히면 6판 줄과 :109 변경을 빼고 main 5판 위에 다시 얹는다」를 게이트 문장으로 적는다.

### P3-2 a197 건너뛰기로 대기열이 남으면, 판독이 다음 주기의 엔진 제출 뒤에 일어날 수 있다
- 경로: c1 거절 → c1 끝 a197 판독(a225 건너뜀) → c2 손절 접수 → c2 끝 a225 판독.
- 이 판독은 엔진 자신의 작업 중 매도 예약을 포함한다.
  - 대부분 0이라 무해하다.
  - 상한·확정 하한으로 줄인 엔진 주문이 작업 중이면 0이 아닌 낡은 낮은 값이 된다.
- 수정: 「포지션이 submit 자리에 다시 닿으면(결과와 무관) 그 포지션의 대기열 항목을 지운다. 다시 거절되면 다시 넣는다」.

### P3-3 RECONCILE에서는 같은 submit의 새 판독보다 이전 주기의 낡은 값이 이긴다
- applyFloor는 그 submit에서 매도가능을 새로 읽는다(exitwiring.go:231-241).
- 판독 뒤 앱 매도가 취소되었다면 min(새 하한, 낡은 a225 값)은 HEAD(새 하한)보다 덜 판다.
- 수정: 「확정 하한이 적용된(`applies`) 제출에서는 a225 상한을 쓰지 않고 기억만 지운다」 또는 남는 위험에 이 경로를 명시한다.

### P3-4 a221 시나리오와의 문자 충돌, 그리고 spec 요구 1과 2의 모순
- a221 「재판정은 집계를 중복하지 않는다 — 브로커 조회 호출 수 … 같다」: 재판정한 손절이 확정 거절되면 a225 판독이 1 는다. tasks 5.0(b)에 이 시나리오의 단서(「확정 거절 뒤 주기 끝 매도가능 판독은 제외」)를 추가한다.
- spec :6 「다음 제출에서 … 줄여야 한다(SHALL)」와 :39-40 「5초 넘으면 줄여서는 안 된다(SHALL NOT)」는 다음 제출이 5초 뒤면 서로 모순이다. :6에 「기억이 유효한(5초 이내 · 같은 세대) 다음 제출」 한정을 넣는다.

### P3-5 대기열 유지(a197 판독 주기)를 확인하는 시험이 없다
- 시험 7은 「a225 판독 0」만 본다.
- 구현이 a197처럼 대기열을 비워도 통과한다. 그러면 spec :31 「다음 주기 끝으로 미뤄진다」가 깨진다(효과만 줄고 안전은 무관).
- 수정: 시험 7에 「다음 주기 끝 판독 1」 단언을 추가한다.

### P3-6 공시 범위
- tasks 3.4 공시에 a197 spec이 SHALL로 적은 「시한으로 끊을 수 없는 인증 토큰 획득 대기」가 빠졌다. 경로는 `getAcct` → `ensureAccountSeq`·토큰(official/client.go:304-311).
- 성공한 판독은 `Gate.RecordSuccess(QueryHoldings)`(retry.go:366-369)를 부른다. 그래서 단일 종목 판독이 진입 게이트의 holdings 신선도(60초, retry.go:200)를 새로 찍는다. 대사의 holdings 조회가 멎어도 진입 게이트가 열린 채로 남을 수 있다(확정 하한 선례와 같음).
- 계좌 예산이 켜진 배선(gateway.go:349-356 `NewEnginePollRetrier`)에서는 a225 판독이 확정 하한과 같은 `holdings` poll key를 쓴다. 이 판독이 429 힌트(≤30초)를 남기면 다음 주기의 확정 하한 판독이 `ErrObservationDeferred` → applyFloor 오류 → "0"주(exitloop.go:1858-1865)가 될 수 있다. 성립 조건은 RECONCILE ∧ 429다.
- 셋 모두 design 「남는 위험」과 issues에 적는다.

### P3-7 변이 원장 보강
- M9(「판독 실패 시 0 기억」)는 D5의 `1 ≤` 가드 때문에 **동등 변이**다. 「판독 실패 시 직전 기억 유지」로 바꾼다.
- 「신선도 기준을 판독 완료 시각·`FetchedAt`으로」 변이가 없다. 그러면 창이 ≤1.5초 길어진다.
- 단계 패닉 격리: a197은 `recover`로 관측 루프를 지킨다(a197_external_opposite_buy.go:111-115). design에는 a225 단계의 recover, 그리고 `opts.Retrier`·판독기가 nil일 때 판독 실패로 처리하라는 문장이 없다. 판독기가 nil이면 `Retrier.Query`의 nil 수신자가 `r.poll`에서 패닉하고 Run goroutine이 죽는다. 문장 하나와 시험 하나를 추가한다.

### P3-8 정의가 빠진 것
- 「세대」가 `InstanceSeq`인지 정해야 한다(a197 선례 `externalBuyItemCurrent`).
- 익절 submit이 기억을 소비하는지 정해야 한다.
- a225 판독의 계좌 예산 우선순위(a197은 `Critical`)가 정해지지 않았다.
- 인용 줄 어긋남: exitwiring.go :334·:338, exitloop.go :1506-1533.

---

### 확인했으나 문제없음
- 거절 갈래(:1682-1697)의 열 조건과 a197 조건은 사유로 서로 배타다.
- 409 → IN_DOUBT → 열리지 않는다(journal/dispatch.go:338-353). 이 공시는 tasks 4.5에 있다.
- 남은 몫 재발의 근거(ResolvePending, CLOSED에서만 Completed)는 spec 시나리오 :33-35와 맞다.
- 엔진 손절 수량은 정수다(`ProjectWholeShares` snapshot.go:73-94).
- 단일 goroutine이므로 새 map에 잠금이 필요 없다.

### 안 본 것
- 시험 · logic-map · 변이 실행. 결과 주장은 전부 코드 읽기에 근거한다.
- ai-memory · Hindsight recall. 코드 근거 리뷰로 갈음했다.
- a090 · a091 · a163 · a166 · a197 census와 핀 파일 본문, obs 이벤트 등록부.
- `docs/operations.md` 현재 본문.
- a207 해소 알림 문구(구현 1.3으로 미뤄짐).
- 장 밖 매도가능 값, 앱 매도가 공식 매도가능에 반영되는지, 「보유 이하 · 매도가능 초과」 응답 모양. 모두 미측정 가정이며 design에 이미 적혀 있다.
- 계좌 예산이 운영에서 켜져 있는지(P3-6 세 번째 항의 전제).

남은 위험: P2-A·P2-C를 문구로 고정하지 않고 구현하면, 시험 1~12가 모두 초록인 채로 다음 두 회귀가 통과할 수 있다. 하나는 「모든 포지션의 다음 관측이 거절된 손절당 ~8초 늦어짐」, 다른 하나는 「상한이 판정 수량이나 확정 하한 위로 올라감」이다.

## r2 Manager 처분 · freeze (2026-12-04)

| 항목 | 처분 | 반영 자리 |
|---|---|---|
| P2-A 판독 시한 미고정 | 수용 — spec 요구 2 에 「1.5 초 이하 유한 시한 · 초과 = 판독 실패」 · 공시 SHALL, M19, 시험 3 막히는 판독기 | spec, design D2 · 시험 3 · M19 |
| P2-B 소수 시험 없음(r1 처분 표 P2-7 정정) | 수용 — 시험 2b(5.5 → x5), M6 처치 | design 시험 2b |
| P2-C 판독값 그대로 · 하한 위 | 수용 — spec 「판정 수량을 넘지 않는다」 · 「확정 하한 적용 제출에서는 쓰지 않는다」, 시나리오 2, 시험 2c · 8 두 순서, M4 · M23 | spec 요구 1, design D5 · D6 |
| P2-D 5 초 창이 운영에서 무효일 수 있음 | **Manager 결정** — 유효 조건을 「판독한 주기의 바로 다음 주기 ∧ 판독 요청 뒤 10 초 이내」 로, 쓰이지 않고 만료되면 warn(래치). 낡은 낮은 값 창은 한 주기 · ≤ 10 초로 공시 | design D3 · 남는 위험, spec 요구 2, proposal |
| P2-E → P3-1 착지 순서 | 수용 — tasks 5.0 게이트 문장 | tasks 5.0 |
| P3-2 다음 주기 엔진 제출 뒤 판독 | 수용 — submit 재도달 시 대기열 지움, M24 | design D2 · 시험 7 |
| P3-3 확정 하한보다 낡은 값이 이김 | 수용 — 확정 하한 적용 제출에서 a225 상한 미사용 | design D6 · 시험 8 · M23 |
| P3-4 a221 시나리오 · 요구 1/2 모순 | 수용 — 요구 1 에 「기억이 유효한」 한정, a221 시나리오 단서는 tasks 5.0(b) | spec, tasks 5.0 |
| P3-5 대기열 유지 시험 | 수용 — 시험 7 다음 주기 판독 1 | design 시험 7 |
| P3-6 공시 범위 | 수용 — 토큰 대기 공시, holdings 신선도 · 예산 429 는 남는 위험 · issues | design D8 · 남는 위험, tasks 3.4 · 4.5 |
| P3-7 변이 보강 · 패닉 격리 | 수용 — M9 재정의, M20 · M21, nil · recover 문장, 시험 13 | design D2 · 변이 원장 |
| P3-8 정의 누락 | 수용 — 세대 = `InstanceSeq`, 모든 submit 이 소비 · 상한은 보호만(시험 14), 예산 우선순위 `Critical`, 인용 줄 정정 | design D2 · D3 |

**Manager freeze(2026-12-04)**: r2 가 최종 회차. BLOCKER · P1 0, P2 전부 문구 · 시험 · 변이로 처분 — 재설계 없음. `openspec validate --strict` rc 0. 구현(1.3 · 1.4 이후)은 v2+r2 기준.

**Manager 승인 — base 재고정 `c95e5c8dc` → `1f1a82fa0`(2026-12-05, WORKFLOW 「사람 승인 base 재고정」 2)**:
착지 기록(`landed-commit.txt` = `9f7ce8a90`) 뒤에도 옛 base 창 `c95e5c8dc..9f7ce8a90` 에 병합된 a221 착지 몫 함수 7(ObserveOnce · workingSet · record ·
clearTheSymbol · Journal.ReleaseClearedExitProposal · TestA220OneRCrossingKeepsJudging · TestABreachDisplacesAnOutstandingTakeProfit)이 남아 required 11 · rc 1
(a225 의 리뷰 수리 Go 커밋 `3edf89c6a` · `9f7ce8a90` 이 origin/main 병합 `f46b7d90a` 뒤라 착지를 병합 앞에 둘 수 없음).
귀속 실측(1): 옛 base 이후 자기 비병합 Go 커밋 6(`2749405cf` · `506d638c8` · `c859998ea` · `22f725e25` · `3edf89c6a` · `9f7ce8a90`) — 고친 **기존** 함수는
submit · applyFloor · endExitOrderCycle · Context.ExitObserver 넷뿐(`3edf89c6a` 의 exitloop.go 는 구조체 필드만, 나머지는 새 파일). 넷 모두 fresh 번들로 덮임 —
새 base `1f1a82fa0` 측정 「required 4 function(s) … evidence complete or diff-proven exempt」 rc 0(종결 에이전트 임시 worktree 측정, 로그 scratchpad `a225-close/measure-base-1f1a.log`).
a221 함수 7 은 자기 커밋 어디에도 없음(a221 착지 `1f1a82fa0` 몫, a221 은 자기 게이트에서 그 번들로 통과). 승인: base 를 `1f1a82fa0` 으로 재고정, `base-commit.txt` 단독 커밋.
