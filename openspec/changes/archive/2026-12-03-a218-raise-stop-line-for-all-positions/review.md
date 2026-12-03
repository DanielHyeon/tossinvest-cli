# a218 review

## proposal-freeze 적대 리뷰 r1 (2026-12-03, 다른 컨텍스트) — 판정 「수정한 뒤 freeze」

원문: `analysis/review/proposal-freeze-r1.md` (P1 2 · P2 7 · P3 6).

### Manager 처분(2026-12-03)

| ID | 처분 | 반영 |
|---|---|---|
| P1-1 a150 울타리 + pending → 정리 갈래의 pending 해제가 울타리를 깨 손절 무장이 다음 주기 | 수용 | design D4 재작성: 저장 손절선이 이미 깨진 주기는 a150 floor 를 빼고 판정(B5 무편집). 시험 6p |
| P1-2 risk-management main 요구와 모순 | 수용 | `specs/risk-management` MODIFIED + 시나리오 「Stored stop already breached」 |
| P2-1 a218 하한 주기의 보호 발의 보류 | 수용 | D3 원칙 「하한은 발의 없는 주기에만 커밋」 (a) — 발의가 나오면 하한 빼고 재평가. 시험 8 |
| P2-2 reJudge 기회 소진 | 수용 | D3: reJudge 주기는 하한 없음. 시험 17 |
| P2-3 PK 에 lifecycle_generation 누락 | 수용 | D5 PK · 메모리 키. 시험 19 |
| P2-4 기록 쓰기가 손절 루프를 busy_timeout 동안 막음 | 수용 | D5: settleUnobserved 뒤 · 기한 ≤ 250 ms · 커밋 뒤 메모리 갱신, 기한이 안 먹으면 보고(구조화 로그 대안) |
| P2-5 편입 기준은 편입 관측가 | 수용(고지) | D8 · 사용자 보고 |
| P2-6 Baseline Ratchet 식과의 관계 | 수용 | exit-policy ADDED 요구 1 에 명시, D8 |
| P2-7 FLM 목록 · D2 의 a150 확장 | 수용 | D3 편집 자리(judgeLadder · judgeRatchet), D2 a150 확장은 보고만 · D7 예외 문구 |
| P3-1 baseline 이 대체 주문가로 쓰임 | 수용 | D1 정규화(기존 baseline 관례) · 1.3 (가) |
| P3-2 상향 이유 미기록 | 범위 밖 | issues 후보 |
| P3-3 audit 행은 a197 처럼 별도 | 수용 | D6 |
| P3-4 미커밋 하한 갭 | 수용(문서) | D8 |
| P3-5 시험 공백 | 수용 | 시험 1 · 6p · 7 · 8 · 10b · 17 · 18 · 19 |
| P3-6 메모리 집합 정리 | 수용 | D5 |

N1 의 a150 쪽(a150 상향 + rung 승격 → 익절 소실, 기존 결함)은 이 change 에서 고치지 않고 issues 후보(D4 마지막).

## 1.3 결과에 따른 Manager 결정(2026-12-03)

원문: `analysis/edit-surface.md`(커밋 7c9adf906 · 6376bd7bb).

| 항목 | 사실 | 결정 |
|---|---|---|
| (가) 정규화 | 「CanonicalDecimal · 호가 처리」 관례 없음, 기존 baseline 은 평가기 `formatPrice` | D1: 같은 `formatPrice` 관례, 호가 정규화 없음(대체 주문가 갈래는 생산 경로에서 미도달 — issues 후보) |
| (나) D2 비교값 | `floorExpectedState.Baseline` 과 비교하면 a150 포지션 판정이 멈춤 | D2: a218 하한 넣기 전 값(a150 반영 후)과 비교, `managed` 필드 하나를 D3 되돌림과 공유 |
| (사) D5 기한 | context 기한이 busy 대기를 못 끊음(250 ms → 4.5 s) | D5: busy 대기 ≤ 50 ms 연결, 바쁘면 그 주기 버림. 구조화 로그는 보존(10 MB × 3, 재배포 소실) 때문에 기각 — 사용자 결정 ④(표) 유지 |
| D8 REAPPLY 하향 | 승인된 하향도 다음 주기 하한이 다시 올림 | D8 에 고지 문구, 사용자 보고 |

