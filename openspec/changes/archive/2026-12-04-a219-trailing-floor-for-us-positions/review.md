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

## 3.1 ~ 3.3 구현 기록(구현자 Opus, 2026-12-04)

- RED(3.1, 커밋 `b8c550f4f`): `analysis/tdd/red.txt` — 하네스 `analysis/harness/red.py`(스크래치 사본 전용). (A0) HEAD 원문 + 루프 수준 시험 파일 → 동작 RED 7,
  (A) 시험 파일 셋 → 컴파일 RED(새 시그니처), (B) 선언만 스텁(시그니처 · 호출만, 동작 = HEAD KR 한정) → 단언 RED. 설계상 RED 가 아닌 시험 · 이유는 red.txt 끝 절.
  경계 리터럴은 `analysis/tdd/be.py`(비용 모형 float 식 재현 + Decimal 곱 — Go 비용 모형 · ScaledPrice 를 부르지 않음)에서 옴.
- GREEN(3.2, 커밋 `5b8fb8827`): Pre-Edit 선언 목록과 같은 자리만 편집.
  - `trailingFloorWatermark(m, quote, breakEven, market)`: 진입 배율 비교 뒤 `market != US || cmp < 0` 이면 a218 과 같은 반환(KR 식 그대로),
    US 는 `ScaledPrice(breakEven, "1.007")` 과 `CompareDecimal`(경계 포함). 본전 · 비교 오류 → 오류 → 두 호출자 모두 무장 안 됨.
  - `raiseTrailingFloor` · `givebackMarksFor`: 시장 조건 KR → KR · US, 같은 함수에 본전 · 시장을 넘김. `recordGivebackMarks`: US 만 `o.breakEven(m)`, 실패면 그 포지션 continue.
  - 주석 · 설명문: a218 두 파일 머리 · doc, judge · Context.ExitObserver 본문 주석, ExitObserverOptions.TrailingFloor · config Engine.ExitTrailingFloor ·
    audit ActionExitTrailingFloor 주석, exitpolicy/a218_scaled_price.go 머리, `schemas/config.schema.json` 설명(「Defaults off」 구절 유지 — config 시험 무변).
- **시험 결함 수리(3.2 중)**: 첫 RED 판의 시험 5(`TestA219USRatchetBreakevenStageCommitsWithoutTheFloor`)는 r 0.85 가격 104.25 가 본전/0.98(≈ 104.21) 위라
  그 주기에 하한 102.165 가 정상 커밋돼(복구 충돌 없는 주기) GREEN 에서 실패함 — 생산 결함이 아니라 시나리오 가격 결함. R 5 → 4.8(가격 104.08 · 104.32)로 고쳐
  KR 시험 10 과 같은 모양(r 0.85 는 하한 = 본전, r 0.9 에서 하한 > 본전 → 복구 선택 거부 → 빠짐)으로 만들고 red.txt 를 같은 하네스로 재생성함(재생성 주석 포함).
  시험 5 가 실제로 복구 충돌 경로에 닿음은 변이 R01(a218 D3 (b) 무력화)이 잼(4.1).
- 시험 3 · 4 의 「하한 없음」 기대값은 80 이 아니라 90 — 저장 고점 110 의 RATCHET 단계(HALF_RISK)가 정한 보호선(HEAD · OFF 와 같음). RED 첫 실행에서 확인 후 커밋 전에 고침.
- 구현 선택(설계가 정하지 않은 것): `givebackMarksFor` 의 본전 인자 자리는 `at` 앞(`(m, quote, breakEven, at)`). `trailingFloorWatermark` 는 시장을 인자로 받음(두 호출자가 이미 파싱한 값 — edit-surface (나)).
  `recordGivebackMarks` 의 시장 판별은 `clock.ParseMarket`(파싱 실패 · KR 은 본전 계산 없이 빈 값 — givebackMarksFor 가 파싱 실패를 nil 로 거름).
- 편집 후 번들(3.3): `analysis/function-logic/` 7 개를 편집 후 소스로 다시 만듦 — `harness/gen_flm_post.py`(1.4 생성기를 옮김), 분기별 시험은
  `harness/btm_coverage_post.py` 커버리지 실측(`btm-coverage-post.json` · `.log`, 후보 시험 122 개 전부 rc 0), RED 관측은 red.txt 에서 기계 대조.
  `check_analysis.py --change a219-…` → required 7 · evidence complete(`analysis/verify/validate-and-analysis.txt`).
