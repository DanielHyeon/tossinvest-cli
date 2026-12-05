# a128 issues

## 1. 일봉 경계가 오늘 부분 일봉을 직전 봉으로 넣는다 — 발견 기록 (2026-10-28)

- 출처: a169 `openspec/changes/a169-breakout-universes-are-compared-in-shadow/review.md` §4 P1-1 · §4.4(독립 리뷰, 2026-10-28).
  이 절은 **발견 기록만** 한다. a128 의 코드 · 다른 문서 · 원장은 바꾸지 않았다.
- 결함: `tools/a128-jev-shadow-probe/features.go:219~222` `dailyFeatures` 가 직전 거래일 봉을 `candle.Time.Before(open)`(오늘 정규장 개장보다
  앞선 봉)으로 고른다. 같은 함수 주석(214~216)이 「자기 날짜의 자정 표기라면 오늘 봉이 직전으로 섞인다」고 적어 둔 경우가 실제로 일어나고 있다.
- 증거(커밋된 영수증): 이 change 의 `analysis/shadow-ledger/states/` 중 git 추적 KR state 7,406 개(관측일 8 일: 2026-10-14 · 10-15 · 10-16 ·
  10-19 · 10-20 · 10-21 · 10-22 · 10-23) 전부에서 `daily.last_prior_bar_at` 이 **관측일 당일 00:00 KST** 다. 예:
  `00b48ddf69da91b2c42b91d4fa16d6a1989b013b7e46d3dcd8f49e126f486c89.json`(003670) — `observed_at` 2026-10-19T00:20:00Z(월 09:20 KST),
  `last_prior_bar_at` 2026-10-18T15:00:00Z(= 2026-10-19 00:00 KST), `prior_bars` 25. 전날은 일요일이라 이 봉은 그날(월요일)의 부분 일봉이다.
- 영향: 20 일 일봉 지표(`daily`)에 오늘의 부분 봉이 「직전 봉」으로 들어가 직전 거래일이 하루씩 밀렸을 수 있다. 부분 봉 값은 관측 시각마다
  달라진다. **진행 중인 측정 판(이미 쌓인 원장 · state)의 해석**에 영향이 있다 — 그 지표를 근거로 한 판정 · 보정 결과를 읽을 때 이 결함을 고려해야 한다.
- 수정: **a128 을 맡을 때 결정한다.** (경계 변경은 지표 정의가 바뀌므로 판(lot) · 기존 원장과의 비교 방식도 같이 정해야 한다.) 참고로 a169 는
  같은 문제를 「KST 세션 날짜 00:00 보다 앞선 봉」 경계로 피한다(a169 design §4.2).
- **수정(2026-12-06, a231 — branch 완료, main 착지는 D2 판정 뒤):** `openspec/changes/a231-a128-prior-daily-bar-excludes-today/` 가 직전 일봉 · 지수 직전 종가 경계를
  「오늘 세션 날짜의 시장 현지 00:00 보다 앞」으로 바꾸고 `state_rev` 를 `a128-s5` 로 올렸다(US 도 같은 표기 — a231 영수증 실측 US 6,150/6,150).
  **고정 바이너리(`~/.local/share/tossos-a128/bin/`) 재빌드는 D2 판정(12-24 19:00Z 뒤 1회) 뒤 사람 승인으로 한다.** 재빌드 선행 조건:
  (a) a231 census(`analysis/state-rev-census.md`)의 조용한 합침 3곳 — `compare_report.go` `renderProfileComparison` 짝 열쇠, `profile_eval.py`
  짝 열쇠 · `in_window`, `prereg_eval.py` legacy 경로 판본 가드 — 을 별도 change 로 먼저 고친다. (b) a184 신호 도구
  (`feat/a184-kr-jev-warning-live-lane` `tools/a184-jev-warning-signal/ledger.go:36` `state_rev == "a128-s3"`, 타이머 `tossos-a184-signal/evaluate` 가동 중)는
  `a128-s5` 행을 보면 불일치로 멈춘다. 결정됨(2026-12-06, 사용자 선택 a): a184 는 2판 B 창(첫날 2026-11-13, 20 거래일, 끝 2026-12-10 —
  state-v2 days/ 에 12-04 까지 16일 기록된 것으로 확인)과 tasks 4.4 판정을 그대로 마친다. 고정 바이너리 재빌드 전에 a184 타이머
  (`tossos-a184-signal` · `tossos-a184-evaluate`)를 끈다 — 운영 토글이라 그 시점에 사람 승인을 다시 받는다. s5 입력으로 다시 돌리려면
  새 change·새 묶음·새 사전등록으로 한다(a184 frozenFields 는 a128-s3 고정, 불일치 시 halt — signal.go:224-229). (c) 확인됨(2026-12-06, 읽기 전용): EST 기간(US 관측일 2026-11-02~11-06) daily 있는 state 4,950/4,950 의
  `last_prior_bar_at` 이 05:00Z = 관측일 현지(ET) 자정(날마다 990) → 통과, 경계 재설계 불필요. 04:00Z 고정 0 · 그 밖 0,
  daily 없음 4,950(initial 프로필). 근거: a231 `analysis/harness/us_est_boundary.py` · `analysis/us-est-boundary.out.txt`. 지수 결함의 D2 창 영향: 창 안 legacy · compare states 에 10-19 형 「하루 내내 불일치」는 없다(a231 적대 리뷰 r1 리뷰어 실측).

## 2. 2026-11-19 09:00~10:00 KOSPI change_today_pct = 0 — 발견 기록 (2026-12-06)

- 출처: a231 적대 리뷰 r1(리뷰어 실측). 이 절은 **발견 기록만** 한다 — 코드 · 원장은 바꾸지 않았다.
- 관측: 2026-11-19 09:00~10:00 KST 사이클 7 회에서 KOSPI `change_today_pct` 가 0, 10:10 뒤 사이클은 WTS 주요 지수와 일치.
- 원인 추정(미확인): 그날 지연 개장 대 타이머의 `--session "09:00-15:30"` 고정 창 — 시장 달력은 확인하지 않았다. 직전 종가 경계(§1, a231)와는 다른 기전이다.
- D2 창 안(11-19): KR 10:00 진입 표본이 이 지수 0 값 state 를 집을 수 있음 — D2 판정 때 기술한다(추정, 미대조; a231 gstack 리뷰 minor).
- 수정: a128 을 맡을 때 결정한다.
