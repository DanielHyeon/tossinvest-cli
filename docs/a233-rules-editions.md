# a233 규칙 거울 판(edition) 표

종이 비교 도구 `tools/a233-lane-paper-compare` 의 규칙 거울 파일(`rules/rules-<판>.json`) 판 기록이다.
거울은 Go 상수에서 `rules-dump` 로 뽑은 것이고 정본은 코드다(design D10 110). 판 = 판 글자 + 거울 바이트의 SHA-256 이고,
Run 이 단계 기록(`inputs.json` 의 `rules`)에 찍고 리포트 둘째 줄에 옮겨 적는다(D10 111).
옛 파일은 지우지 않는다 — 옛 기록의 sha256 이 그 파일을 가리킨다(`sha256sum rules/rules-<판>.json` 으로 맞대 봄).

| 판 | sha256 앞 12자 | 무엇이 바뀌었나 |
|---|---|---|
| 판 기록 없음 | — | 판 도장 전에 쓰인 단계(D10 111 이전). 리포트는 「판 기록 없음」 으로 적는다. |
| 2026-12-13 | 391b1e9ac537 | 첫 거울(R1, D10 110) — 12-09 사본 키 이름 · 순서, 머리 「12-09 사본과 다른 곳」 아홉 곳 + 조건부 둘. |
| 2026-12-14 | cc5e15be82ce | 같은 판 글자로 한 번 더 고쳐 씀(R1m2-B, D10 120) — 앞 sha256 `6c3d3768ea19` 는 기능 브랜치에서만 있었음. R1m2-B: 45행 밖 식 안 숫자 다섯 자리(진입 20일선 · 추격 60일선 · 60일선 이탈 · 항목 점수 최대 2 · 사후 수익률 4주 · 8주)를 `rule.laneA.entry.ma_days` · `rule.laneA.chase.ma_days` · `rule.laneA.ma60_exit.ma_days` · `rule.laneA.item_points_max` · `report.signal_returns.first_weeks` · `report.signal_returns.second_weeks` 로, 주봉 바닥 「최근 2주」 를 `rule.laneB.reentry.bottom.recent_weeks` 로 더함(규칙 값 불변). R1m(D10 116 · 117 · 118): 「파일에 없던 숫자」 45행을 이름표 다섯(`rule` · `report` · `seed` · `format` · `record`)으로 더함 · 식 안 숫자를 이름 있는 선언으로 뽑음(판정 불변 — 같은 값) · `atr.reference_price` 를 `atr.tr_previous_close` · `atr.price_anchor` 로 쪼갬 · `atr.rounding` 을 최상위 `price.rounding` 으로 옮김 · 레인 A 논리 손절(`laneA.logic_stop`) 추가 · `laneB.logic_stop` 넷째 원소에 「자동 아님 — 사람 판단」. 규칙 값 자체는 바뀌지 않았다. |
| 2026-12-15 | d42dbbc5b572 | 판정 규칙 하나가 바뀜(로트 D 2가, D10 124 · D10 125 (바)) — 레인 A 진입에서 눌림과 회복 돌파가 같은 날 둘 다 맞으면 회복으로 봄. 거울 키 `laneA.entry.pullback_and_recovery_same_day` = `recovery` 하나가 더해짐(로트 D 커밋 `aba0675fe`). 로트 D 가 12-14 파일을 제자리에서 고쳐 그 sha256 이 `ca6691153ef7` 로 바뀌었던 것을 판을 올려 바로잡음 — 그 바이트는 기능 브랜치에서만 있었고, 12-14 파일은 `cc5e15be82ce` 바이트로 되돌림. 그 밖의 규칙 값 · 문턱은 그대로. |
| 2026-12-20 | f280bc9d4fb2 | 거울 키 변화 없음 — 12-15 파일과 다른 곳은 「판」 · 「version」 두 줄뿐이다(r1k, D10 132 (아)). 판정을 바꾸는 코드가 들어와 판 글자만 올렸다: r1h 일봉 `고가 < 저가` 가드(D10 131 3번 「가」) · r1i 검증 진입 조건 · 달력 사슬로 만든 거래일 목록 · 지수 봉 구멍 `index_bar_missing` · 지수 봉 결함 `index_bar_malformed`(D10 131 4번 · D10 132 1 ~ 3번 · D10 133 (가)) · r1j 첫 실행 창 확인 `index_window_unverified`(D10 135 ②) · 구멍 수 k 등급(D10 137) · r1j2 「보유 초과 · 매도 안 함」 은 상한이 실제로 내려간 날에만 적고 구멍 줄의 「지금」 이유는 판정 불가면 그 사유를 적음(D10 141). 이 수들 가운데 거울에 없는 것(예: 구멍 등급 경계 2 · 9)은 이 판에서도 거울에 넣지 않았다. |
| 2026-12-20b | 58b60f2a0219 | 거울에 없던 규칙 숫자 다섯을 넣음(r1l, 사람 결정 D10 142 「넣음」 — 같은 날 둘째 판이라 뒤 글자 `b`) — 이름표 `rule` 의 `regime` 묶음 끝에 `rule.regime.index_bar_gaps`(지수 **봉 결손 수** 문턱 `normal_max` 2 · `downgrade_max` 9 · `recent_limit` 3, 하향 상한 사다리 `cap_ladder` 0.9 / 0.7 / 0.5 — 판정 문턱 · 상한 사다리)와 `rule.regime.window_check`(`time_limit_seconds` 60 · `kind` 글)를 더함. 60초는 매수 비율 · 판정 문턱이 아니라 시장마다 run 한 번의 창 확인(창 끝 물음 + 걷기)에 쓰는 **실행 시간 상한**이다 — 넘으면 그 실행은 더 부르지 않고 멈추고 창 확인 미완료는 `index_window_unverified` 로 남는다(사람 조건 ②). 값은 전부 Go 선언에서 뽑음(`regime_index_guard.go` · `window_check.go` — 선언 · 판정 코드 불변). 12-20 파일과 다른 곳은 「판」 · 「version」 두 줄과 새 묶음 둘(그 앞 `stale_trading_days` 줄 끝 쉼표)뿐. 입력 해시는 판 밖이라 이 판 올림으로 `inputs_sha256` 이 바뀌지 않는다(사람 조건 ③ — A/B 로 잼). 넣지 않은 것: `maxFillDays` · 오류 문구 표기 상한(D10 142 (다)). |
| 2026-12-21 | b6e2f0c92d4f | 리뷰 넷 수리 묶음(사람 결정 2026-12-21, D10 144) — 판정을 바꾸는 코드가 들어와 판을 올림. 거울 키 둘이 더해짐: `rule.audit.clean_opinion_word` = 「의견」 · `rule.audit.clean_tail_words` = [「강조사항」](감사의견 「적정」 은 용어 뒤가 허용 꼴 — 글 끝 · 「의견」 · 구분 기호 · 「강조사항」 — 일 때만 통과, 그 밖은 확인 불가. 줄바꿈은 경계가 아니라 다음 줄의 첫 글자로 가름 — 글자 · 숫자면 확인 불가(이 판을 원격에 올리기 전에 보강, 이 판으로 쓴 단계 없음). 2025 전수 통과 표기 「적정의견」 은 그대로 통과). 거울에 없는 판정 변화: 국면 판정 불가인 날은 보유 종목 추가 매수(레인 B 레그 2 · 3차 · 물타기, 레인 A 역배열 2 · 3차)도 0 — 사유 `regime_unavailable`, 매도는 그대로 · EDGAR 해석이 버린 접수가 채택한 최신 보고서보다 늦으면(같은 날 포함) 그 종목 점수 · 논리 손절을 결측 `latest_report_dropped` 로 멈춤 · 종목 목록 하나가 0행이면 후보군 확인 불가(`<목록>:empty_listing`) · 달력 응답에 `today.date` 가 없으면 휴장이 아니라 판정 불가(`today_date_missing`) · 공식 API 3xx 는 일시 실패(단계 미기록) · 토큰 발급 실패는 시도 1로 세고 인증 걸쇠(`official_token_failed`). 12-20b 파일과 다른 곳은 「판」 · 「version」 두 줄과 `audit` 묶음의 두 키뿐. 그 밖의 규칙 값 · 문턱은 그대로. |
| 2026-12-21b | cda07ce2571d | 거울 키 변화 없음 — 12-21 파일과 다른 곳은 「판」 · 「version」 두 줄뿐이다. 판정을 바꾸는 코드가 들어와 판 글자만 올렸다(같은 날 둘째 판이라 뒤 글자 `b`): KR 정기보고서의 접수일 판정(리뷰 C7 — 사람 결정 2026-12-21, D10 151). 값을 주는 문서(재무 · 배당 · 주식 총수)는 「접수번호 날짜 < 단계 날짜」 — 당일 접수분은 다음 단계부터 쓴다. 제동을 거는 문서(감사의견 · 전환사채)는 「≤」 그대로다. |
| 2026-12-23 | 240059ced1c4 | 거울 키 변화 없음 — 12-21b 파일과 다른 곳은 「판」 · 「version」 두 줄뿐이다. 판정을 바꾸는 코드가 들어와 판 글자를 올렸다: US 채점 입력을 EDGAR 에서 읽는 규칙(사람 승인 2026-12-23, D10 164). ① 매출 2순위 개념 `Revenues` ② `Liabilities` 가 그 기말에 없으면 부채총계 = `LiabilitiesAndStockholdersEquity` − 자본총계 ③ 지배주주 순이익 2순위 개념 `NetIncomeLossAvailableToCommonStockholdersBasic` ④ 재무 항목(매출 · 영업이익 · 순이익)의 기간 허용 폭 ± 7일 → ± 28일(주당 배당은 ± 7일 그대로) ⑤ 2순위 · 유도 · 옛 폭 밖 일수 · 형식 오류 세부를 단계 기록(`lane_a_scores[].input_notes`)과 리포트에 남김. 2순위는 1순위가 그 기말에 「없을」 때만 쓴다(충돌 · 기간 불일치는 가리지 않는다). |

