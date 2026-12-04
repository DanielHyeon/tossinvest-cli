# a225 design

## 근거

- 증거: `analysis/evidence.md`(1차 — 원장 경로, 분기 7 조건, 후보 G1~G4), `analysis/evidence-r2.md`(2차 — 원장 밖 앱 매도 H~K), 탐침 `probe*.txt`,
  AST `ast-evidence/` · `ast-evidence-r2/`. 기준 main c95e5c8dc.
- Manager 확인(코드, c95e5c8dc):
  - 거절 갈래: `submit` default 갈래(exitloop.go L1683-1697) — `alertProposalRefused` 뒤 a197 대기열 · `release(ProposalRefused)`.
  - 사유: `out.Reason = ReasonCode(res.ReasonCode)`(gateway.go L756). status 확정 거절(400 · 401 · 403 · 404 · 405 · 415 · 422, dispatch.go L349-355)과
    목록 밖 422 code 는 `journal.ReasonDispatchRejected`(`dispatch_rejected_by_broker`, 타입 없는 상수 — `execgw.ReasonCode` 와 비교 가능).
    반대 미체결은 `ReasonOppositePendingOrder`, 인증 · 동의 · 자금 거절은 `ClassifyBrokerRefusal` 사유(failclosed.go L157-189)로 따로 나옴. 409 는 IN_DOUBT.
  - 주기 끝: `endExitOrderCycle`(exit_order_log.go L235) 첫 문장이 `runExternalBuyStage`(a197).
  - 매도가능 판독기: `official.SellableQuantity`(sellable_qty_reads.go) — 빈 값 · 해석 실패를 **오류 없이 0** 으로 돌려줌(L16-18 · L40-46, market_reads.go
    `parseDecimal`), `FetchedAt` 은 `time.Now()`. 확정 하한(exitwiring.go L231-241)이 같은 판독기를 씀.
  - exit goroutine 의 브로커 조회는 기록 전용 retrier(`opts.Retrier` = exitSideRetrier, exitwiring.go :334 · :338 · exit_record_only.go L15-22)로만 —
    공유 retrier 는 401 에서 원격 통지를 동기로 기다림(retry.go L353-360 · L405-425, engine-safety exit goroutine SHALL).
  - 수량 자리: `submit` 의 `applyFloor`(L1578) 뒤 · `IssueReduction`(L1597) 앞에서 Guardian 결정 수량과 Place 수량이 정해짐. 발의는 submit 전에
    `RecordExitJudgementResult`(L1506-1533)가 무장. 엔진 손절 수량은 정수(`ProjectWholeShares`, exitpolicy/snapshot.go L73-94), 매도가능은 float.
- 운영 측정(Manager, 저널 사본 · 개수만, 2026-12-04): proposal 「Why」.
- freeze 적대 리뷰 r1(`review.md`): BLOCKER 0 · P1 3 · P2 7 · P3 7 — 아래 결정에 처분 반영.
- freeze 적대 리뷰 r2(최종, `review.md`): BLOCKER 0 · P1 0 · P2 5(E 는 P3-1 로 합침) · P3 8 — 조건부 freeze, 처분 반영(「r2」 표지).

## 결정

- D1 열 조건(r1 P2-1): `isProtective(proposal) ∧ out.State == FAILED_CONFIRMED ∧ out.Reason == journal.ReasonDispatchRejected`. 반대 미체결(a197 몫) ·
  인증 · 동의 · 자금 거절(`ClassifyBrokerRefusal` 사유) · 익절 · 모호 · 브로커 전 거절은 열지 않는다. 거절 code 로 더 가르지 않는다(사용자 결정 —
  「보유 이하 · 매도가능 초과」 응답 code 미측정). 그래서 장 시간 밖 거절(`order-hours-closed`)에도 열린다 — 비용은 D2 간격으로 묶이고, 그 판독값은 D5 규칙상
  손절을 늦추지 못한다. 판정 경로에서는 대기열에 넣기만 한다(브로커 호출 · 원장 쓰기 0 — a197 D1 모양).
