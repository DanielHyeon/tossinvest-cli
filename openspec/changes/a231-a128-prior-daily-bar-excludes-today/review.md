# Review — a231

## 1. Manager freeze 리뷰 r1 (2026-12-06, light)

- 사용자 지시 2026-12-06 「이 부분 수정」(a128 일봉 경계 결함).
- 근거: a128 issues.md §1 · a169 design §4.2(KR 영수증 7,406 개). `dailyFeatures` 분기는 Manager 가 만든 편집 전 AST(분기 6 · return 5)
  에서 옮김 — 정본 번들은 tasks 1.2.
- 결정: D1 현지 자정 경계, D2 `a128-s5`, D3 배포 분리(D2 판정 뒤 재빌드). US 표기는 미실측이라 2.2 가 GREEN 의 전제.
- 판정: freeze. 열린 질문: US 일봉 · 지수 일봉 표기(2.2 에서 답).

## 2. 적대 리뷰 r1 처분 (2026-12-06)

- 판정: blocker 0 · major 0 · minor 3 · nit 3. 처분은 Manager 지시(2026-12-06)대로, 구현 Opus 가 같은 branch 에서 반영(커밋 06a64517b 외).

| ID | 등급 | 지적 요지 | 처분 | 근거 |
|---|---|---|---|---|
| F1 | minor | 날짜를 시장 현지에서 취하는 축(`t.In(loc).Date()`)이 시험으로 고정되지 않음 — UTC 날짜와 현지 날짜가 갈리는 이른 KR 창에서만 드러남 | 반영 | `TestLocalDayStartTakesTheDateInTheMarketZone`(2026-10-18T23:00Z → 10-18T15:00Z), `TestPriorDailyBarExcludesTodaysLocalMidnightBar/KR_early_open`(화 08:00 KST), 수집 경로 `…/open_08:00_KST`. 변이 X1(`t.UTC().Date()`) CAUGHT — `analysis/mutation.out.txt` 재실행 7/7 |
| F2 | minor | US 영수증은 EDT 뿐 — EST 표기 미실측 위험이 design 에 없음 | 반영 | design.md Risks 한 단락(재빌드 뒤 첫 EST US state 로 확인) |
| F3 | minor | a128 issues.md §1 에 수정 · 재빌드 선행 조건이 없음 | 반영(= tasks 4.4) | a128 issues.md §1 끝 수정 단락(선행 조건 a 조용한 합침 3곳 · b a184 신호 도구 · c EST 확인, 지수 결함 D2 창 영향 없음 — 리뷰어 실측), §2 2026-11-19 KOSPI change_today_pct = 0 발견 기록(다른 기전, 수정은 a128 때) |
| N1 | nit | tasks 1.3 미체크 | 반영 | tasks 1.3 체크(근거 §1) |
| N2 | nit | proposal 「관측일 8 일」 과 2.2 의 KR 9 일이 어긋나 보임 | 반영 | proposal 에 「10-12 의 30 state 는 daily 없음 → daily 기준 8 일」(재실측: 10-12 KR 30 state 전부 daily 없음) |
| N3 | nit | `TestDailyFeaturesOnHandComputedBars` 가 새 인자 자리에 옛 의미(`at(9, 0)`)를 넘김 | 반영 | 세 호출을 `localDayStart(at(9, 0), kst)` 로, 기대값 불변(09:00 표기 오늘 봉은 00:00 경계 뒤). 기존 시험 함수 편집이라 FLM 번들 추가 — 편집 전 AST 는 편집 직전 생성(`analysis/ast-evidence/base/…testdailyfeaturesonhandcomputedbars.ast.json`, 함수 본문 base 와 같음), check_analysis required 7 rc 0 |
| X5 | 기록 | 경계를 판단 시각 `at` 으로 계산해도 운영에서 같은 답 | 기록만(변경 없음) | 세션 개장과 판단 시각은 같은 현지 날짜라 운영 동등. 세션 날짜가 정의상 맞으므로 `sess.Open` 유지 |
| X8 | 기록 | 경계를 `ObservedAt` 으로 계산해도 운영에서 같은 답 | 기록만(변경 없음) | X5 와 같은 이유 |

- 재검증(HEAD 06a64517b): 변이 대조군 GREEN 뒤 7/7 CAUGHT, `go test ./tools/a128-jev-shadow-probe/...` rc 0, vet rc 0, gofmt -l 빈 출력,
  check_analysis rc 0(required 7), strict validate · PM `--check` — `analysis/verify/`.

