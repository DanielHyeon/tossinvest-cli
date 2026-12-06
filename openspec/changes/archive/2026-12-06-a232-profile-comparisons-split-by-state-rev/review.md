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

## 3. gstack 리뷰 (2026-12-06) — critical 0 · informational 7 · advisory 1, Manager 처분 → 구현자 반영

| 발견 | 처분 | 근거 |
|---|---|---|
| **#1** `legacy_rev_guard` 가 창이 아니라 원장 전체 J2 를 봄 — 재빌드 뒤 창 밖 s5 행 하나가 `--window` · `--calibrate-x` · `--d2` 를 모두 멈춤 | 기록만(D3 · spec 유지). design Risks 한 줄 | Manager 읽기 전용 실측(2026-12-06): legacy `shadow-ledger/ledger.jsonl` 마지막 수정 2026-10-31 04:50. 프로브는 `--input-profile current` 일 때만 legacy 에 씀(`profile.go:125-142` resolveProfileOutput, `main.go:83` 기본 `compare`), live KR 유닛 ExecStart 에 `--input-profile` 없음. 사람이 `current` 실행을 다시 켜야만 생기는 시나리오이고, 생겨도 틀린 수치 없이 경로 · 값을 밝혀 멈춤(fail-closed). compare 가드(a181)만 창으로 한정한 이유는 compare 원장은 재빌드 뒤에도 계속 쓰이고 legacy 원장은 얼어 있기 때문 |
| **#2** `"\|".join` 열쇠가 `\|` 가 든 값 · 비문자열 판본에서 모호하거나 깨짐 | 수정 — `profile_eval.pair_rev` 가 문자열이 아니거나 `\|` 가 든 current · initial 판본을 값 repr 로 밝혀 `sys.exit` | `test_unusable_state_rev_exits_naming_the_value`(RED `tdd/red3.txt` FAIL → GREEN). 변이 P4(`\|` 검사 제거) · P5(비문자열 검사 제거) CAUGHT |
| **#3** 나눈 머리 줄 「split by current state_rev」 가 (current, initial) 규칙과 어긋남 | 수정 — `compare_report.go` 머리 줄을 `Paired question rows: split by state_rev combination (current, initial) below (no total); …` 로. `a232SplitHead` · `INPUT-PROFILES.md` 같은 문구. 단일 조합 출력 무변경 | RED `TestA232ProfileComparisonSplitsByStateRev` · `ByInitialStateRev` FAIL → GREEN. 기존 골든 · `TestA232SingleStateRevOutputIsUnchanged` · 실 원장 IDENTICAL. FLM 번들 갱신(분기 35 그대로) |
| **#4** `compare_report.go:50` 주석 · `test_profile_eval_state_rev.py` 머리 docstring 이 current 판본만 말함 | 수정 — 둘 다 (current, initial) 짝으로 | diff |
| **#5** legacy 가드에 해시 불가 판본(list) 시험 없음 | 수정 — `--self-test` `l_legacy_unhashable_state_rev`: `"['a128-s3'] 1행"` · 원장 경로 · 출력 없음 단언 | 변이 R5(`if v not in LEGACY_KNOWN_REVS`) CAUGHT(TypeError) |
| **#6** initial 판본 없음(빈 값) 블록 시험 없음 | 수정 — `test_absent_initial_state_rev_is_its_own_block`(`("a128-s3",)*3, (None, "initial-fields-v1", "initial-fields-v1")` → `["a128-s3\|", "a128-s3\|initial-fields-v1"]`) | 변이 P6(`b.get("state_rev") or ""` → `b.get("state_rev")`) CAUGHT(`pair_rev` 가 None 으로 종료) |
| **#7** `make sdd-test` · CI 가 `tools/a128-jev-shadow-probe` unittest 와 `prereg_eval.py --self-test` 를 안 돌림(a179 이전부터) | not-applicable — 게이트 구성 변경은 별도 결정이라 이 change 에서 안 함. 이 시험들은 수동 실행 전용: `python3 -B -m unittest discover -s tools/a128-jev-shadow-probe -p 'test_*.py'` · `python3 -I -B openspec/changes/a128-jev-shadow-judgment-probe/analysis/prereg_eval.py --self-test`, 기록 `analysis/verify.txt` | 후속 후보 줄(아래) |
| advisory: 시험 도우미 `strconvQuote` | 수정 — `strconv.Quote` | diff |
| (이월) proposal G5 인용 「39행」 | 수정 — 「37행」(AST call 좌표 37:10) | `proposal.md` |

- **Python FLM/BTM: not-applicable** — `profile_eval.evaluate` · `prereg_eval.main` 은 고쳤지만 `tools/logic-map` 은 Go 전용이고, 이 change 는
  High-risk 가 아님(오프라인 분석 도구). 대신 `analysis/ast-evidence/`(편집 전 Python AST 열거)와 변이(`harness/mutate.py`)로 갈음함.
- **후속 후보**: `tools/a128-jev-shadow-probe` unittest 와 `prereg_eval.py --self-test` 를 `make sdd-test` · CI 에 넣을지(게이트 변경 — 별도 change).

## 4. Manager 독립 검증 (2026-12-06, HEAD 2633a1d16)

Manager 가 각 항목을 다시 돌림. 원문은 `analysis/manager-verify/`(verify.txt · invariance.txt · check_analysis.txt, 무편집 사본).

- go test ok, A232 시험 4개 PASS(`-v`).
- vet rc 0, gofmt 빈 출력.
- `prereg_eval.py --self-test` OK, unittest 10 OK.
- strict validate valid, PM `--check` current.
- 불변: 다섯 출력 base = new, IDENTICAL, 입력 전후 동일 = True.
- check_analysis rc 0, evidence complete.
- 작업 트리 깨끗, HEAD = origin.

구현자 기록(`analysis/verify.txt`, `analysis/harness/invariance.out.txt`)과 일치함(불변 sha · 판정 줄 diff 0).
새 시험의 base 코드 대상 RED 는 다시 돌리지 않음 — 적대 리뷰(§2, 검증된 참 목록)가 이미 확인함.

## 완료 게이트 (2026-12-06, Manager 승인 종결 gate)

- `make gate CHANGE=a232-profile-comparisons-split-by-state-rev` r1 — HEAD `af3bc91ff`(origin/main = base `d540d652b` 라 병합은 already up to date,
  `--record-landing` → `landed-commit.txt` = `2633a1d16`), 시작 전 loadavg 3.55(nproc 20).
  **rc 0, `GATE PASS: a232-profile-comparisons-split-by-state-rev`**, 11/11 OK, `--- FAIL` 0, 재실행 없음.
- ⑤ 원문: `base d540d652b9e3 → landed-commit 2633a1d16b2d0ac14e84e89636eeb7bbc247f57f required 1 function(s) — judged at HEAD af3bc91ff6ae` ·
  `evidence complete or diff-proven exempt`.
- ⑦ · ⑧ 의 `tools/a128-jev-shadow-probe`: `ok … 5.232s` · `ok … 9.039s`.
- ⑪ (가) `a232-profile-comparisons-split-by-state-rev strict valid` · (나) 저장소 전체 오류 0. advisory(판정 아님): `저장소 전체 strict 5 passed, 48 failed (53 items)`.
- 원문: `analysis/gate/gate-r1.log`(sha256 `7a4bea2f…87b59a305`) · `gate-r1.rc` · `gate-r1.meta` · `sdd-sync.log`.