## proposal-freeze 적대 리뷰 r2 (2026-12-03, 다른 컨텍스트, 마지막 회차) — 판정 「수정한 뒤 freeze」

원문: `analysis/review/proposal-freeze-r2.md` (P0 0 · P1 0 · P2 3 · P3 8). r1 지적 반영은 전부 확인됨.

### Manager 처분(2026-12-03) — 전부 수용

| ID | 반영 |
|---|---|
| P2-1 시험 15 가 D2 와 반대 | 시험 15 (가)(나)(다)로 재작성 |
| P2-2 D5 연결 방식 미결 · 단일 writer 불변식 | D5: 전용 핸들(busy 50 ms, SetMaxOpenConns 1, defer 롤백), conn 단위 PRAGMA 기각, 불변식 예외 근거 · 저널 주석. 시험 19 · 변이 2 추가 |
| P2-3 시험 19 공허 · 충족 불가 | 실패 격리는 다음 주기로, 시간은 기록 함수 구간만 |
| P3-1 D4 주기의 표 교체 방어 비교값 | D2: D4 로 a150 을 뺀 주기에도 비교값은 a150 값 — 시험 15 (다) |
| P3-2 D4 보류 범위 문구 | D4 문구 정정(합성 후보 돌파 포함, 기존 동작) |
| P3-3 risk-management 시나리오 과장 | 「admitted floor 없는 포지션과 똑같이 판정 · 무장」 으로 |
| P3-4 시나리오 · 시험 전제 | exit-policy 시나리오 · 시험 2 · 3 · 11 전제 보강 |
| P3-5 tasks 3.1 번호 · RED 대상 | 3.1 정정(6 · 6p 가 현재 결함 RED) |
| P3-6 formatPrice 비공개 | D1: 공개 경로 또는 내보낸 래퍼, 근거는 CompareDecimal |
| P3-7 변이 누락 | 변이 원장 보강 |
| P3-8 float 문구 | D1 정정 |

**Manager freeze(2026-12-03)**: 리뷰 상한 2회 도달, P0 · P1 없음, 위 처분 반영 · strict valid. 3.x 착수 허가.

## Pre-Edit Gate (task 2.1 — 구현자 Opus, 2026-12-03, HEAD `314dbfed8`)

