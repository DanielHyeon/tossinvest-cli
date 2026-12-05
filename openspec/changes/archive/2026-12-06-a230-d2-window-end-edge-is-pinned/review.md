# Review — a230

**Function Logic Map: not-applicable** — Go 함수 편집 0. 바뀌는 것은 a128 change 폴더의 오프라인 분석 스크립트
(`prereg_eval.py`, Python)의 시험 함수 `d2_self_test` 안뿐이다. Python 내부 근거는 tasks 2.1 의 `ast` 열거(`analysis/ast-evidence/`)로 남긴다.
변이 원장 · 다중 적대 리뷰: not-applicable(비례 원칙 — 시험 전용, High-risk 경로 · 게이트 판정 변경 아님). 적대 리뷰 1 + gstack 1.

## 1. Manager freeze 리뷰 r1 (2026-12-06, light)

- 근거: a181 review.md 5절 미처분 한계(창 끝 `<=`→`<` 변이 없음). 창 비교 두 자리(493 · 572행)는 rtk grep 으로 확인함 —
  자리 수 확정은 task 2.1 의 AST 열거가 정본.
- 범위: 시험 전용 · skip_specs. 판정 실행 금지(창 끝 전).
- memory recall: Hindsight `a181-close-2026-12-06` 의 남은 한계 5) 와 일치.
- 판정: freeze. 열린 질문 없음.
- 순서 역전 기록: proposal(ee41c430c)이 창 비교 자리(493 · 572행 두 자리)를 AST 산출물(bad4cbc94,
  `analysis/ast-evidence/base-window-compares.txt`)보다 먼저 주장함. AST 가 사후 확인함 — 연산자 자리 4개, 두 함수 밖 자리 0.

## 2. 적대 리뷰 r1 처분 (2026-12-06, blocker 0 · major 0 · minor 4 · nit 4 — 전부 반영)

| # | 등급 | 발견 | 처분 | 커밋 |
|---|------|------|------|------|
| 1 | minor | in_d2 · d2_trades 가 UTC 자정 경계와 「끝 = 시각」 변이(A · B · I)를 안 잼 | 반영: 가드에 12-24T23:59:59Z/12-25T00:00Z · 10-23T00:00Z/10-22T23:59:59Z 쌍, d2_trades 에 12-24 US 23:59:59Z 늦은 행(no_list_dates). A · B · I CAUGHT | 34723a638 |
| 2 | minor | summary(출처 줄)의 in_d2 를 아무 시험도 안 잼(변이 G 생존) | 반영: 12-24 늦은 US 행은 세고 12-25 자정 행은 안 세는 출처 줄 단언. G CAUGHT | 34723a638 |
| 3 | minor | proposal Why · What Changes 가 실측과 다름(k0 는 d2_trades 시작만 고정, in_d2 시작은 base 에서 생존) | 반영: proposal 정정(Manager 허용) | 이 커밋 |
| 4 | minor | proposal 이 AST 산출물보다 먼저 자리를 주장(순서 역전) | 반영: §1 끝에 기록 | 이 커밋 |
| 5 | nit | 13:00 ET 주석이 조기 폐장 · exit 규칙을 시험하는 것처럼 읽힘 | 반영: 「13:00 진입은 지수 결측으로 빠짐 — exit_missing 규칙은 이 시험 범위 밖」 | 34723a638 |
| 6 | nit | 하네스가 rc 만 보고 CAUGHT 로 셈 | 반영: 변이별 기대 실패 문구(단언 꼬리표) 정규식, 다른 예외는 ERROR | 34723a638 |
| 7 | nit | 사본 위치 가드가 primary checkout 을 안 막음 | 반영: `git worktree list --porcelain` 첫 항목도 막음 | 34723a638 |
| 8 | nit | tasks 1.2 미체크 | 반영: 근거 §1 | 이 커밋 |

재실행(34723a638 판): 변이 `analysis/mutation.out.txt` — 대조군 rc=0 self-test OK, 변이 14개 · CAUGHT 아님 0개, 실제 파일 sha256 불변
306e1c1a…bed. base 시험(`analysis/mutation-base.out.txt`) — 14 중 12 CAUGHT 아님. `--self-test` rc 0.
불변: `analysis/invariance.out.txt` 는 bad4cbc94 판(src 5bbb5e34…)으로 잰 것 — 이번 편집도 `d2_self_test` 안뿐이라 재실행 안 함,
`d2_self_test` 밖 최상위 노드 AST 가 base 와 동일함(True)을 34723a638 판에서 다시 확인함.

## 3. gstack 리뷰 처분 (2026-12-06, blocker 0 · major 0 · minor 2 · nit 4)

