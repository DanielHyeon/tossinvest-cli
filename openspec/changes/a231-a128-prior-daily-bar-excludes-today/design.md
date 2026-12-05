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

**main 착지도 D2 판정(12-24 19:00Z 뒤 1회) 뒤로 미룸**(gstack 리뷰 major 1, Manager 결정 2026-12-06). main 에 s5 코드가 있으면 정본 재빌드
절차(a166 decision-7 `go build … ./tools/a128-jev-shadow-probe`) · a188 운영 재빌드 · `run-probe.sh` 의 `go run` 대체 경로 어느 것이든 D2 창 안에
`a128-s5` 행을 만들어 `--d2` 종료와 a184 halt 를 부를 수 있고, 문서 문장만으로는 막지 못함. 착지를 미루면 main 이 그 전에 s5 를 만들 수 없음.
a231 은 branch 에서 완료하고, D2 판정 뒤 origin/main 병합부터 다시 시작함(tasks 4.5).

## Risks

- US 일봉이 UTC 00:00 등 다른 표기면 D1 경계가 US 에서 어제 봉을 뺄 수 있음 → 2.2 영수증 실측이 GREEN 전 필수.
- 일봉 요청 수 25(`dailyFetchCount`)에서 오늘 봉이 빠지면 직전 봉 24 — 20 일 지표에 충분.
- 재빌드를 잊으면 수정이 운영에 안 들어감 → issues.md 와 Hindsight 에 남김.
- EST 기간 표기 — 확인됨(2026-12-06, 읽기 전용): 지금 고정 바이너리(s3)가 US 관측일 2026-11-02~11-06 state 에 남긴
  `last_prior_bar_at`(= 오늘 봉 시각)은 daily 있는 4,950/4,950 이 05:00Z = 관측일 ET 자정(날마다 990), 04:00Z 고정 0 · 그 밖 0
  (daily 없음 4,950 은 initial 프로필). API 가 현지 자정으로 찍으므로 `localDayStart` 경계는 EST 에서도 맞음 → 통과, 경계 재설계 불필요
  (a128 issues.md §1 (c), `analysis/harness/us_est_boundary.py` · `analysis/us-est-boundary.out.txt`).
