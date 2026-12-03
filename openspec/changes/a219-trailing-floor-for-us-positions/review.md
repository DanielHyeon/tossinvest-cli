# a219 review

## proposal-freeze 적대 리뷰 r1 (2026-12-04, 다른 컨텍스트) — 판정 「수정한 뒤 freeze」

원문: `analysis/review/proposal-freeze-r1.md` (P0 0 · P1 0 · P2 3 · P3 9).

### Manager 처분(2026-12-04) — 전부 수용

| ID | 반영 |
|---|---|
| P2-1 judged 는 judge 전에 채워져 본전을 담을 수 없음 | D2: `recordGivebackMarks` 가 US 에 한해 `o.breakEven(m)` 호출, KR 은 본전 미계산 · 미요구. 시그니처 변경으로 a218 시험 호출 인자 6곳 변경(KR 기대값 무수정) |
| P2-2 여유는 고점-본전 거리 | D2 정의 명시 · spec 문장 · proposal 정정, 시험 12, 배포 전 열린 US 포지션 위치 확인(5.2) |
| P2-3 시간외 세션 매도 고지 | D4 |
| P3-1 영값 Model 로 US 시험 공허 | DefaultModel 주입 · 본전 양성 대조 |
| P3-2 `진입×1.012` 항 동등 변이 | 변이 원장(낮은 요율 Model 또는 동등 사유) |
| P3-3 시험 10 기대값 | US 본전으로 재계산 |
| P3-4 KR · US 혼합 | 시험 11 · 변이 |
| P3-5 여유를 KR 에 적용 변이 | +1.200% 경계 시험 유지 명시 |
| P3-6 「KR 한정」 문구 | D4: 새 파일 · config schema · config/audit 주석 · judge · Context.ExitObserver 본문 주석(FLM 대상) · common-exit-policy delta |
| P3-7 audit 행 없음 | D4 · 배포 기록 |
| P3-8 시나리오 전제 | spec 「US 무장」 보강 |
| P3-9 경계 기대값 리터럴 | 시험 머리말 |

## 1.3 결과에 따른 Manager 결정(2026-12-04)

- 시그니처 변경으로 바뀌는 a218 시험 호출은 2곳(L125 · L128) — design D2 정정(r1 처분 때 6곳은 오기).
- `TestA218OnlyAToggledKRJudgementTakesTheFloor` 이름 유지(gate ⑤ 키 보존), US 경우만 새 동작으로.
- 새 시험 · 헬퍼는 새 파일에(기존 함수 `}` 바로 뒤 삽입은 앞 함수까지 FLM 대상 — 1.3 (d) 실측).

## proposal-freeze 적대 리뷰 r2 (2026-12-04, 다른 컨텍스트, 마지막 회차) — 판정 「수정한 뒤 freeze」

원문: `analysis/review/proposal-freeze-r2.md` (P0 0 · P1 0 · P2 2 · P3 7). r1 처분 반영 확인.

| ID | 처분(Manager, 전부 수용) |
|---|---|
| P2-1 시험 11 · 12 가 3.1 범위 밖 | tasks 3.1 → 1~12 |
| P2-2 배포 전 US 위치 보고 · 배포 기록 단계 없음 | tasks 5.2 (가)(다) |
| P3-1 본전 실패 무시 변이는 동등 | 변이 원장 「동등(fail-closed)」, 빈 본전 → 미무장 시험 |
| P3-2 시험 8 행동 시험 | KR `Quantity:""` 로 4 행 |
| P3-3 시험 11 US 2 포지션 | 반영 |
| P3-4 US 하네스 | 새 파일 새 헬퍼, 기존 entry 무편집 |
| P3-5 문구 모순 | D1 · D3 · D4 정정 |
| P3-6 롤백 · OFF 는 커밋된 하한을 안 되돌림 | D4 · 5.2 (다) |
| P3-7 시나리오 전제 | spec 「US 무장」 DefaultModel 구절 |

**Manager freeze(2026-12-04)**: 리뷰 상한 2회 도달, P0 · P1 없음, 처분 반영 · strict valid. 3.x 착수 허가.

## Pre-Edit Gate (task 2.1 — 구현자 Opus, 2026-12-04, HEAD `1b1b67b4b`)

