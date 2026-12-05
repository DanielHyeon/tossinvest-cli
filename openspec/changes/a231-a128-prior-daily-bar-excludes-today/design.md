# Design — a231

## Context

- `dailyFeatures(candles, open, base)` — AST(편집 전, `features.go` sha256 f50e6342…, Manager 2026-12-06 `go run ./tools/logic-map`):
  분기 6(B1 range · B2~B5 if · B6 range), return 5. 직전 봉 선택은 B1 루프 안 B2 `!candle.Time.IsZero() && candle.Time.Before(open)`.
  호출자는 `state.go:149` `dailyFeatures(in.DailyBars, in.Session.Open, in.LastPrice)` 한 곳(+ 시험 3).
- `indexFeatures(symbol, last, daily, minute, open, at)` — 직전 종가를 `stamp.Before(open) && stamp.After(priorAt)` 로 고름.
  호출자 `collect.go:759` 한 곳(+ 시험 2). 이 함수의 AST 는 tasks 1.2 에서 만듦.
- 일봉 표기 실측: KR 은 자기 날짜 00:00 KST(issues.md §1). **US 일봉 · 지수 일봉의 표기는 아직 실측되지 않음** → tasks 2.2.

## Decisions

### D1. 경계 = 오늘 세션 날짜의 시장 현지 00:00

`open` 을 시장 현지 시간대로 옮겨 날짜를 얻고 그날 00:00 을 경계로 씀. a169 의 KR 정의와 같고, 일봉이 여는 시각 · 닫는 시각 ·
자기 날짜 자정 어느 표기여도 어제 봉은 들어가고 오늘 봉은 빠짐. 유일하게 틀리는 표기(어제 봉을 오늘 00:00 으로 찍음)는 KR
영수증이 반증함(월요일 관측에서 금요일 봉이 토요일 00:00 이 아님). US 는 tasks 2.2 영수증으로 같은 판단을 다시 함 — 반증되면
멈추고 Manager 에게 보고.

현지 시간대를 얻는 방법(세션 값에서 · 시장 코드에서)은 구현자가 기존 코드에 이미 있는 것을 씀(새 시간대 표 금지 — ponytail 2).

### D2. `stateRev` = `a128-s5`

state 필드 모양은 같지만 값의 정의가 바뀜. 같은 rev 로 두면 옛 행과 새 행이 한 로트로 섞임. `s4` 는 질문 추가 단계 이름과
겹치므로 건너뜀. 새 값을 읽는 쪽 census 결과, 새 값을 만나 조용히 다른 갈래로 가는 자리가 있으면 이 change 에서 고치지 않고
목록으로 보고(Manager 결정).

### D3. 배포 분리

main 착지만 하고 고정 바이너리는 그대로 둠(`run-probe.sh` 는 `A128_PROBE_BIN` 이 있으면 그것만 실행 — 32~36행). 재빌드는
D2 판정 뒤 사람 승인으로. tasks 4.5 가 a128 issues.md §1 에 이 사실과 a231 경로를 덧붙임.

## Risks

- US 일봉이 UTC 00:00 등 다른 표기면 D1 경계가 US 에서 어제 봉을 뺄 수 있음 → 2.2 영수증 실측이 GREEN 전 필수.
- 일봉 요청 수 25(`dailyFetchCount`)에서 오늘 봉이 빠지면 직전 봉 24 — 20 일 지표에 충분.
- 재빌드를 잊으면 수정이 운영에 안 들어감 → issues.md 와 Hindsight 에 남김.
- US 영수증은 전부 EDT 기간 — EST(11-01 뒤) 표기 미실측. API 가 고정 04:00Z 로 찍으면 EST 기간에 오늘 봉이 다시 들어감(어제 봉을
  빼지는 않음 — 경계가 더 늦어지지 않으므로). 재빌드 뒤 첫 EST US state 의 `last_prior_bar_at` 로 확인(적대 리뷰 r1 F2).