- D2 판독(r1 P2-1 · P2-2): 주기 끝(`endExitOrderCycle`, a197 단계 바로 뒤 · 로거 조기 반환 앞). 그 주기에 a197 단계가 브로커 판독을 했으면 a225 는 건너뛴다
  (대기열 유지 — 주기 끝 체류 합 상한). `runExternalBuyStage` 는 판독 여부를 돌려주지 않으므로 그 사실을 a225 가 알 신호를 새로 둔다(r2 D2 확인).
  주기당 한 포지션(가장 오래 안 읽은 것), 포지션별 재읽기 간격 ≥ 10 초. 판독 직전 원장으로 그 포지션이 열려 있고 같은 세대(`InstanceSeq` — a197
  `externalBuyItemCurrent` 선례, r2 P3-8)인지 재확인(아니면 대기열에서 뺌). 그 포지션이 판독 전에 submit 자리에 다시 닿으면(결과 무관) 대기열 항목을 지운다 —
  다시 확정 거절되면 다시 넣는다(r2 P3-2: 엔진 자신의 작업 중 매도를 품은 판독 방지).
  호출은 `opts.Retrier.Query(ctx(1.5 s), execgw.QueryHoldings, …)` — 기록 전용 retrier. **시한 1.5 초는 안전 조건**이다(r2 P2-A): 시한이 없으면
  `DefaultRetryPolicy`(retry.go:129-137, 3 회 · 예산 8 초)대로 돌아 거절된 손절마다 모든 포지션의 다음 관측이 ~8 초 늦는다. 시한 초과 = 판독 실패.
  판독기 · retrier 가 nil 이면 판독 실패로 처리하고, 단계는 a197 처럼 `recover` 로 관측 루프를 지킨다(r2 P3-7). 계좌 예산 우선순위는 a197 선례(`Critical`).
  성공한 판독은 확정 하한과 같이 holdings 신선도 도장을 찍는다(선례 동일, 남는 위험).
- D3 기억 · 소비(r1 P1-2, r2 P2-D): 포지션 id → {세대, 정수 매도가능, 판독한 주기 번호, 판독 요청 시작 시각(`o.clk`)}. 메모리만(재시작하면 잃음 → 종전 동작).
  **그 포지션의 submit 자리에 닿을 때만 소비**(보호 · 익절 무관, 상한이 걸리든 안 걸리든 지움 — 상한은 보호 손절에만 건다, r2 P3-8).
  유효 조건은 **판독한 주기의 바로 다음 주기 ∧ 판독 요청 시작으로부터 10 초 이내**(Manager 결정, r2 P2-D: 5 초는 2 초 잠 · 시세 fan-out · 앞 포지션 제출을
  빼고 산정해 운영에서 조용히 무효일 수 있었다. 주기 번호로 묶어 창을 한 주기로 한정하고, 10 초는 느린 주기의 상한). 유효 조건 밖이면 쓰지 않고 지우며,
  쓰이지 않고 만료된 기억은 warn 한 줄(포지션별 래치)로 남겨 효과를 운영에서 셀 수 있게 한다. 닫힌 포지션의 기억은 주기 끝에서 지운다(a218 `givebackMarked` 선례, r1 P3-1).
- D4 정수화(r1 P2-3): 정수 매도가능 = floor(판독값). 판독값이 0 · 음수 · 1 미만 · 해석 불가이면 기억하지 않는다(아래 D5).
- D5 상한 규칙(r1 P1-1 · P1-3, r2 P2-C): **`1 ≤ 정수 매도가능 < 판정 수량` 일 때만** 제출 수량을 정수 매도가능으로 줄인다 — 제출 수량은 판정 수량을 넘지 않는다
  (매도가능 ≥ 판정 수량이면 판정 수량 그대로, 사람 몫 보유를 팔지 않는다). 그 밖(0 · 판독 실패 · 낡음 · 세대 다름 ·
  매도가능 ≥ 판정 수량)은 판정 수량 그대로(HEAD 와 같음). **a225 는 손절을 0 주로 만들거나 제출을 막지 않는다** — 거짓 0(빈 값 · 해석 실패가 0 으로 읽힘),
  낡은 0(판독 뒤 사람이 앱 매도를 취소), 장 밖 0 이 손절을 늦추는 길이 없어진다. 그래서 engine-safety 「보호 청산의 0주 제출」 critical(:258)에 새로 닿지 않는다.
- D6 자리(r1 P2-4, r2 P2-C · P3-3): 상한은 `submit` 안 `applyFloor` 뒤 · `IssueReduction` 앞 한 자리 — Guardian 결정 수량 = Place 수량, DecisionID · ProjectedQuantity ·
  intent 무변(applyFloor 선례). 주문 줄 `line` · `capped` 는 상한 뒤에 만든다. **확정 하한이 적용된(`applies`) 제출에서는 a225 상한을 쓰지 않고 기억만 지운다** —
  확정 하한은 그 submit 에서 매도가능을 새로 읽으므로 이전 주기의 a225 값보다 새것이다(낡은 값이 이기는 경로 제거). 확정 하한 경보의 `proposed` 는 종전 그대로.
  a221 재판정(judge → record → submit)도 같은 submit 을 지나므로 자동 적용 — 메모리 읽기라 a221 「원장만 읽음 · 브로커 조회 추가 0」 과 충돌 없음.