```text
- change id / task id: a218-raise-stop-line-for-all-positions / 2.1 → 3.x
- 편집할 기존 함수(본문) — 편집 전 번들은 analysis/function-logic/(1.4 + 이번 1 개):
  engine  ExitObserver.judge(exitloop.go — B6 본전 앞에 D4 한 줄, B6 뒤 · B7 switch 앞에 D1 한 줄; 나머지 갈래 무편집),
          ExitObserver.judgeLadder · ExitObserver.judgeRatchet(평가 실패 갈래 뒤 · clearRefused 앞에 D3 한 갈래 — 하한을 넣은
            평가가 발의를 내거나 복구 선택이 거부하면 a218 이 바꾼 것만 되돌린 managed 로 같은 함수를 한 번 다시 부름(재귀 깊이 1 —
            되돌린 값에는 a218 표지가 없음). 평가 입력 · 복구 정책은 재호출이 되돌린 m 으로 새로 만듦(하한 판 evaluation 을 넘기지 않음)),
          ExitObserver.checkLadderPolicyStillFits(L1301 의 비교 대상 = managed 새 필드의 「a218 하한 전 값」, 비면 m.state.Baseline),
          ExitObserver.ObserveOnce(settleUnobserved 뒤 · return 앞에 D5 호출 한 줄),
          Context.ExitObserver(exitwiring.go — 토글 · 전용 핸들 · 로거 대입, 호출자 값과 무관하게 덮음),
          NewContext(engine.go — a197 RecordChange 뒤에 같은 모양의 engine.exit_trailing_floor RecordChange 한 갈래),
          Context.Close(engine.go — 저널 닫기 전에 전용 핸들 닫기 갈래 하나; 1.3 표면에 없던 함수 — D5 「종료에 닫음」 의 자리,
            편집 전 번들을 이번에 만듦: internal-app-engine--context.close),
  config  mergeEngine(a197 갈래 뒤 · automation_gate 조기 반환 앞에 raw.ExitTrailingFloor 갈래 하나),
  journal 시험 TestSchemaTablesAndColumns(표 목록 한 줄), TestA217MigrationV36ToV37AddsOnlyTheCompanionTable(상수 단언 `SchemaVersion != 37` 항 삭제)
- 편집 안 함: ExitObserver.record(번들 3.3 에서 삭제), workingSet(a090 census — managed 리터럴 키 지정이라 새 필드 무관), journal.Open
  (단일 writer 주석은 함수 본문 안이라 편집하면 gate ⑤ 대상 — 예외 근거는 새 파일 internal/journal/a218_giveback.go 머리 주석에 적고
  journal.go:170-174 를 가리킴), recordGateSettings(a163 · a208 끝 위치 핀), NewExitObserver(눌림 기록 메모리는 새 함수에서 지연 초기화)
- 선언 · 상수 · 구조체 필드(함수 본문 아님): engine ExitObserverOptions.TrailingFloor · GivebackMarks · GivebackLog, ExitObserver 의 눌림
  메모리 맵, managed 새 필드 하나(a218 표지 — 표 교체 방어 비교값 · 되돌림 값 · a218 이 울타리를 세웠는지), Context 의 전용 핸들 필드;
  config Engine.ExitTrailingFloor · rawEngine.ExitTrailingFloor; journal SchemaVersion 38 · migrations 끝 원소; audit
  ActionExitTrailingFloor; obs EventExitGivebackMarkFailed(normal); a163 렌더 해시 var(judge · judgeLadder · judgeRatchet) ·
  a166 shapes.json NewContext 값(testdata)
- 새 파일: internal/app/engine/a218_trailing_floor.go(상수 · D1 · D3 술어 · D4 · 되돌림), internal/app/engine/a218_giveback.go(D5 엔진 쪽 ·
  Context 전용 핸들 열기), internal/journal/a218_giveback.go(v38 DDL · 전용 핸들 · tx), internal/exitpolicy/a218_scaled_price.go
  (formatPrice 관례로 price × factor 를 내는 내보낸 래퍼 — D1 「exitpolicy 에 내보낸 래퍼」)
- 불변식: (1) 토글 거짓이면 D1 · D3 · D5 경로 0(D1 함수 첫 줄 반환 → a218 표지 없음 → D3 갈래 거짓, 전용 핸들 안 엶 → D5 첫 줄 반환)
  (2) 하한 < 이번 관측가 · 하한 > 판정 입력 보호선일 때만, KR 만, reJudge 주기 제외 (3) 정책 identity · 진입가 · 초기 손절 · 고점 · rung ·
  익절 비율 · generation · 저장 line 무편집 (4) 하한은 발의 없고 복구 선택이 받는 주기에만 커밋, 되돌림은 a218 이 바꾼 것만(a150 값 ·
  울타리 유지) (5) D4: 울타리 있고 관측가 < 저장 보호선이면 a150 하한 · 울타리를 빼고 판정(토글 무관), 표 교체 방어 비교값은 a150 값 유지
  (6) 눌림 기록은 판정 tx 밖 · 주기 끝 한 번 · 전용 핸들(busy 50 ms) · defer 롤백 · recover · 커밋 뒤에만 메모리 갱신 · 실패는 로그만
  (7) 기동 audit 은 값이 바뀐 기동만 한 행, 기록 실패면 기동 거절(a197 과 같은 의미)
- CodeGraph / CGC: 1.3 edit-surface(rg 전수 — 대상 함수 생산 호출자 0~1). Context.Close 호출자: cmd/tossctl/engine.go:232 `defer ectx.Close()`
  하나(rg). CodeGraphContext: not-applicable: CGC 미가동(2026-12-02)
- FLM/BTM: analysis/function-logic/(편집 전 판 12 개) → 3.3 재생성
- 실패 시험 선행: yes — analysis/tdd/red.txt(3.1; 6 · 6p 는 HEAD 원문 그대로에서 동작 RED)
- 설정 · DB · journal 변경: 스키마 v37 → v38(동반 표 exit_giveback_marks 추가만, 기존 표 · 색인 무편집). rollback = 커밋 revert.
  **배포 뒤 롤백은 백업 복원 2 단계** — v38 저널은 v37 이하 이미지가 ErrSchemaTooNew 로 거부하므로 마이그레이션 전 자동 백업으로 저널을
  되돌린 뒤 롤백 이미지를 띄움(그 사이 눌림 기록은 사라짐). 설정 키 engine.exit_trailing_floor(기본 거짓, omitempty — 꺼짐이면 config show 바이트 무변)
- upstream 상속 시험 영향: no(엔진 · 저널 TossOS 전용 경로). 토글 거짓 동작 = 편집 전 HEAD 골든 비교(시험 1)
- 안전 불변식 §0: 통과 — 손절을 늦추는 경로 없음(D3 · D4 는 그 주기를 OFF 와 같게 만들거나 손절을 빠르게 함), 주문 · API 호출 추가 0,
  토글 flip · 배포 없음
```

