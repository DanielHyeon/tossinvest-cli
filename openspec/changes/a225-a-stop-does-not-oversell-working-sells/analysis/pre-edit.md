# a225 Pre-Edit 선언 (tasks 2.1, 2026-12-05, freeze `8924b229e` 기준)

Manager 문서(proposal · design · spec · review)는 무편집 — 이 선언은 구현자 산출물로 여기 둔다(a222 는 review.md 에 두었음).

```text
Pre-Edit Gate:
- change id / task id: a225-a-stop-does-not-oversell-working-sells / 2.1 (구현 3.1~4.2)
- 대상 심볼(패키지.함수):
  생산(기존 함수 본문 편집, gate ⑤ 번들 넷) —
    engine.ExitObserver.submit            : ① 상한 자리 한 곳(applyFloor 뒤 · line 앞) ② B15 default 안 대기열 넣기 한 갈래
    engine.ExitObserver.applyFloor        : 반환값에 applies bool 하나(return 8 곳의 값만) — Manager Q1(b) 「확정 하한 적용 제출엔 a225 상한 미사용」 판별용
    engine.ExitObserver.endExitOrderCycle : a197 호출 전 「a197 이 이 주기에 판독함」 판별 한 줄(Q2 가) + a197 뒤 a225 단계 호출 한 줄
    engine.Context.ExitObserver           : 판독기 배선 한 줄(opts.Sellable = c.Official — 호출자 값과 무관하게 덮음)
  생산(함수 아님) — ExitObserverOptions 필드 Sellable(SellableReader), ExitObserver 필드(대기열 · 기억 · 마지막 판독 시각 · warn 래치).
  새 파일 internal/app/engine/a225_sellable_cap.go(열 조건 · 대기열 · 주기 끝 단계 · 상한 · warn 줄 — 새 함수).
  재사용(무편집): externalBuyItem · externalBuyItemCurrent(a197 M-3 재확인 판정식 — 세대 = InstanceSeq).
  시험 — 새 파일 a225_sellable_cap_test.go · a225_sellable_cap_internal_test.go, 증거 탐침 처분(§5-b 승인표).
- CodeGraph definition/callers/callees/impact: (1.6.7, primary checkout — Go = base 바이트) submit 호출자 1(record L1532),
  endExitOrderCycle 호출자 1(ObserveOnce defer L524), Context.ExitObserver 호출자 16(cmd/tossctl engine.go + 시험),
  applyFloor 호출자 1(submit L1578 — rg 실측, 시험 참조는 a087 호출 순서 핀 이름 비교뿐).
- CodeGraphContext 후보와 evidence reconciliation: not-applicable(CGC 미가동).
- 기존 동작 파악 근거: edit-surface.md §1~§6, pre-edit FLM/BTM 번들 넷(function-logic/), 증거 evidence.md · evidence-r2.md.
- Function Logic Map / Branch Test Map: function-logic/ 의 submit · applyFloor · endExitOrderCycle · Context.ExitObserver(편집 전 판).
- upstream 상속 테스트 영향: 0 예상 — 새 필드 nil 기본(하네스 종전 동작), 생산 조립 시험 중 보호 손절 확정 거절 0(edit-surface §5-a).
  applyFloor 반환값 추가는 호출자 하나(submit)라 시그니처 영향 그 안에서 닫힘.
- 실패 테스트 선행 작성: yes(3.1 RED — analysis/tdd/red.txt)
- 설정·DB·journal 변경과 rollback: 없음(스키마 · config · 원장 쓰기 무변, 메모리 상태만). 롤백 = 직전 이미지(데이터 무관).
- 안전 불변식 §0 위반 여부 검토: 통과(아래)
```

## 불변식 근거

- **4(손절 · 비상 청산 즉시성)**: 판정 경로에는 메모리 읽기 · 쓰기만 더함(대기열 넣기 · 기억 소비) — 브로커 호출 0. 판독은 주기 끝(모든 판정 · 제출 뒤)에서만,
  시한 1.5 초(design D2 — 안전 조건, M19), 기록 전용 retrier. a197 이 그 주기에 판독했으면 건너뜀(체류 합 상한). 상한은 수량을 줄이기만 하고 0 주 · 억제를 만들지 않음(D5) —
  `1 ≤ 정수 < 판정 수량` 밖이면 판정 수량 그대로(HEAD 와 같음). 판독 실패 · nil · 패닉 · 낡음은 전부 「상한 없음」.
- **6(손절 · 익절 · 사이징은 보수 방향만)**: 제출 수량 ≤ 판정 수량(min 만), 상한은 보호 손절에만(익절은 소비만, r2 P3-8). 확정 하한이 적용된 제출에서는 a225 상한을 쓰지 않음(D6) —
  그 제출에서 새로 읽은 값이 이김. 손절이 덜 나가는 방향의 남는 위험(낡은 낮은 값 — 한 주기 · ≤ 10 초 창)은 design 「남는 위험」 공시 · issues.
- **1 · 7(실계좌 · 토글)**: 시험은 흉내 브로커 · 가짜 판독기뿐. 토글 없음(design D8 — 결함 수리, 이미지 롤백).
- **정상 경로(거절 없는 첫 제출) 조회 0 · 바이트 동일**: 대기열이 비면 단계는 기억 정리만 하고 반환. 판독기 nil 하네스 = 종전 동작.

## 토글 무관 동작 변화

확정 거절(`dispatch_rejected_by_broker`)된 보호 손절이 있는 주기에만: 주기 끝 매도가능 판독 1 회(주기당 한 포지션 · 포지션당 10 초 간격), 다음 주기의 그 포지션 손절 수량이
`1 ≤ floor(매도가능) < 판정 수량` 이면 줄어듦, warn 줄(`exit.proposal_capped`, stage 셋). 그 밖은 HEAD 와 같음.

## design 과 구현이 갈리는 곳(문서 무편집 — 보고)

1. **applyFloor 편집 추가**: Manager Q1(b) · design D6 「확정 하한이 적용된(`applies`) 제출에서는 a225 상한 미사용」 을 지키려면 submit 이 `applies` 를 알아야 하는데,
   지금 applyFloor 반환값 (수량, capped, err) 로는 「적용됐지만 하한 ≥ 수량」 과 「적용 안 됨」 이 같음. 그래서 applyFloor 반환값에 `applies` 를 더함 — 기존 함수 하나(번들 하나) 추가,
   edit-surface §2 의 「applyFloor 무편집」 판정을 정정. 판독을 다시 하는 대안(ConfirmedFloor 재호출)은 브로커 조회 추가라 버림.
2. **「판독한 주기의 바로 다음 주기」 의 구현**: 주기 번호 필드를 따로 두지 않고, 기억의 수명을 「판독한 단계 → 다음 단계 시작」 으로 묶음 — 주기 끝 단계가 맨 먼저
   그 앞의 모든 기억을 지움(쓰이지 않았으면 만료 warn, Manager Q3 가). 판독은 언제나 주기 끝이고 다음 단계 사이에 있는 submit 은 정확히 다음 주기의 것이라 같은 조건.
   M22(다음 주기 검사 삭제) = 이 정리 삭제.
3. **retrier nil**: `NewExitObserver` 가 Retrier 를 필수로 검사하므로(exitloop.go L367) 조립된 관측기에서 retrier nil 은 생기지 않음 — 가드는 두되(판독 실패 처리) 시험 13 의 retrier nil 갈래는 not-applicable.
