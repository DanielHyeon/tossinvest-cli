# a226 Pre-Edit 선언 (tasks 2.1, 2026-12-05, freeze `5d8cf023d` 기준)

Manager 문서(proposal · design · spec · review)는 무편집 — 이 선언은 구현자 산출물로 여기 둔다(a225 와 같은 자리).

```text
Pre-Edit Gate:
- change id / task id: a226-a197-stage-survives-a-panicking-log-sink / 2.1 (구현 3.1~4.2)
- 대상 심볼(패키지.함수):
  생산(기존 함수 본문 편집, gate ⑤ 번들 둘) —
    engine.ExitObserver.externalBuyLog : B1 반환 뒤 회수 한 줄(defer func() { _ = recover() }()) — 두 갈래(Warn · Event) 모두 그 안(D1)
    engine.ExitObserver.givebackFailed : L145 · L151 Warn 두 호출의 받는 쪽을 givebackWarn 으로(인자 그대로), 래치 대입 · 순서 무편집(D2)
  생산(새 파일 · 새 함수) — internal/app/engine/a226_log_write_recover.go 의 ExitObserver.givebackWarn(그 쓰기만 감싼 recover).
  무편집: runExternalBuyStage(처리기 L112-116) · handleExternalBuy · recordExternalBuyCritical · recordGivebackMarks(처리기 L77-81) · endExitOrderCycle · ObserveOnce.
  시험 — 새 파일 a226_panicking_sink_test.go(새 싱크 타입 a226Sink 포함, a129Sink 무편집), 증거 탐침 a226_evidence_probe_test.go 삭제(base 에 없는 파일).
- CodeGraph definition/callers/callees/impact: 호출 자리 AST 전수(edit-surface §1) — externalBuyLog 9(runExternalBuyStage 1 · handleExternalBuy 7 ·
  recordExternalBuyCritical 1), givebackFailed 2(recordGivebackMarks 처리기 L79 · 본문 L121). rg 생산 파일 줄 수와 일치.
- CodeGraphContext 후보와 evidence reconciliation: not-applicable(CGC 미가동, 도구 처분 2026-12-02 「선택」).
- 기존 동작 파악 근거: edit-surface.md, ast-evidence/INDEX.md, census.md, probe.txt, pre-edit FLM/BTM 번들 둘(function-logic/, 커밋 b5ccdc53d).
- Function Logic Map / Branch Test Map: function-logic/ 의 externalBuyLog · givebackFailed(편집 전 판).
- upstream 상속 테스트 영향: 0 예상 — 싱크 정상에서 줄 · 래치 바이트 동일(edit-surface §4-a).
- 실패 테스트 선행 작성: yes(3.1 RED — analysis/tdd/red.txt)
- 설정·DB·journal 변경과 rollback: 없음(스키마 · config · 토글 · 원장 · 알림 무변). 롤백 = 직전 이미지(스키마 같음, 데이터 무관).
- 안전 불변식 §0 위반 여부 검토: 통과(아래)
```

## 불변식 근거

- **4(손절 · 비상 청산 즉시성)**: 더하는 것은 로그 쓰기 호출의 recover 뿐 — 브로커 호출 0 · 대기 0 · 새 분기 0. 두 쓰기 모두 주기 끝(a197 단계는 `endExitOrderCycle`,
  a218 기록은 `ObserveOnce` 의 맨 마지막 defer)이라 판정 · 제출 뒤에 돈다(편집 전과 같은 자리). 바뀌는 것은 싱크가 패닉할 때만 — 종전 「패닉이 ObserveOnce 밖 →
  `Run` · 감독 goroutine 에 회수 없음 → 엔진 정지 → 손절 소멸」 이 「그 줄 하나 유실, 루프 계속」 이 된다(손절 루프 생존 쪽으로만).
  막힌(멈춘) 쓰기는 recover 로 바뀌지 않음 — 종전과 같음(issues).
- **회수 범위**: 쓰기 호출만. 판독기 · 취소 · 원장 · `GivebackMarks.Record` 의 패닉은 종전대로 `runExternalBuyStage` L112 · `recordGivebackMarks` L77 의 처리기가 회수하고,
  그 처리기의 줄 쓰기가 D1 · D2 로 회수된다(재패닉 사슬 차단). 호출자 · 단계 본문으로 넓히지 않음(M7 — 시험 8 이 잼).
  회수 안에서 같은 줄을 다시 쓰지 않음(D3 — 쓰기 대상이 원인일 수 있음, `sourceAgeRecovered` 선례).
- **a218 래치**: B1 은 쓰기 앞 갱신(그대로), B2 는 헬퍼가 돌아온 뒤 L153 초기화(그대로) — 회수된 쓰기 뒤의 래치 = 정상 쓰기 뒤의 래치. 함수 전체 defer 를 쓰지 않음(M5′ — L153 건너뜀).
- **정상 싱크 바이트 동일**: 인자 · 이벤트 종류 · 갈래(Warn/Event) · 문구 무편집. 헬퍼는 같은 `GivebackLog.Warn(obs.EventExitGivebackMarkFailed, args...)` 를 부름. 시험 6 이 문구 · 필드를 잼.
- **1 · 7(실계좌 · 토글)**: 시험은 가짜 제출자 · 가짜 판독기 · 패닉 싱크 · 합성 값뿐. 운영 config · 저널 접근 0.
- **3(토글 OFF = upstream)**: a197 토글 거짓 → `noteExternalBuyBlock` B1 L74 → 반환 L75(대기열 0 → 단계 B1 L108 반환), a218 토글 거짓 → `recordGivebackMarks` B1 L74 → 반환 L75(AST) —
  두 편집 함수가 불리지 않음. 토글 없음(결함 수리).

## design 과 구현이 갈리는 곳

없음(편집 전 기준). 구현 중 찾은 것은 verify · issues 에 적는다.

## Manager 추가(2026-12-05) — `a225OpsQueries`

시험 헬퍼 `engine_test.a225OpsQueries`(시험 파일 기존 함수 — gate ⑤ 번들 셋째): ops-queries.sql 을 활성 · archive 두 glob 으로 찾고 일치가 정확히 하나가 아니면 `t.Fatalf`. 생산 코드 · 불변식 무관(시험 경로만), 롤백 = 커밋 되돌림. RED 원문 `analysis/tdd/red-a225-path.txt`.