- 뒤집힌 a218 시험(design 시험 10): `TestA218OnlyAToggledKRJudgementTakesTheFloor` 의 US 경우 — 이전 「US 는 판정 입력 불변 · 눌림 0 행」 →
  이제 「US 본전 71486.34984833165 로 하한 · 눌림 4 행」. KR 단언(양성 대조군 70658 · 경계 70600 · 70658 · toggle off · re-judgement · KR 눌림 4 행) 무변.

## 4.1 변이 원장(구현자 Opus, 2026-12-04, HEAD `5b8fb8827`)

`analysis/mutation/ledger.md`(표) · `ledger.json` · `run.log` · 하네스 `mutate.py`. design 원장 11 항목 중 CAUGHT 10, M11(본전 실패 무시)은 설계가 선언한 대로
동등(fail-closed — 빈 본전은 parseRat 이 거절해 미무장, 그 아래 검사를 `TestA219USStillNeedsTheEntryTrigger` 가 고정). M10(US 진입 × 1.012 항 제거)은
DefaultModel 에서 동등이라 낮은 본전 리터럴 함수 시험 하나가 잡음. 닿음 확인 R01(a218 D3 (b) 무력화)로 시험 5 의 복구 충돌 경로 도달을 확인.
무변이 대조군 GREEN, 실제 작업 트리 불변 단언 통과.

## 4.2 검증(구현자 Opus, 2026-12-04, HEAD `5b8fb8827`)

`analysis/verify/README.md` — 선택 시험(a218 · a219 · a150 · a163 · a166, 태그) rc 0 · 편집 패키지 전체(무태그 · 태그) 통과(소스 경로를 읽는 6 시험은 `-trimpath`
아티팩트로 실패 → GOFLAGS 없이 재실행 6 PASS) · `make lint` rc 0 · openspec strict valid · check_analysis required 7 evidence complete. 미실행 범위는 README 끝 절.

## 구현 리뷰(4.3 — 2026-12-04, 처분은 Manager 결정 · 반영은 구현자 Opus, 반영 커밋 `caccd3cf7`)

### 적대적 리뷰 — BLOCKER 0 · P3 1(수정 안 함)

- **P3-1** `internal/app/engine/engine.go:503` 의 audit 주석이 아직 「KR 추적 손절 하한 토글」이라고 씀. gstack P3-3 과 같은 지적임.
  - **처분: 수정 안 함.** 그 줄은 `NewContext`(engine.go:454~) 본문 안이라 주석 한 줄만 고쳐도 gate ⑤ 가 `NewContext` FLM 번들을 새로 요구함.
    `accountbudgetruntime/a166_wiring_census_test.go` 의 배선 함수 본문 census 에도 걸릴 수 있음. 동작 영향 0 인 주석이라 비례 원칙상 고치지 않음.
    토글 자체의 설명(config · audit 상수 · schema)은 3.2 에서 KR · US 로 고침.

### gstack 리뷰 — BLOCKER 0 · P2 2(둘 다 수용) · P3 2(1 수용 · 1 중복 미수정)

- **P2-1 수용.** US 진입 배율 경계(정확히 진입 × 1.012)를 기본 비용 모형 본전으로 지키는 시험이 없었음. 새 시험
  `TestA219USEntryTriggerBoundaryStillNeedsTheBreakEvenMargin`(태그 파일) 을 둠: US 진입 100 · 1 주, 본전은 독립 리터럴 `a219InBE100` 으로 비용 모형 출력과 맞댐,
  고점 101.2 · 관측가 100.6 → `trailingFloorWatermark` 미무장(wm 101.2), `givebackMarksFor` 0 행.
  - 변이 M12(`cmp < 0` → `cmp <= 0`)는 리뷰 전제와 달리 수리 전 `3ec94218a` 에서도 CAUGHT 였음. 다만 잡은 것은 `TestA219USStillNeedsTheEntryTrigger` 의
    빈 본전 단언(:96-97) 하나뿐이었고, 그 단언은 고점이 우연히 경계값이라 걸렸음. 수리 후에는 새 시험까지 두 시험이 잡음(`analysis/mutation/ledger.md` 끝 절).
- **P2-2 수용.** `TestA219GivebackComputesEachUSBreakEvenOnly` 의 주기 순서를 [kr, a, b, c] → [c, kr, a, b] 로 바꿈(기대값 무변). 이제 본전 실패 포지션이 맨 앞임.
  변이 M13(`continue` → `break`)은 수리 전 SURVIVED, 수리 후 CAUGHT.