- D7 알림(r1 P1-3 · P3-3): 새 critical 없음. 상한이 걸린 제출에 warn 줄 한 줄(포지션별 연속 구간 래치) — 「매도가능이 판정 수량보다 작아 손절을 N 주만
  냈다(판정 M 주) — 원장 밖 매도(앱 주문 등) · 원장 매도 · 원장/브로커 보유 표류일 수 있음, 남은 몫은 덮는 주문이 없으면 다음 판정 전까지 보호되지 않음」
  (구현 리뷰 r1 P3-2 · gstack P3-B — 원인을 단정하지 않음). 상한 · 만료 줄은 submit 에서 대기열에만 넣고 주기 끝에 줄마다 recover 로 씀(구현 리뷰 r1 P1-1, a129 규칙). 판독 실패는 warn 한 줄(래치). 가격 · 계좌 원문 금지, 수량은 기존 exit 주문 줄 관례.
  a207 해소 알림 문구가 상한 부분 접수를 「막힘 풀림」 으로 오해시키는지는 구현 1.3 에서 확인해 Manager 에 보고(문구만, 판정 무변).
- D8 범위: 정상 경로(거절 없는 첫 제출) 조회 0 · 동작 바이트 동일. 토글 없음(결함 수리 — r1 P3-5: 되돌리는 길은 이미지 롤백뿐, 사용자 결정으로 기록).
  원장 · 스키마 · config 무변. `docs/operations.md` 에 주기 끝 판독 체류 공시(a197 선례, r1 P2-2) — 시한 1.5 초, 시한으로 끊을 수 없는 인증 토큰 획득 대기(`getAcct` → `ensureAccountSeq`, r2 P3-6).

## 남는 위험 (r1 P2-6 — 공시)

- 낡은 낮은 값으로 덜 팖: 판독(주기 k 끝) 뒤 사람이 앱 매도를 취소하면 k+1 손절은 판독값만큼만 나간다(HEAD 는 이 경우 전량 접수). 창은 판독 요청부터 제출까지
  한 주기 · ≤ 10 초(D3, r2 P2-D), 한 번 쓰기. 남은 몫은 상한 주문이 종결된 뒤 다음 판정이 전량으로 다시 낸다(최소 한 주기). 상한 주문이 지정가로 남아 체결되지 않으면 a167 미구현 범위.
- 상한 주문이 작업 중인 동안 남은 몫은 보호되지 않는다 — 확정 하한과 같은 성질(main exit-policy :64 의 RECONCILE 문장 밖).
- 409 · 부분 접수 · 전량 접수 응답이면 D1 이 열리지 않는다(미측정, issues).
- (r2 P3-6) 인증 토큰 획득 대기는 시한으로 끊을 수 없어 주기 끝 체류가 그만큼 늘 수 있다(a197 과 같음). 성공한 단일 종목 판독이 진입 게이트 holdings 신선도(60 초)를
  새로 찍어 대사 holdings 조회가 멎어도 진입 게이트가 열린 채 남을 수 있다(확정 하한 선례와 같음). 계좌 예산이 켜진 배선에서는 같은 `holdings` poll key 라
  a225 판독의 429 힌트가 다음 주기 확정 하한 판독을 미뤄 RECONCILE 종목 손절이 그 주기 0 주가 될 수 있다(RECONCILE ∧ 429 ∧ 예산 ON — 운영 예산은 OFF).

## 시험 (RED → GREEN)

1. (RED) 원장 밖 매도 4 · 보유 10 · 흉내 브로커(매도가능 = 보유 − 브로커 미체결 매도, 넘으면 422 확정 거절): c1 sell x10 거절 → 주기 끝 판독 1 → c2 sell x6 접수
   · warn 1. 같은 하네스에서 **양성 대조**(판독 > 0)와 정상 경로 판독 0 을 짝지음(r1 P2-7). evidence-r2 탐침 H 를 뒤집음.
2. 매도가능 0 · 판독 응답 필드 없음(빈 값) · 1 미만 소수: c2 전량 제출(HEAD 와 같음), 제출 억제 0.
   2b (r2 P2-B, M6 처치) 매도가능 5.5 · 판정 10 → c2 sell x5. 2c (r2 P2-C, M4 처치) 매도가능 10 · 15(사람 몫 포함) · 판정 10 → c2 sell x10.
