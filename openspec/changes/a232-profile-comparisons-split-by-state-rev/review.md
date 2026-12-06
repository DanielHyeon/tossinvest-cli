# Review — a232

## 1. Manager freeze 리뷰 r1 (2026-12-06, light)

- 사용자 지시 2026-12-06 「4번진행」(재빌드 선행 조건). 근거: a231 census(조용한 합침 3곳). G5 열쇠는 Manager 가 만든 편집 전 AST
  (`analysis/pre-design/renderProfileComparison.ast.json`, 분기 35)와 원문 39행에서, legacy 판본 집합은 실 원장 읽기 전용 실측에서 옮김.
  P3 · P2 의 Python 함수 내부 열거는 tasks 1.2 가 정본 — proposal 주장과 다르면 멈춤.
- 결정: D1 묶음 열쇠, D2 단일 판본 불변, D3 legacy 가드. D2 판정 도구 불변을 완료 조건으로.
- 판정: freeze. 열린 질문 없음.

## 2. 적대 리뷰 1차 (2026-12-06) — 차단 0, Manager 처분 → 구현자 반영

| 발견 | 처분 | 근거 |
|---|---|---|
| **F1** 묶음 열쇠가 current 판본만 봄 — current 가 모두 a128-s5 여도 initial 행이 `initial-fields-v1` · `v2` 로 갈리면 한 합계로 섞임 | 수정 — 묶음 열쇠를 (current, initial) `state_rev` 짝으로. Go `revPair`(`a232_state_rev_split.go` add · write), Python `by_rev` 튜플 열쇠 · `by_state_rev` 열쇠 `"<c>\|<i>"`. Go 블록 머리 `## current state_rev "<c>", initial state_rev "<i>"`. spec 요구 문장 · 시나리오, design D1 · D2 갱신 | RED `analysis/tdd/red2.txt`(커밋 6381a3231): `TestA232ProfileComparisonSplitsByInitialStateRev` FAIL · `test_initial_state_revs_are_reported_apart` FAIL. GREEN 뒤 PASS(`analysis/verify.txt`). 변이 G1b · P1b CAUGHT. 단일 조합 불변은 `TestA232SingleStateRevOutputIsUnchanged` · `SINGLE_REV_SHA` · 기존 골든 · 실 원장 IDENTICAL 로 확인 |
| **G-a** `sort.Strings` 제거 변이가 4 번에 1 번꼴로 살아남음(맵 순서) | 수정 — 나눈 출력 시험이 같은 원장을 20 번 그려 매번 기대 문자열과 대조(`a232RenderStable`) | 변이 G4(정렬을 빈 조각에만) 5 회 반복 5/5 CAUGHT(`harness/mutation.out.txt`) |
| **G-b** 짝 0 원장 출력이 고정 안 됨 | 수정 — `TestA232ZeroPairOutputIsUnchanged`(빈 원장 · 짝 없는 행만). 기대 바이트는 base d540d652b 의 `compare_report.go` 를 `go test -overlay` 로 돌려 뽑음(`harness/base_zero_pair_dump_test.go.txt`) | 변이 G5(`single()` 끝 `return …, true → false`) CAUGHT |
| **G-c** Python `sorted()` 제거 변이 생존 | 수정 — `test_blocks_are_sorted_whatever_the_insertion_order`(첫 짝이 a128-s5 라 삽입 순서가 역순) | 변이 P3 CAUGHT |
| **G-d** `""` · `a128-s4` 거절이 고정 안 됨 | 수정 — `--self-test` 의 `l_legacy_unknown_state_rev_stops_every_command` 가 `'' 1행` · `'a128-s4' 1행` 문구 · 출력 없음을 단언 | 변이 R3(집합에 `""`) · R4(집합에 `a128-s4`) CAUGHT |
| **N1** proposal 의 legacy 판본 행 수(None 180 · a128-s2 4,860 · a128-s3 73,740)는 J1–J4 전 질문 합계 | 수정 — J2 만 None 90 · a128-s2 2,430 · a128-s3 21,030 으로 고침. 재실측 2026-12-06 07:27 KST, 읽기 전용(primary `shadow-ledger/ledger.jsonl`, `kind == judgment` · `question_id == j2_hold_off_red_flag` 의 `state_rev` 별 행 수). design · tasks · review 에는 같은 수 인용 없음(rg) | `proposal.md` P2 줄 |
| **N4** 나눈 출력 모양이 운영 문서에 없음 | 수정 — `tools/a128-jev-shadow-probe/INPUT-PROFILES.md` 끝 한 단락(블록 머리 · `by_state_rev` 열쇠 모양) | 파일 diff |
| **N5** `flm.py` else 좌표 주석이 실제 관계와 반대 | 수정 — AST else 좌표 = `{` 의 열, 커버 블록은 그 한 열 앞(실측 `\t\t} else {` 에서 AST 45:10 · 블록 45.9) | `harness/flm.py` 주석 |
| **F2** 단일 형식엔 판본 이름이 없음 · Go 와 Python 이 형식을 고르는 행 집합이 다름(Python 은 창 안 짝만) | 기록만(수용) — 어느 쪽이든 섞어 합치지 않음. design Risks | — |
| **F3** 나눈 출력에서도 프로필별 행 계수 · unpaired · duplicate · invalid · 관측 실패 줄은 판본을 합쳐 셈 | 기록만(수용) — 짝 통계가 아니므로 spec 범위 밖. design Risks 한 줄 | — |
| **N2** Python 은 거짓으로 평가되는 비문자열 `state_rev` 를 `""` 로 합침 | 기록만(수용) — 생산자는 문자열만 씀. design Risks | — |
| **N3** 정렬은 문자열 순 | 기록만(수용) — 표시 순서일 뿐. design D1 · Risks | — |

- FLM: 이번 수정은 새 파일(`a232_state_rev_split.go`)만 바꿔 `renderProfileComparison` 본문은 무편집. ast.json 그대로(source sha 동일),
  `flm.py` 의 역할 · 편집 · 불변식 문장을 판본 짝으로 고치고 커버리지 post(새 시험 포함 28 시험)로 다시 그림. check_analysis rc 0.
