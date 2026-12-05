# Proposal — a231 a128 프로브의 직전 일봉 경계가 오늘 부분 일봉을 빼게 함

## Why

- a128 issues.md §1(2026-10-28 발견, main c9f95db0c 에 기록): `tools/a128-jev-shadow-probe/features.go` `dailyFeatures` 가
  직전 거래일 봉을 `candle.Time.Before(open)`(오늘 정규장 개장보다 앞선 봉)으로 고름. 일봉이 **자기 날짜 00:00(시장 현지)** 으로
  찍히므로 오늘의 부분 일봉이 「직전 봉」으로 들어감.
- 증거(커밋된 영수증): a128 `analysis/shadow-ledger/states/` 의 KR state 7,406 개(관측일 8 일) 전부에서 `daily.last_prior_bar_at` 이
  (KR 관측일은 9 일이지만 10-12 의 30 state 는 daily 블록이 없어 daily 기준 8 일 — a231 2.2 실측, 적대 리뷰 r1 N2)
  관측일 당일 00:00 KST(issues.md §1, a169 design §4.2). 결과: 1 · 5 · 20 일 수익률과 20 일 고저 · 평균 거래량이 하루씩 밀리고,
  부분 봉 값이 관측 시각마다 달라져 Jev 입력에 종목별 잡음이 들어감.
- 같은 경계(`stamp.Before(open)`)가 지수 일봉(`indexFeatures`, `change_today_pct` 의 기준 종가)에도 있음. 정정의 단위는 값이므로
  같은 표기라면 함께 고침(영수증으로 먼저 확인 — 아래 tasks 2.2).

## What Changes

- 직전 봉 경계를 「오늘 개장」에서 「**오늘 세션 날짜 00:00(시장 현지 시각: KR=Asia/Seoul, US=America/New_York)** 보다 앞선 봉」으로
  바꿈(a169 `universePolicy.daily_boundary` 와 같은 정의). 지수 일봉도 영수증이 같은 표기를 보이면 같은 경계로 바꿈.
- state 모양의 의미가 바뀌므로 `stateRev` 를 `a128-s3` → **`a128-s5`** 로 올림. `s4` 는 이미 「질문 추가 s4」(design · `s4_test.go` ·
  calibration-report-s4)의 이름이라 겹치지 않게 건너뜀. 판(lot)이 `규칙@state_rev` 로 갈리므로 옛 행과 섞이지 않음.
- 코드 반영만 함. **고정 바이너리(`~/.local/share/tossos-a128/bin/a128-jev-shadow-probe`, KR 타이머가 실행)는 재빌드하지 않음.**

## Non-goals

- 고정 바이너리 재빌드 · 타이머 변경 · 원장 · state 쓰기. 재빌드는 D2 판정(12-24 19:00Z 뒤 1회) 뒤 별도 사람 승인 운영으로 함 —
  창 안에 `a128-s5` 행이 생기면 a181 가드(창 안 미지 `state_rev` → 종료)가 D2 판정을 멈추고, 사전등록된 입력 정의도 깨짐.
- 이미 쌓인 원장 · state 의 재계산 · 정정(증거는 불변). 해석상 영향은 issues.md §1 이 이미 밝힘.
- a188(급상승 순위 옵션)과 `internal/` 편집.

## Impact

- 편집: `tools/a128-jev-shadow-probe/features.go`(`dailyFeatures`, 필요 시 `indexFeatures`, `stateRev`), 그 호출자(`state.go:149`,
  `collect.go:759`)가 시장 현지 날짜를 넘겨야 하면 그 자리, 시험.
- `state_rev` 를 읽는 자리(저장소 전수 — `prereg_eval.py` `D2_COMPARE_KNOWN_REVS`, `profile_eval.py`, a145 · a147 오프라인 도구,
  보고서 로트, 시험 픽스처)가 새 값을 만나 조용히 오판하지 않는지 census 로 확인.
- 위험 등급: Normal(오프라인 측정 도구, 주문 · 엔진 경로 아님). 기존 Go 함수 본문 편집이므로 gate ⑤ FLM 번들은 함수마다 필요.