## 3.1 ~ 3.3 구현 기록(구현자 Opus, 2026-12-03)

- RED(3.1, 커밋 `5df320007`): `analysis/tdd/red.txt` — (A0) HEAD 원문 + HEAD 기호만 쓰는 두 파일에서 6 · 6p · 15(다) 가 **동작 RED**(「같은 주기 손절 무장 안 됨 — requests=0」), 골든은 그 실행이 쓴
  HEAD 출력(`cmp` 동일), (A) 시험 파일 전부 → 컴파일 RED, (B) 선언만 스텁 → 단언 RED 32 · 설계상 통과 11(이유는 red.txt 끝 절). 스크래치 사본에서만 돎.
- 새 파일: `internal/app/engine/a218_trailing_floor.go`(상수 · D1 `raiseTrailingFloor` · D4 `dropBreachedAdmittedFloor` · D3 `trailingFloorMustYield` ·
  `withoutTrailingFloor` · D2 `ladderFitBaseline`), `internal/app/engine/a218_giveback.go`(D5 엔진 쪽 · Context 전용 핸들 열기),
  `internal/journal/a218_giveback.go`(v38 DDL · 전용 핸들 · tx · 단일 writer 예외 주석), `internal/exitpolicy/a218_scaled_price.go`(formatPrice 래퍼).
  기존 함수 편집은 Pre-Edit 선언 목록과 같음(record 무편집 — 번들 삭제). 선언: 옵션 3 · 메모리 맵 · managed.trailing · Context 필드 · config 필드 2 ·
  SchemaVersion 38 · migrations 원소 · audit · obs 상수, `schemas/config.schema.json` 의 `exit_trailing_floor`(a197 선례 — additionalProperties false 라 없으면
  켠 설정 파일이 편집기 검증에 실패).
