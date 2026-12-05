# a181 — D2 평가기가 compare 원장의 a128-s3 행을 읽음

## Why

a179(`9abcb631a`, 2026-10-31)가 프로브의 기본 `--input-profile` 을 `compare` 로 바꿔 live 원장이
`analysis/shadow-ledger-compare/` 로 옮겨 갔다. `prereg_eval.py` 는 `shadow-ledger/` 만 읽으므로 D2 평가(`--d2`,
창 2026-10-23~12-24)가 오류 없이 2026-10-30 에서 멈췄다. 실측(2026-11-08): legacy 마지막 판단 10-30T18:50Z, compare 는
11-02T00:00Z~11-06T19:50Z. compare 는 스냅숏마다 J2 를 두 행 쓴다. `state_rev=a128-s3` 은 legacy 와 같은 입력이고
`state_rev=initial-fields-v1` 은 줄인 입력이다.

사용자 결정: D2 사전등록에 「데이터 경로만 변경」 부록을 덧붙이고 D2 평가기가 compare 의 a128-s3 행만 읽게 한다.

## What Changes

- `--d2` 경로만 legacy 원장·state 에 더해 compare 원장의 J2 판단 중 `state_rev == "a128-s3"` 인 행과 그 행의 state 를 읽는다.
- compare 원장·state 폴더가 없거나, compare J2 에 알려진 판본(`a128-s3`·`initial-fields-v1`) 밖 `state_rev`(없음 포함)가 있거나, a128-s3 행이 0 이거나 같은 (market, UTC 세션 날짜) 가 두 출처에 있으면 이유를 밝혀 멈춘다.
- 출처별 행 수와 시장별 날짜 수를 한 줄로 출력한다.
- D2 사전등록 문서에 부록을 덧붙인다. 본문은 고치지 않는다.

## Non-goals

- a128 을 archive 하거나 구조를 바꾸지 않는다. systemd 타이머가 그 폴더의 `run-probe.sh` 를 돌리고 D2 는 12-24 까지 간다.
- `--window`, `--calibrate-x` 의 입력·출력은 바꾸지 않는다. 10-22 사전등록과 그 팔은 닫혔다.
- 원장·state·영수증, 타이머, systemd, production Go, `tools/`, 주문·엔진 경로를 건드리지 않는다. 브로커·API·모델 호출 없음.
- 규칙·구간·비용·창·판정 조건을 바꾸지 않는다.

## Capabilities

### New Capabilities

없음.

### Modified Capabilities

- `semantic-input-profile-comparison`: compare 원장을 소비하는 D2 평가기의 입력 규칙을 추가한다.

## Impact

- 변경 파일: `openspec/changes/a128-jev-shadow-judgment-probe/analysis/prereg_eval.py`, 같은 폴더의 `prereg-2026-10-23-d2-twice-daily-index-correlation.md`.
- 다른 소비자: `tools/a128-jev-shadow-probe/profile_eval.py` 와 `prereg_eval_compare.py` 는 `load_states`·`load_ledger` 를 인자 없이 부른다. 새 인자는 기본값이 기존 동작이다.
- 안전 불변식: 오프라인 분석 스크립트뿐이다. 주문·위험·원장 경로 영향 없음.