- **P3-4 수용.** `trailingFloorUSBreakEvenMargin` 상수 주석(const 블록, 함수 범위 밖)을 조건부로 고침: 「이번 관측으로 막 무장된 주기에는 본전과 관측가 사이에
  약 0.7% 틈이 생김. 저장 고점이 이미 여유 이상이던 포지션(배포 순간 등)은 보장 안 함(design D2)」. 파일 헤더 :6 과 같은 뜻임.
  - 그 주석 한 줄만큼 뒤 함수들의 줄이 밀려 `raiseTrailingFloor` · `trailingFloorWatermark` 번들의 AST source hash 가 낡았음. ast → 커버리지(후보 123) → render 순서로
    다시 만듦. check_analysis 는 **required 7 그대로 · evidence complete** — 새 required 없음.
- **P3-3 = 적대적 P3-1 중복** — 위와 같은 처분(수정 안 함).

### 사람 결정 위험(5~8) — a219 결함 아님으로 기록

5. **시간외 얇은 시세.** 하한이 시간외에도 판정에 들어감. design D4 가 수용한 위험이며, 시간외에 하한이 깨질 때 브로커가 주문을 받는지는 미측정임.
6. **관측 경로가 US 시세의 통화를 대조하지 않음.** a219 이전부터 있던 성질임.
   - `exitloop.go:937` 은 기호 · 양수 · 유한만 보고, 채택 경로 `adoption.go:341` 은 통화를 대조함.
   - 관측 경로에 통화 거름을 넣으면 통화가 빈 행에서 손절 관측이 사라질 수 있음 — 별도 change 후보. 사용자 고지는 Manager 몫(Manager 처분).
7. **전부 아니면 전무.** 토글 하나가 KR · US 를 함께 켬. a218 결정 ② 를 그대로 이어받음.
8. **audit 에 「US 적용 시작」 행이 없음.** 토글 값이 바뀌지 않으므로 행이 생기지 않음. 대신 배포 기록(5.2 다)에 사용자 승인 문구를 남김.

## 4.4 Manager 검증(2026-12-04, Manager — 구현자가 받아 적음)

- HEAD e7cb7a58c 기준. 생산 diff 확인: 판정 변경은 a218_trailing_floor.go(raiseTrailingFloor 시장 조건 · trailingFloorWatermark US 여유 분기 · 상수) 와 a218_giveback.go(givebackMarksFor 시장 조건 · recordGivebackMarks US 본전 계산 continue) 뿐, exitloop · exitwiring · audit · config · exitpolicy · schema 는 주석/설명문만(diff 줄 단위 확인).
- 선택 시험 -run 'A219|A218|A150': 무태그 rc 0, tossos_testseams rc 0(최상위 PASS 60 · FAIL 0).
- Manager 변이 2개(분리 worktree, 끝나고 제거, 실제 worktree status 0줄): US 여유 분기 무력화(`if true || cmp < 0`) → CAUGHT 7 시험; raiseTrailingFloor 시장 조건 KR 로 되돌림 → CAUGHT 10 시험(TestA218OnlyAToggledKRJudgementTakesTheFloor 포함).
- 적대적 리뷰(전체 go test ./... 무태그 · 태그 ok, engine · journal -timeout 60m ok) · gstack 리뷰 처분 반영 확인(M12 · M13 CAUGHT).
- 판정: PASS. 남은 위험은 review.md 「구현 리뷰」 절 5~8 그대로.

## 완료 게이트 (2026-12-04, 종결 구현자 — 사용자 「a219 끝나면 바로 배포까지 진행해」)

선행: 4.4 기록(`d8d8d2e2d`) → 착지 기록 `caccd3cf7`(base `2a7fa2cad`, 커밋 `90f0cc573`, 원문 `analysis/gate/record-landing.txt`) → `git fetch` 뒤 origin/main = `2a7fa2cad` 가
이미 조상이라 병합 없음 → 5.1 체크 · tracker 재생성(`760a1a973`).
worktree `/home/daniel/tossos-work/a219`(ext4), `.sdd/.venv` 있음. sdd-sync · gate 는 한 스크립트로 연속 실행했고 로그는 worktree 밖(scratchpad)에 쓴 뒤 게이트가 끝나고 복사함.

| 회차 | HEAD | rc | 결과 | 원문 |
|---|---|---|---|---|
| 1 | `760a1a973` | 0 | **GATE PASS 11/11** — ⑥ WARN 은 codegraphcontext advisory 하나, ⑪ (가) strict valid · (나) 저장소 전체 오류 0(advisory: strict 5 passed · 48 failed) | `analysis/gate/gate-r1.*`, `sdd-sync-r1.*`(rc 0) |

`gate-r1.meta`: 시작 2026-12-04T00:28:32Z · 끝 01:13:18Z, 끝 시점 `dirty=0`, HEAD 불변.