- 구현 선택(설계가 정하지 않은 것):
  (1) D3 재평가 = judgeX 안에서 「되돌린 m 으로 같은 함수를 다시 부름」(재귀 깊이 1 — 되돌린 m 에는 a218 표지가 없음). 평가 입력 · 복구 정책 · 표 교체 방어 ·
      snapshotContext 를 모두 되돌린 m 으로 새로 만들어 「하한 판 evaluation · recovery policy 를 넘기지 않음」 이 구조로 보장됨.
  (2) managed 새 필드는 구조체 하나(`trailingFloorMark{fitBaseline, raised, ownsFence}`) — 비교값 · 되돌림 값(fitBaseline)과 「a218 이 울타리를 세웠나」
      (되돌릴 때 a150 울타리를 남기기 위함)를 함께 둠.
  (3) 눌림 기록 대상 = 이번 주기 관리 목록 중 신원 오류 없음 ∧ 시세 있음(판정 진입 집계는 settleUnobserved 가 비우므로 쓰지 않음). 관측 시각 = 시세 FetchedAt,
      없으면 주기 시각. 실패 줄 싱크는 새 옵션 `GivebackLog`(생산 = 엔진 로거, Log 는 생산 nil).
  (4) 단일 writer 예외 주석은 journal.Open 본문(journal.go:170-174)이 아니라 새 파일 머리에 둠 — 본문 주석을 고치면 gate ⑤ 의 편집 함수가 됨.
  (5) **INSERT OR IGNORE 는 CHECK 위반도 오류 없이 건너뜀**(design D5 문구 그대로 씀) — 임계 밖 값은 저장되지 않지만 오류도 아님. 엔진은 네 임계만 만듦
      (시험 `TestA218GivebackMarksKeepTheFirstCrossingPerGeneration` 이 그 동작을 고정). PK 충돌만 무시하려면 `ON CONFLICT … DO NOTHING` 이 대안(Manager 판단).
- 구조 핀 갱신: a163 렌더 해시 judge · judgeLadder · judgeRatchet(이유 주석 + `analysis/render-hash/judge-diff.txt`), a166 shapes.json NewContext
  (`analysis/render-hash/newcontext-shape-diff.txt` — 렌더 도구 `shape.go.txt` 가 base 에서 커밋 값을 그대로 재현함을 확인). schema_test 표 목록 · a217 v37 상수 단언.
- 시험 고정물 메모: a150 고정물로 관측자를 손으로 만들면 `ratchet` 설정 · `delayedSince` 맵이 비어 RATCHET 판정이 신원 오류로 거절되거나 정리 실패 경보에서
  nil map 패닉이 남 → `a218AdmittedObserver` 가 둘을 채움. 6p 의 pending 은 intent 가 있어야 정리 갈래가 풂(intent 없는 발의는 「살아 있을 수 있는 발의」 로 보류 — 기존 동작).

## 구현 적대 리뷰 r1 (다른 컨텍스트, 2026-12-03, HEAD `3002b47fc`) — 판정 「고친 뒤 머지 가능」

원문: `analysis/review/impl-r1.md` (P0 0 · P1 0 · P2 1 · P3 5).

### 구현 리뷰 r1 처분(Manager 2026-12-03 — 전부 수용, 수리 커밋 `11c1df0c7`)

