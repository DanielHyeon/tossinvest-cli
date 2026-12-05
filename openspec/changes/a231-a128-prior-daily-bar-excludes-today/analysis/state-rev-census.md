# a231 2.1 — `state_rev` 읽는 자리 census (새 값 `a128-s5` 를 만나면)

- 측정: 2026-12-06, worktree `fix/a231-…` HEAD 6bd2f0e5e(= base). 명령:
  `rtk proxy rg -n -l "state_rev|stateRev|StateRev|a128-s3" --glob '!*.md'`(저장소 전체),
  다른 브랜치는 `git grep -n -E "state_rev|stateRev|StateRev|a128-s3" <branch> -- '*.go' '*.py' ':!*testdata*'`.
- 모집단: Go · Python 코드와 시험 · 시험 픽스처. 문서(`*.md`)와 커밋된 **출력물**(보고서 원문 `*-tool-output.txt` ·
  `*-aux-analysis.txt` · `reconciliation-2026-10-20.json` · 아카이브 `analysis/*.out.txt` · `go-test-*.txt` · `selectors-and-imports.txt`)은
  값을 **읽는** 자리가 아니라서 표에서 뺐다(파일 목록은 rg 결과 그대로 남김 — 아래 「제외」).
- 아카이브된 a181 의 `analysis/harness/mutate_prereg_eval.py` · `analysis/ast-evidence/enumerate_prereg_eval.py` 는
  prereg_eval.py 사본을 변이 · 열거하는 일회성 하네스라 운영 판정을 하지 않음(표 밖, 제외 목록에 둠).
- 다른 브랜치: `feat/a184-kr-jev-warning-live-lane`(2a12b2449) 은 아래 행 a184-1 을 **더함**.
  `feat/a188-us-gainers-ranking-exploration`(13af6c2e2, base 6bd2f0e5e) 은 main 과 같은 자리뿐(새 읽는 자리 없음 — 비교 출력의
  차이는 `cut -c1-200` 이 UTF-8 을 자른 흔적이었음).

## 표 — 새 값 `a128-s5` 를 만났을 때