```text
- change id / task id: a219-trailing-floor-for-us-positions / 2.1 → 3.x
- 편집할 기존 함수(본문) — 편집 전 번들은 analysis/function-logic/(1.4, 7 개):
  engine  ExitObserver.raiseTrailingFloor(a218_trailing_floor.go — B2 시장 조건 KR → KR · US, trailingFloorWatermark 호출에 본전 · 시장 인자),
          trailingFloorWatermark(a218_trailing_floor.go — 시그니처에 breakEven · market, KR 은 L127 반환 그대로, US 는 진입 × 1.012 통과 뒤
            watermark ≥ ScaledPrice(본전, "1.007") 를 더 요구; 본전 오류는 오류 반환 → 두 호출자 모두 「무장 안 됨」),
          givebackMarksFor(a218_giveback.go — B1 시장 조건 KR → KR · US, 본전 인자 추가 · trailingFloorWatermark 에 그대로 넘김),
          ExitObserver.recordGivebackMarks(a218_giveback.go — B5 뒤 · B7 앞에 US 포지션만 o.breakEven(m), 실패면 그 포지션 continue; KR 은 계산 0),
          ExitObserver.judge(exitloop.go L1072 주석만 「KR 추적 하한」 → 「KR · US 추적 하한」 — 코드 무편집, a163 렌더 해시 무변),
          Context.ExitObserver(exitwiring.go L362 주석만 — 코드 무편집),
  시험    TestA218OnlyAToggledKRJudgementTakesTheFloor(a218_trailing_floor_internal_test.go — 이름 유지, L125 · L128 호출 인자, US 경우 뒤집힘:
            US 본전으로 재계산한 기대값 · 기존 M03 · M04 · M16 · M20 단언(양성 대조군 L99 · 경계 L104 · L108 · toggle off · re-judgement) 유지)
- 편집 안 함: ObserveOnce · givebackCycle(judged 타입) · judge 코드 · breakEven · dropBreachedAdmittedFloor · trailingFloorMustYield ·
  (h *exitHarness).entry · 다른 a218 시험 함수 · 저널 · 설정 병합
- 선언 · 상수 · 주석(함수 범위 밖 — edit-surface (라) 실측): const trailingFloorUSBreakEvenMargin = "1.007"(a218_trailing_floor.go const 블록 안),
  a218_trailing_floor.go · a218_giveback.go 머리 · doc 주석, exitloop.go:265 ExitObserverOptions.TrailingFloor 필드 주석, internal/config/engine.go:69 필드 주석,
  internal/audit/audit.go:114 상수 주석, internal/exitpolicy/a218_scaled_price.go:3 머리 주석, schemas/config.schema.json:116 설명문(「Defaults off」 구절 유지)
- 새 파일: internal/app/engine/a219_us_trailing_floor_internal_test.go(함수 수준 · 기록 경로 시험, 태그 tossos_testseams),
  internal/app/engine/a219_us_trailing_floor_test.go(루프 수준 — 새 US 진입 헬퍼 a219USEntry, 기존 entry 무편집)
- CodeGraph(v1.6.7, primary 색인 = main 2a7fa2cad — 이 worktree 의 Go 소스와 같은 바이트, 2026-12-04 codegraph_explore):
  trailingFloorWatermark 호출자 2(raiseTrailingFloor · givebackMarksFor), givebackMarksFor 호출자 recordGivebackMarks + 시험 1 함수,
  recordGivebackMarks 는 ObserveOnce(첫 defer) 한 자리, raiseTrailingFloor 는 judge 한 자리 + 시험 — edit-surface (나) rg 전수와 같음.
  CodeGraphContext: not-applicable: CGC 미가동(2026-12-02)
- 기존 동작 파악 근거: edit-surface.md (가)~(마), ast-evidence(기준 2a7fa2cad), 1.4 pre-edit 번들 7, experiments/a219_us_probe.log
- FLM/BTM: analysis/function-logic/(편집 전 판 7 개) → 3.3 재생성
- upstream 상속 시험 영향: no(엔진 TossOS 전용 경로). 토글 거짓 = a218 OFF 골든 무변(TestA218OffJudgementsMatchTheHeadGolden)
- 실패 시험 선행: yes — analysis/tdd/red.txt(3.1)
- 설정 · DB · journal 변경: 없음(스키마 v38 그대로, 토글 이름 · 기본값 · 병합 무변). rollback = 이미지(a218 핀, schema 38, 백업 복원 불필요) ·
  코드는 커밋 revert. 롤백 · 토글 OFF 는 이미 커밋된 US 하한을 되돌리지 않음(보호선은 낮아지지 않음 — design D4)
- 안전 불변식 §0: 통과 — 보호선은 올리기만(하한 < 관측가 · > 보호선일 때만, 커밋은 무발의 주기만 — a218 그대로), 손절을 늦추는 경로 없음,
  주문 · API 호출 추가 0(o.breakEven 은 순수 계산), 토글 flip · 배포 없음. US 에서는 보호 매도 발의가 잦아질 수 있음(사용자 고지 D4)
```