| ID | 처분 | 반영 |
|---|---|---|
| P2-1 D4 경계(관측가 = 저장 보호선) 시험 없음 — 변이 `>=`→`>` 생존 | 수용(필수) | `TestA218ObservationAtTheStoredStopKeepsTheAdmittedFloor`(관측가 90 = 저장 보호선 → a150 하한 95 유지 · floor reconciliation 한 주기 · 다음 주기 무장). 변이 M35 |
| P3-1 D1 경계(하한 = 관측가) 시험 없음 — 변이 생존 | 수용 | `TestA218OnlyAToggledKRJudgementTakesTheFloor` 에 함수 수준 단언(HW 72100 · 관측가 70658 → 무동작). 변이 M36 |
| P3-2 눌림 기록이 판정에 안 쓰인 시세 · 거절된 포지션도 기록 | 수용 | ObserveOnce 순회가 판정 진입 자리에서 그 시세만 `givebackCycle.judged` 에 담고, 기록은 그 맵 + 이번 판정 거절(refused 래치) 제외. 시험 `TestA218GivebackMarksOnlyWhatWasJudged`. 변이 M37 |
| P3-3 INSERT OR IGNORE 가 CHECK 위반을 버림 | 수용(Manager 결정) | `INSERT … ON CONFLICT(position_id, instance_seq, lifecycle_generation, threshold_bp) DO NOTHING` — 중복은 무시, 임계 밖 값은 오류 · tx 전체 롤백(journal 시험). 변이 M39 |
| P3-4 기록이 주기 끝 defer(보호 경보 · 주문 줄)보다 먼저 돎 | 수용 | 기록을 ObserveOnce 의 맨 먼저 등록한 defer 로 — settleUnobserved 와 두 defer 뒤 맨 마지막. 구조 시험이 「첫 defer = recordGivebackMarks · 호출 자리 하나」 를 고정. 변이 M22 · M23 · M23b |
| P3-5 기동 audit 실패 문구가 a197 복사 | 수용 | `engine: recording the engine.exit_trailing_floor audit row: %w`. a166 NewContext 모양 갱신(`analysis/render-hash/newcontext-shape-diff.txt`) |

- 편집 함수 추가 없음(ObserveOnce · NewContext 는 이미 번들 대상) — 두 번들 포함 11 개를 편집 후 판으로 다시 만듦.
- 앞 절 「구현 선택 (5)」(INSERT OR IGNORE)는 P3-3 으로 대체됨.

## gstack 리뷰 (`review` 스킬, 2026-12-03, HEAD `8ed7a81d2`) — 판정 「머지 가능」(P0 · P1 없음)

원문: `analysis/review/gstack.md`.

### gstack 리뷰 처분(Manager 2026-12-03)

| ID | 처분 | 반영 |
|---|---|---|
| P2-1 한 번 튄 고가 · 배당락 갭 → 하한 → 전량 청산 | 수용 — 사용자 고지 항목, a218 코드 변경 없음 | design D8 에 고지 문단(기존 rung lock 도 한 번 관측된 watermark 로 서므로 튄 가격 노출은 새 종류가 아님 · a218 이 더하는 것은 고점 2% 추적선과 배당락 갭 매도), issues I5 |
| P3-1 기록 실패 진단 불가 · 영구 실패 시 매 주기 줄 | 수용 | 실패 줄에 `class`(busy · check · io · panic · canceled, 핸들 열기는 open) — 가격 · 계좌 없음. 종류가 바뀌면 한 줄, 같은 종류는 10 분(`givebackRepeatEvery`)에 반복 횟수 한 줄, 성공하면 초기화. 시험 `TestA218GivebackFailureLinesAreClassedAndBounded` · `TestA218GivebackFailureClass` |
| P3-2 주석 · design 의 옛 INSERT OR IGNORE | 수용 | exitloop.go 필드 주석 · design D5 두 곳을 `ON CONFLICT … DO NOTHING` 으로 |
| P3-3 발의 없는 하한 주기의 울타리 충돌 소음 | 수용(소음) | design D8 에 문단(손절 지연 0, 그 주기 고점 · state-only rung 미저장) |
| P3-4 v38 은 토글과 무관하게 적용 — 롤백 = 백업 복원 | 배포 고지만 | Manager 가 전달(코드 · 문서 변경 없음) |

- 편집 함수 추가 없음 — 바뀐 것은 새 파일 함수(`givebackFailed` · `recordGivebackMarks` · `givebackMarksHandle` · `GivebackFailureClass`)와 ExitObserver 구조체 필드 · 주석뿐. 다만 필드 줄이 exitloop.go 의 뒤 함수 줄을 밀어 check_analysis 가 번들 AST 해시 불일치를 냈으므로(줄 위치가 해시에 들어감) 편집 후 번들 11 을 AST · 커버리지 · 렌더까지 다시 만듦.
- 4.3(구현 적대 리뷰 r1 → gstack review) · 4.5(issues 후보 I1~I8) 체크.