| # | 자리 | 하는 일 | `a128-s5` 를 만나면 |
|---|---|---|---|
| G1 | `tools/a128-jev-shadow-probe/features.go:33` `stateRev` | 판본 상수(쓰는 쪽) | 이 change 가 `a128-s5` 로 바꿈 |
| G2 | `collect.go:562` · `:566` | 판단 행에 `StateRev: stateRev` 기록, initial 프로필 행은 `initial-fields-v1` 로 덮음 | current 행 = `a128-s5`, initial 행 불변 |
| G3 | `ledger.go:69` `judgmentRow.StateRev` | JSON 필드(`omitempty`) | 값 그대로 왕복 |
| G4 | `selection.go:238-246` `selectionLot` → `report.go:111·207·294·352·364·426` | 보고서 로트 = `규칙@state_rev`(+ 프로필) | **별도 로트**(`…@a128-s5`) — `TestReportSplitsLotsByStateRev` · `TestSelectionLotSeparatesProfiles` 가 고정 |
| G5 | `compare_report.go:26-60` `renderProfileComparison` | current ↔ initial 짝 비교(J2 p 차 · 0.6 교차) — 짝 열쇠에 `StateRev` **없음** | **조용한 합침** — 같은 원장에 `a128-s3` 짝과 `a128-s5` 짝이 있으면 한 합계(paired · crossings · delta)로 더함. 판본별 줄 없음 |
| P1 | `openspec/changes/a128-jev-shadow-judgment-probe/analysis/prereg_eval.py:393-395 · 555-606` (`--d2`) | compare 원장에서 `state_rev == "a128-s3"` J2 만 더함, D2 창(2026-10-23~12-24) 안 J2 에 알려진 판본 `{a128-s3, initial-fields-v1}` 밖 값이 있으면 종료 | 창 **안** → **거절**(경로 · 값을 밝혀 종료), 창 **밖** → 거름(D2 에 안 들어감 — 별도) |
| P2 | `prereg_eval.py` `load_ledger` legacy 경로 · `--window` · `--calibrate-x` | legacy 원장 전 행(판본 무시) | 해당 없음 — 프로브 기본 출력은 a179 뒤 compare 원장(legacy 에 새 행이 안 감). 단 legacy 경로에 `a128-s5` 행이 쓰이면 **조용한 합침**(판본을 안 봄) |
| P3 | `tools/a128-jev-shadow-probe/profile_eval.py:48-80` | current ↔ initial 짝(열쇠에 `state_rev` **없음**), `prereg.in_window` 는 **시각대만**(KR 09시 · US 개장 30~60분) 보고 날짜는 안 봄 | **조용한 합침** — `a128-s3` 짝과 `a128-s5` 짝이 같은 주식-일 · 집계로 들어감 |
| P4 | `tools/a145-jev-offline-analysis/analysis.py:126 · 146 · 158` | 짝 열쇠 첫 칸 = `state_rev or 'legacy'`, 사이클 · 세션 열쇠까지 이어짐 | **별도 그룹**(세션 열쇠에 판본이 있음) |
| P5 | `tools/a147-jev-mfi-offline/analysis.py:162-166 · 371-386 · 216-227` | 짝 열쇠에 `state_rev` 있음. 기록은 사전등록 `session_plan` 날짜에만 붙고, 집계 열쇠는 (market, session=현지 날짜, selection) | 등록 안 된 날짜 → **거절**(`ValueError: observation belongs to an unregistered session`). 등록된 날짜 안에 두 판본이 섞이면 집계는 판본을 안 가름(조건부 합침 — 등록 날짜는 과거 고정이라 새 행이 거기 들어갈 길은 같은 날 재빌드뿐) |
| a184-1 | (브랜치 a184) `tools/a184-jev-warning-signal/ledger.go:31-43` `frozenFields` `{"state_rev","a128-s3"}` | 사전등록 고정 식별자 대조 | **거절 + 정지** — frozenFields 불일치 → `signal.go:224-229` halt 이벤트(`halts/<id>.json`, 사람 해제 전까지 지속 — gstack 리뷰 nit 정정), `state_test.go:67` 이 `a128-s4` 로 그 길을 시험 |
| T1 | `wts_test.go:194` | `row.StateRev != "a128-s3"` 하드코딩 | 이 change 가 `stateRev` 상수 참조로 바꿈(아니면 실패) |
| T2 | `features_test.go:258 · 369-400` | `stateRev` 상수 참조 | 자동 추종 |
| T3 | `s4_test.go:297` `s3Lot` · `testdata/pre-s4/ledger.jsonl` · a145 `testdata/pre-s4-golden.json` · `test_analysis.py:199` · a147 `test_analysis.py:109·156·241·264` · `profile_test.go:74` · `collect_test.go:33` | 옛 행 픽스처 · 열쇠 집합 · 임의 판본 문자열 | 영향 없음(옛 판본 행을 재현하거나 판본 값과 무관) |
| — | `internal/scheduler/desired_test.go:90` | `TestDesiredStateRevisionCAS…` — 이름의 부분 일치(`StateRev`)일 뿐 | 무관 |

## 조용한 합침 — Manager 결정 목록 (이 change 는 고치지 않음, design D2)

1. **G5** `compare_report.go` `renderProfileComparison` — 프로브 자신의 「입력 프로필 비교」 절이 `a128-s3`/`a128-s5` 짝을 한 합계로 셈.
2. **P3** `profile_eval.py` — 같은 비교의 오프라인 평가기. 짝 열쇠 · 창 판정 모두 판본을 안 봄.
3. **P2** `prereg_eval.py` legacy 경로 — 현재는 새 행이 legacy 원장으로 가지 않아 실질 0, 다만 판본 가드가 없음.
4. **P5** a147 — 등록 날짜 밖은 거절되므로 실질 0, 같은 날 재빌드 때만 섞임.

세 자리(G5 · P3 · P2)는 고정 바이너리를 재빌드해 `a128-s5` 행이 compare 원장에 생기는 순간부터 해당된다(재빌드는 이 change 밖 — D3).

## 제외(값을 읽지 않는 출력물 · 문서)

rg 목록 중: `docs/pm/portfolio/stories/STORY-TOS-a181.yaml` · `STORY-TOS-a231.yaml`(문서), a128 `analysis/calibration-report-*-tool-output.txt` ·
`calibration-report-s4-2026-11-25-aux-analysis.txt` · `reconciliation-2026-10-20.json`(보고서 원문), 아카이브 a187 · a189 · a181 의
`analysis/**/*.txt`(시험 · 변이 출력), a181 `analysis/harness/mutate_prereg_eval.py` · `analysis/ast-evidence/enumerate_prereg_eval.py`(일회성 하네스).
