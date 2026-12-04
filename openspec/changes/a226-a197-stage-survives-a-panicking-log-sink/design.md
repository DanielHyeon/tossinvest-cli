# a226 Design

근거: `analysis/ast-evidence/`(tools/logic-map, base `c7fec3694`) · `analysis/census.md` · `analysis/probe.txt` · `analysis/realism.md`. 줄 번호는 base 기준이다.
분기 · 호출 자리 주장은 AST 열거만 근거로 쓴다.

## 결정

- **D1 a197 — 쓰기 한 곳에서 회수.** `externalBuyLog`(AST: defer 없음, B2 if L445 → L446 `ExitOrderLog.Warn`, 아니면 L449 `Event`)의 줄 쓰기를
  그 쓰기만 감싼 recover 안에서 한다. 호출 자리 9(처리기 L114, `handleExternalBuy` L141 · L151 · L155 · L163 · L168 · L172 · L214, `recordExternalBuyCritical` L430)는
  손대지 않는다 — 한 함수에서 닫는다(자리마다 베끼면 새 호출이 빠진다). 단계의 패닉 회수 처리기(`runExternalBuyStage` L112-116)는 그대로 둔다 — 그 처리기의 줄도 이 함수를 지나 회수된다.
  회수 범위는 `ExitOrderLog.Warn/Event` 호출 하나다 — 인자 조립 · nil 판정은 회수 밖(그 안에 패닉 길은 없지만, 회수가 넓어지면 다른 결함을 삼킬 수 있어 a129 규칙대로 좁힌다).
- **D2 a218 — 쓰기 한 곳에서 회수.** `givebackFailed`(AST: defer 없음, B1 if L143 → L145 `GivebackLog.Warn`, B2 if L150 → L151 `GivebackLog.Warn`)의 두 쓰기를 각각 그 쓰기만 감싼
  recover 안에서 한다. 호출 자리는 둘뿐이다(AST · rg 전수 일치: 처리기 L79, 본문 L121). 래치 상태(`givebackFailClass` · `givebackFailRepeats` · `givebackFailLoggedAt`)의
  갱신 순서 · 값은 싱크가 정상일 때 종전과 바이트 같다. 쓰기가 회수되면 그 줄만 유실되고 상태는 정상 쓰기와 같게 갱신한다(B2 의 반복 집계 초기화 포함) —
  싱크가 망가진 동안 같은 줄을 주기마다 다시 시도하지 않게.
- **D3 회수의 범위.** 새 회수는 로그 쓰기 호출만 감싼다. 판독기 · 취소 · 원장 · 기록 핸들(`GivebackMarks.Record`)의 패닉은 종전대로 단계 · 기록의 처리기(`runExternalBuyStage` L112 ·
  `recordGivebackMarks` L77)가 회수하고, 그 처리기의 줄은 D1 · D2 로 회수된다. 회수된 쓰기는 다시 쓰지 않는다(쓰기 대상이 원인일 수 있음 — `sourceAgeRecovered` 선례).
- **D4 토글 · 정상 경로.** 토글 없음(결함 수리). 싱크 정상 = 줄 · 래치 · 판정 바이트 동일. a197 토글 거짓이면 단계가 안 열리고, a218 토글 거짓이면 `recordGivebackMarks` 가
  B1 if L74 → 반환 L75 로 돌아와(AST) 두 함수가 불리지 않는다 — upstream 동일.
- **D5 범위 밖(issues).** 같은 싱크의 다른 무보호 쓰기 — `logUnobserved`(a090, 탐침 (e) 로 재현), `noteQuoteCurrency`, `logZeroFloor`, `c.Log` 를 넘겨받는 부품 12 자리,
  인증 기한 감시 `attestation_watch.go:356`(관측 루프 밖) — 는 이 change 가 고치지 않는다. spec 요구는 a197 단계 · a218 기록으로 한정한다.

## 시험 (RED 는 탐침 `a226_evidence_probe_test.go` 를 뒤집어 정식 시험으로)

1. a197 판독 실패 줄(L163) · 판독기 없음 줄(L155) · 빈 목록 줄(L172, `Event` 갈래)에서 싱크가 패닉 → 패닉이 `ObserveOnce` 밖으로 안 나가고, 같은 주기 다른 포지션의 손절 제출이
   그대로이며, 다음 주기가 정상으로 돈다.
2. a197 단계 안에서 판독기가 패닉 + 싱크도 패닉 → 처리기 줄(L114)이 회수된다(패닉 미유출).
3. a218 기록 실패(닫힌 핸들) + 싱크 패닉 → 미유출(본문 L121 → B1).
4. a218 기록 중 패닉 + 싱크 패닉 → 미유출(처리기 L79 → B1).
5. a218 같은 종류 실패가 10 분 넘게 이어진 반복 줄(B2) + 싱크 패닉 → 미유출, 반복 집계는 정상 쓰기와 같게 초기화.
6. 양성 대조: 싱크가 정상이면 1~5 의 각 줄이 종전 문구 · 필드 그대로 쓰인다(회수가 줄을 삼키지 않음).
7. 대조: a129 주문 줄 · a225 판독 실패 줄은 종전대로 회수(탐침 (d) 승계).
8. 다른 패닉은 삼키지 않음: 싱크 정상 + 판독기 패닉 → a197 처리기 줄이 쓰이고 단계 밖 동작은 종전과 같음(기존 a197 시험이 있으면 그것을 인용).
- 탐침 (e)(a090 같은 싱크 — 범위 밖, 지금 FAIL)는 정식 스위트에서 빼고 결과 원문은 `analysis/probe.txt` · issues 에 남긴다(빨간 시험을 커밋해 두지 않음).

## 변이

- M1 `externalBuyLog` 의 회수 삭제 → 시험 1 · 2 FAIL
- M2 `externalBuyLog` 의 회수를 `Warn` 갈래에만(`Event` 갈래 무보호) → 시험 1 의 빈 목록 줄 FAIL
- M3 `givebackFailed` B1 쓰기 회수 삭제 → 시험 3 · 4 FAIL
- M4 `givebackFailed` B2 쓰기 회수 삭제 → 시험 5 FAIL
- M5 회수된 B2 쓰기 뒤 반복 집계 초기화 생략 → 시험 5 FAIL
- M6 회수 안에서 줄을 버림(쓰지 않음) → 시험 6 FAIL
- (+ FLM 이 찾은 분기)

## 남는 위험

- 같은 싱크의 범위 밖 무보호 쓰기(D5)가 남아 있으므로, 싱크가 패닉하면 a090 미관측 줄 등에서 여전히 엔진이 내려갈 수 있다 — 이 change 는 a197 · a218 경로만 닫는다.
- 막힌 쓰기(시한 없음)는 바뀌지 않는다. SIGPIPE 정지는 recover 로 못 막는다(추정).
- 싱크가 패닉하는 동안 a197 · a218 의 해당 줄은 유실된다(운영자가 그 사실을 이 줄로는 알 수 없음 — 다른 줄도 같은 싱크라 같은 처지).
