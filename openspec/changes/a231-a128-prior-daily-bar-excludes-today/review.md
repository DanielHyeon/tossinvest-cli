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