| # | 등급 | 발견 | 처분 | 커밋 |
|---|------|------|------|------|
| 1 | minor | 주석 「바로 다음 순간(12-25 00:00Z)은 밖」을 단독으로 재는 단언이 없음(늦은 행과 묶여 있음) | 반영: 12-25T00:00Z US 한 행만 넣어 `d2_trades == ([], {})` 단언(꼬리표 「자정 뒤 행 밖」), 변이 H(d2_trades 날짜 = 시장 현지 날짜) CAUGHT | 이 커밋 |
| 2 | minor | tasks 3.2 근거 줄에 옛 숫자(10 · 8)가 남음 | 반영: 현재 판 15 · 0(base 13)으로 정정, 옛 판은 r0(bad4cbc94) · r1(34723a638) 이력으로 표시 | 이 커밋 |
| 3 | nit | `analysis/invariance.out.txt` 가 옛 판(src 5bbb5e34…)의 기록 | 반영: 현재 판(src c604fba5…)으로 재실행해 덮어씀 — 판정 IDENTICAL, sha 만 | 이 커밋 |
| 4 | nit | 옛 픽스처 몫 지적 | 그대로 둠 — 범위 밖(기존 d2_self_test 픽스처), 기록만 | — |
| 5 | nit | `invariance_real_ledger.py` 의 중복 `shutil.rmtree` 두 줄(TemporaryDirectory 가 이미 정리) | 반영: 두 줄과 `import shutil` 삭제(3 재실행 전) | 이 커밋 |
| 6 | nit | tasks 4.1 · 4.2 미체크 | 반영: 4.1(근거 §2) · 4.2(근거 §3) 체크 | 이 커밋 |

재실행(이 커밋 판, `prereg_eval.py` src sha256 c604fba5d7ab…7c61): 변이 `analysis/mutation.out.txt` — 대조군 rc=0 self-test OK,
변이 15개 · CAUGHT 아님 0개, 실제 파일 sha 불변. base 시험 `analysis/mutation-base.out.txt` — 15 중 13 CAUGHT 아님(H 도 SURVIVED).
불변 `analysis/invariance.out.txt` — d2_self_test 밖 AST 동일 True, 세 인자 stdout sha base = new, 입력 전후 동일, 판정 IDENTICAL.
§2 끝의 재실행 문단은 r1 판(34723a638) 기록으로 둠.

## 4. Manager 독립 검증 (2026-12-06)

Manager 실측(HEAD eccbb8e62)을 종결 에이전트가 같은 명령으로 다시 돌려 일치를 확인함(같은 HEAD, 작업 트리 깨끗).

| 항목 | Manager | 재실측 |
|------|---------|--------|
| `git diff --stat 6bd2f0e5e..HEAD` | 19 파일, `.go` 0 | `19 files changed, 621 insertions(+), 2 deletions(-)`, `.go` 0 |
| `prereg_eval.py --self-test` | rc 0 | `self-test OK` rc=0 |
| AST — `d2_self_test` 밖 최상위 노드 base 와 동일 | True | `outside same = True` |
| AST — 옛 본문 58문장이 새 76문장의 앞부분 | True | `58 76 prefix = True` |
| `openspec validate a230-… --strict` | valid | `Change 'a230-d2-window-end-edge-is-pinned' is valid` rc=0 |
| `generate_master_tracker.py --check` | rc 0 | `[pm] hierarchy and generated trackers are current` rc=0 |
| `check_analysis.py --change a230-…` | evidence complete | `evidence complete or diff-proven exempt` rc=0(required 0) |
| `analysis/mutation.out.txt` 끝 줄 | 변이 15, CAUGHT 아님 0 | `변이 15개, CAUGHT 아님(SURVIVED+ERROR) 0개, 실제 파일 sha256 불변 c604fba5…7c61` |

판정: 일치. `--self-test` 실행 뒤 `git status --short` 0줄.

## 완료 게이트 (2026-12-06, Manager 승인 종결 gate)

- `make gate CHANGE=a230-d2-window-end-edge-is-pinned` r1 — HEAD `cb5c22b3b`(origin/main = base `6bd2f0e5e` 라 병합 · base 재고정 없음), 시작 전 loadavg 3.76(nproc 20).
  **rc 0, `GATE PASS: a230-d2-window-end-edge-is-pinned`**, 11/11 OK, `--- FAIL` 0, 재실행 없음.
- ⑤ 원문: `base 6bd2f0e5e97d → working tree (no landed-commit.txt in HEAD) required 0 function(s) — judged at HEAD cb5c22b3b5fd` · `evidence complete or diff-proven exempt`.
- ⑦ · ⑧ 의 `internal/filldetect`: `ok … 12.133s` · `ok … 12.788s`.
- ⑪ (가) `a230-d2-window-end-edge-is-pinned strict valid` · (나) 저장소 전체 오류 0. advisory(판정 아님): `저장소 전체 strict 5 passed, 48 failed (53 items)`.
- 원문: `analysis/gate/gate-r1.log`(sha256 `f37a7bf8…f5976115`) · `gate-r1.rc` · `gate-r1.meta` · `sdd-sync.log`.