- L1 이전 원장은 옛 판(2026-12-13 또는 판 기록 없음)이다.
- 입력 해시는 판을 덮지 않는다(2026-12-14 판 코드부터) — 판이 달라도 입력이 같으면 해시가 같다.
  `accounts.json` 의 `inputs_sha256` 은 `inputs.json` 바이트에서 `rules` 멤버만 바이트로 뺀 것의 SHA-256 이다(판 없는 옛 기록은 바이트 그대로).
  그래서 12-13 판 코드가 쓴 「판 찍힌 단계」 는 새 코드의 verify 에서 `inputs_sha256` 불일치로 걸린다(저장소 픽스처에는 그런 저장본이 없다).
  12-13 판 도장 단계는 해시 정의 변경 전 기록이다. 입력 변경이 아니므로 재실행으로 갱신한다.
  판 도장만 고친 `inputs.json` 은 이제 verify 를 지난다 — 판 모양 검사(`checkRulesStamp`)는 그대로다.
  같은 까닭으로 판 찍힌 단계에서 `rules` 멤버를 통째로 지우거나(「판 기록 없음」 으로 보임) 판 없는 옛 단계 끝에 그 모양의 `rules` 를 붙여도
  verify 를 지난다 — 판 표기는 해시가 지키는 증거가 아니라 기록이고, 이 둘은 시험으로 고정하지 않았다(R1m 자기 리뷰).
  12-13 판 단계의 verify 실패 문구는 `inputs.json(sha256 — 입력이 바뀜)` 이라 입력이 바뀐 것처럼 읽힌다 — 실제로는 해시 정의가 바뀐 것이다.

판을 올리는 절차는 `tools/a233-lane-paper-compare/rules_dump.go` 의 `rulesMirrorEdition` 주석에 있다(그 한 곳만 손으로 고치고, 새 파일을 뽑고, 판 줄이 든 리포트 골든을 다시 만들고, 앞 판의 sha256 전문을 `r1f_editions_test.go` 의 `rulesPastEditions` 에 더한다 — 지난 판 파일을 지우거나 고치면 그 시험이 실패한다).
판정을 바꾸는 코드가 들어가면 거울 키가 안 바뀌어도 판 글자를 올린다(D10 132 (아)). `run` 의 검증 진입 조건이 다시 계산과 갈린 단계에 찍힌 판이 지금 판과 같으면 손상(`state_unreadable` · `state_mismatch`)으로, 다르면 다른 판(`state_other_edition`)으로 가르기 때문이다 — 판 글자를 안 올리면 옛 규칙으로 쓴 단계가 손상으로 읽힌다.