## Manager 독립 검증 (4.4, 2026-12-03, HEAD 4c7078de1)

- 브랜치 = origin, 작업 트리 변경 0. Go diff(origin/main...HEAD) 21 파일.
- `openspec validate --strict` valid · `tools/logic-map/check_analysis.py --change a218-…` 「evidence complete」(required 11; 착지 기록은 종결 때) · tracker `--check` current.
- 독립 변이(`git archive 4c7078de1` 사본, `-tags tossos_testseams -run TestA218 ./internal/app/engine`, `-trimpath` · 전용 GOCACHE):
  무변이 대조군 ok(26 s) ·
  (1) D3 (a) 발의 검사 제거(L139 → `false`) — FAIL 3(`…RungPromotionArmsWithoutTheFloorThenTheFloorCommits` 외) ·
  (2) reJudge 생략 제거(L70) — FAIL `TestA218OnlyAToggledKRJudgementTakesTheFloor` ·
  (3) `floor < quote` 무력화(L98 `below < -9`) — FAIL `TestA218OnlyAToggledKRJudgementTakesTheFloor` ·
  (4) D4 가격 조건 무력화(L55 `below < -9`) — FAIL 4(`…ObservationAtTheStoredStopKeepsTheAdmittedFloor` · `…FitCheckComparesThePreFloorValue` · `…RevertKeepsTheAdmittedFloorAndItsFence` · `…AdmittedOnlyBreachStillWaitsOneCycle`).
  첫 시도에서 (3) · (4)는 미사용 변수로 컴파일 실패였음(하네스 결함, 판정 아님) — 컴파일되는 형태로 다시 심어 동작 FAIL 확인. 사본 원복 cmp 일치, 실제 worktree HEAD · 상태 불변.
- 구현자 보고(재실행 안 함): 변이 누계 39 CAUGHT(M19 구조만 · M14 · M21 n/a), 선택 · 태그 시험 rc 0, lint rc 0. 구현 리뷰 r1 · gstack 처분 반영.
- 사용자 결정 2026-12-03 「1,2 번은 폐기」: gstack P2-1(튄 고가 · 배당락) 코드 수리 안 함 — issues I5 폐기, D8 고지 유지.
- 판정: **PASS**.

## 완료 게이트 (2026-12-03, 종결 구현자 — 사용자 「A, B 둘다 지금 진행」 21:00 KST)

선행: 착지 기록 `4c7078de1`(base `bad2ba5f5`, 커밋 `19b89bfd1`, 원문 `analysis/gate/record-landing.txt`) → origin/main = `bad2ba5f5` 가
이미 조상(병합 `1ec901053`)이라 병합 · 병합 뒤 선택 시험 재실행 없음 → 5.1 체크 · tracker 재생성(`13b6e1bf0`).
worktree `/home/daniel/tossos-work/a218`(ext4). `.sdd/.venv` 가 없어(⑥ typedb-driver 가 요구) 게이트 전에 `make sdd-infra` 로 만들었음(gitignore 대상, 새 의존성 아님 — `tools/sdd/requirements.txt` 고정본).
sdd-sync · gate 로그는 worktree 밖(scratchpad)에 쓰고 게이트가 끝난 뒤 복사함(a217 1 회차 교훈).

| 회차 | HEAD | rc | 결과 | 원문 |
|---|---|---|---|---|
| 1 | `13b6e1bf0` | 0 | **GATE PASS 11/11** — ⑥ WARN 은 codegraphcontext advisory 하나, ⑪ (가) strict valid · (나) 저장소 전체 오류 0(advisory: strict 5 passed · 48 failed) | `analysis/gate/gate-r1.*`, `sdd-sync-r1.*` |

`gate-r1.meta`: 시작 2026-12-03T12:00:47Z · 끝 12:48:03Z, 끝 시점 `dirty=0`, HEAD 불변. 성능 시험 재실행 불필요(1 회차 통과).