## 3. gstack 리뷰 처분 (2026-12-06)

- 판정: blocker 0 · major 1 · minor 2 · nit 4. 처분은 Manager 지시(2026-12-06).

| # | 등급 | 지적 요지 | 처분 | 근거 |
|---|---|---|---|---|
| G1 | major | main 에 s5 코드가 있으면 정본 재빌드(a166 decision-7 `go build`) · a188 운영 재빌드 · `run-probe.sh` 의 `go run` 대체 경로 어느 것이든 D2 창 안에 `a128-s5` 행을 만들어 `--d2` 종료 · a184 halt 를 부를 수 있음 — 문서 문장으로는 못 막음 | 반영(Manager 결정): **main 착지(4.5 전체)를 D2 판정(12-24 19:00Z 뒤 1회) 뒤로 보류** | tasks 4.5 앞 보류 문장, design D3 단락, a128 issues.md §1 「branch 완료, main 착지는 D2 판정 뒤」 |
| G2 | minor | EST 표기 확인을 재빌드 뒤가 아니라 재빌드 전에 읽기 전용으로 할 수 있음 | 반영 | a128 issues.md §1 (c) · design Risks: 고정 바이너리(s3)의 11-02 뒤 US state `last_prior_bar_at` — 05:00Z 통과, 04:00Z 고정 → 경계 재설계. 실제 확인은 하지 않음(운영 원장 읽기 범위 밖) |
| G3 | minor | 11-19 지수 0 값이 D2 창 안 KR 10:00 진입 표본에 들어갈 수 있음 | 반영 | a128 issues.md §2 한 줄(추정, 미대조 — D2 판정 때 기술) |
| G4 | nit | census a184-1 행: 불일치의 결과는 `policy_mismatch` 가 아니라 halt | 반영 | `analysis/state-rev-census.md` a184-1 → `signal.go:224-229` halt 이벤트(사람 해제 전까지 지속) |
| G5 | nit | US 경계가 DST 를 따르는지 직접 단언하는 시험 없음 | 반영 | `TestLocalDayStartFollowsNewYorkDaylightSaving`(10-19 13:30Z → 04:00Z, 11-02 14:30Z → 05:00Z) |
| G6 | nit | `midnightIndexSource` 의 지수 자정 표기는 추정임을 밝혀야 함 | 반영 | 픽스처 주석: 표기 추정, 09:00 표기는 `TestLimitsAndIndexFeatures` 가 덮음 |
| G7 | nit | spec 에 지수 직전 종가 시나리오 없음 | 반영 | spec 시나리오 「An index's daily bars include today's bar」 |

- 기존 함수 본문 편집 없음(새 시험 함수 · 주석 · 문서뿐) — FLM 번들 변화 없음, check_analysis rc 0(required 7). 검증 원문 `analysis/verify/`.

## 4. Manager 독립 검증 (2026-12-06, HEAD cc7610964)

- Manager 실측: branch = origin(cc7610964), status 0. base 6bd2f0e5e 대비 change · PM 밖 변경 = a128 `issues.md` 와 `tools/a128-jev-shadow-probe/` 7 파일
  (collect.go · daybound.go · daybound_test.go · features.go · features_test.go · state.go · wts_test.go), `internal/` · `cmd/` 0.
  `stateRev = "a128-s5"`(features.go:34), `localDayStart` 본문 = `t.In(loc).Date()` → 그 날 00:00 loc.
  `go test ./tools/a128-jev-shadow-probe/... -count=1` ok, vet ok, gofmt -l 0, check_analysis 「evidence complete or diff-proven exempt」,
  strict validate valid, PM `--check` rc 0. 고정 바이너리 `~/.local/share/tossos-a128/bin/a128-jev-shadow-probe` mtime 2026-12-02 01:41 KST 그대로(재빌드 없음).
- 구현 Opus 재실행(같은 명령, 기록 직전): 전 항목 일치 — HEAD = origin = cc7610964, status 0, 밖 변경 8 파일 같음, `internal/`·`cmd/` 0,
  go test `ok … 6.962s`, vet ok, gofmt -l 0 줄, check_analysis 같은 문구, strict valid, PM rc 0, 바이너리 mtime 2026-12-02 01:41:57 +0900.
- 판정: 구현 완료. 착지는 tasks 4.5 보류대로 D2 판정(12-24 19:00Z 뒤 1회) 뒤.
