# a231 작업

> Normal(오프라인 측정 도구). 고정 바이너리 재빌드 · 타이머 · 원장 쓰기 금지. `internal/` 편집 0.

## 1. 착수 · 근거

- [x] 1.1 `base-commit.txt` 고정(origin/main 6bd2f0e5e), Story 등록, tracker 재생성.
      근거: base-commit.txt = 6bd2f0e5e97d…, STORY-TOS-a231(FEAT-TOS-006) · registry, `generate_master_tracker.py --check` rc 0.
- [x] 1.2 편집할 기존 함수(`dailyFeatures`, `indexFeatures`, 호출자를 고치면 그 함수)의 편집 전 FLM · Branch Test Map 번들을
      `tools/logic-map` 으로 만듦(`analysis/function-logic/`).
      근거: 편집 전 번들 6(dailyFeatures · indexFeatures · assembleState · probe.readMarketContext · 시험 TestLimitsAndIndexFeatures ·
      TestWTSInputsReachTheStateWithinTheirBudget), base AST 사본 `analysis/ast-evidence/base/`, check_analysis rc 0(required 0 — 편집 전).
- [x] 1.3 Manager freeze 리뷰 기록(`review.md`, light, 최대 2라운드).
      근거: review.md §1 Manager freeze 리뷰 r1(2026-12-06, freeze).

## 2. 실측 (GREEN 전 필수)

- [x] 2.1 `state_rev` · `stateRev` · `"a128-s3"` 를 읽는 자리 저장소 전수 census(`rg`, 다른 브랜치 a184 포함 여부 명시) — 새 값
      `a128-s5` 를 만났을 때 각 자리의 동작(거절 · 별도 로트 · 조용한 합침)을 표로 `analysis/` 에.
      근거: `analysis/state-rev-census.md` — 조용한 합침 3(compare_report.go renderProfileComparison · profile_eval.py · prereg legacy 경로)
      + 조건부 1(a147), 고치지 않음(Manager 결정). a184 브랜치는 거절(frozenFields), a188 은 새 자리 없음.
- [x] 2.2 커밋된 state 영수증(`analysis/shadow-ledger/states/`, 읽기 전용)에서 시장별 `daily.last_prior_bar_at` 과 관측 시각의
      현지 날짜 관계를 셈(KR 재확인 · **US 첫 실측**), 지수 블록이 직전 종가 시각을 남기면 그것도. 스크립트와 원문을 `analysis/`.
      D1 이 US 에서 반증되면 멈추고 보고.
      근거: `analysis/daily-boundary-receipts.md` · `.out.txt` — KR 7,406/7,406 · US 6,150/6,150 이 관측일 현지 00:00(US 첫 실측, 반증 없음).
      지수: 10-19 09:57 change_today_pct 정확히 0(각 30) → 같은 결함 → indexFeatures 도 고침.

## 3. RED / GREEN

- [x] 3.1 RED: 시험 먼저 — KR · US 각각 오늘 00:00 현지 봉이 빠짐, 월요일의 직전 봉 = 금요일, `PriorBars` 수, 지수 직전 종가
      (2.2 가 같은 결함을 보이면), `stateRev == "a128-s5"`. 편집 전 코드에서 실패 원문 기록.
      근거: `tools/a128-jev-shadow-probe/daybound_test.go` 4 시험(커밋 65c10efa1), 편집 전 코드에서 4 개 모두 FAIL — `analysis/red.out.txt`
      (KR last prior 10-18T15:00Z · US 10-19T04:00Z · prior 6, 지수 0.3861 · 1.2658 want 4 · 25, 시간대 모름 이름 없음, stateRev a128-s3).
- [x] 3.2 GREEN 최소 구현. 편집 뒤 FLM 재생성, `check_analysis.py --change a231-a128-prior-daily-bar-excludes-today` rc 0.
      근거: f6025a208 — daybound.go `localDayStart`, dailyFeatures · indexFeatures 경계, assembleState · readMarketContext 호출,
      stateRev a128-s5, 시험 2 함수 인자 · 상수. FLM 6 재생성, check_analysis rc 0(required 6).
- [x] 3.3 변이(사본, 무변이 대조군 GREEN 먼저): 경계를 `open` 으로 되돌림, 시간대를 UTC 로, `stateRev` 되돌림 → 각각 실패.
      근거: `analysis/harness/mutate_daybound.py` · `analysis/mutation.out.txt` — 대조군 GREEN, 6/6 CAUGHT(경계 open 되돌림 2 · UTC ·
      개장 값 자기 시간대 · stateRev 되돌림 · 결손 이름 삭제). -trimpath 는 static_test 5 를 깨서 빼고 전용 GOCACHE 로 돌림.
- [x] 3.4 `go test ./tools/a128-jev-shadow-probe/...`(기존 실패가 있으면 base 에서도 실패함을 원문으로), vet, gofmt, strict validate.
      근거: `analysis/verify/` — go test 패키지 rc 0(base 에서도 rc 0, 기존 실패 없음), vet rc 0, gofmt -l 빈 출력, strict validate valid.

## 4. 리뷰 · 종결

- [x] 4.1 별도 적대 리뷰 → 처분 기록.
      근거: review.md §2 적대 리뷰 r1 처분(blocker 0 · major 0 · minor 3 반영 · nit 3 반영 · X5/X8 기록), 변이 재실행 7/7.
- [x] 4.2 gstack 리뷰 → 처분 기록.
      근거: review.md §3 gstack 리뷰 처분(major 1 = main 착지 D2 뒤로 보류 · minor 2 · nit 4 반영).
- [x] 4.3 Manager 독립 검증.
      근거: review.md §4(HEAD cc7610964 — 구현 완료, 착지는 4.5 보류대로 D2 판정 뒤; 구현자 재실행 일치).
- [x] 4.4 a128 `issues.md` §1 끝에 「수정: a231(main 착지), 고정 바이너리 재빌드는 D2 판정 뒤 사람 승인」 한 단락 추가.
      근거: a128 issues.md §1 끝 수정 단락(재빌드 선행 조건 a · b · c) + §2 발견 기록(적대 리뷰 r1 F3, 커밋 06a64517b).
- [ ] 4.5 **착지 보류: D2 판정(12-24 19:00Z 뒤 1회) 뒤. 그때 origin/main 병합부터 다시 시작**(gstack 리뷰 major 1, Manager 결정 2026-12-06).
      Opus 종결: origin/main 병합 → `--record-landing`(또는 base 재고정 사유 기록) → tasks 체크 → tracker → sdd-infra · sdd-sync
      → loadavg → `make gate CHANGE=a231-a128-prior-daily-bar-excludes-today` → gate 기록 → archive(spec 반영) → Story · PM `--check`
      → `openspec validate --all` → push.