3. 판독 오류 · 시한 초과: c2 전량, warn 1. (r2 P2-A, M19 처치) ctx 가 끝날 때까지 막히는 판독기 → 단계 소요 ≤ 1.5 초(+여유) 단언.
4. 낡은 기억(다음 주기 아님 · 10 초 초과) · 다른 세대 · 닫힌 포지션 · 판독 전 닫힘: 상한 없음 · 판독 생략. 쓰이지 않고 만료 → warn 1(래치).
5. 열 조건 밖: 익절 거절 · 반대 미체결 · 인증 거절 사유 · IN_DOUBT · 브로커 전 거절 → 대기열 0 · 판독 0.
6. 한 번 쓰기: c2 에 상한 소비 → c3 는 새 판독 없으면 상한 없음. 시세 미관측 주기에는 소비되지 않음(제출 자리에 안 닿음).
7. 여러 포지션 거절: 주기당 판독 1, 다음 주기 다음 포지션. a197 과 같은 주기: a197 판독한 주기엔 a225 판독 0 **이고 다음 주기 끝 판독 1**(r2 P3-5).
   판독 전에 그 포지션이 submit 에 다시 닿으면 대기열에서 빠짐(r2 P3-2).
8. 확정 하한과 함께(r2 P3-3): 확정 하한이 적용된 제출은 a225 상한 미사용 · 기억 지움 — 하한 < 매도가능, 매도가능 < 하한 두 순서 모두 결과 = 확정 하한. 경보 `proposed` 불변.
9. 원장 경로(evidence 탐침 P2 — flatten-all 매도 작업 중): c2 매도가능만큼 접수.
10. 생산 배선: `Context.ExitObserver` 가 판독기와 기록 전용 retrier 를 호출자 값과 무관하게 채우는지 — 역할 검사(exitwiring.go `OpenOrders` 선례).
11. 전용 로거 없이도 단계가 돎(a197 §4-13 대응).
12. a090 · a091 · a163 · a166 · a197 census · 핀, obs 이벤트 등록 — 무편집 통과 또는 이유 하나로만 갱신.
13. (r2 P3-7) 판독기 · retrier nil, 판독기 패닉: 판독 실패로 처리 · 관측 루프 계속 · c2 전량.
14. 익절 submit 이 기억을 소비하되 상한은 걸지 않음(r2 P3-8).

## 변이 원장

M1 확정 거절 검사 삭제 · M2 사유 일치 → 불일치(인증 사유에 열림) · M3 isProtective 제거(익절에 열림 · 익절에 상한) · M4 상한 min → 판독값 그대로(시험 2c) ·
M5 `1 ≤` 하한 삭제(0 으로 억제) · M6 floor 삭제(소수 수량, 시험 2b) · M7 낡음 검사 삭제 · M8 세대 검사 삭제 · M9 판독 실패 시 직전 기억 유지(r2 P3-7 — 0 기억은 동등 변이) · M10 한 번 쓰기 삭제 ·
M11 판독 전 재확인 삭제 · M12 주기당 한 포지션 → 전부 · M13 재읽기 간격 삭제 · M14 a197 판독 주기 건너뛰기 삭제 · M15 판독을 submit 거절 갈래 안으로(판정 경로 브로커 호출) ·
M16 상한을 `IssueReduction` 뒤로 · M17 단계를 로거 조기 반환 뒤로 · M18 공유 retrier 사용 · M19 판독 시한 삭제 · 확대(시험 3) · M20 신선도 기준을 판독 완료 시각 ·
`FetchedAt` 으로 · M21 단계 `recover` 삭제(시험 13) · M22 다음 주기 검사 삭제 · M23 확정 하한 적용 시 a225 상한 사용(시험 8) · M24 submit 재도달 시 대기열 지움 삭제 ·
그 밖에 FLM 이 찾은 분기.

## 롤백 · 배포

- 롤백 = 직전 이미지. 메모리 상태만이라 데이터 무관. 배포 창은 일반 교체 규칙.
- a221 과의 순서(r2 P3-1 — 가정이 아니라 게이트, tasks 5.0): a221 archive 전에는 a225 를 archive 하지 않는다. a221 이 먼저 착지하면 a225 는 main 병합 뒤 a221 ADDED 「재판정 손절 수량은 새로 읽은 보유 수량」 문장을 「판정 수량 — 제출 상한(확정 하한 · 매도가능
  상한)은 그 뒤에 적용」 으로 MODIFIED 한다(r1 P2-5).
