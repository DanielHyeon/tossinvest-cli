# Branch Test Map: `TestExitPresetsCompareInOneTable`

- Source: `internal/console/a175_optimization_runtime_matrix_test.go` (148-205) — 편집 뒤 판. AST branches 12.
- RED observed: 인용에 a216 시험이 있으면 그 시험의 편집 전 실패 원문 `analysis/tdd/red.txt`(커밋 29d0e6b32), 아니면 해당 없음(a216 이전 시험). GREEN 은 편집 뒤 시험별 실행(`analysis/coverage-post/runs.txt`), 인용 이름은 그 분기 본문 블록을 실행한 시험(`analysis/coverage-post/*.json`, `analysis/harness/covmap.py`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 156:2` | 표 수 ≠ 1 | `TestExitPresetsCompareInOneTable` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B2 | `if at 159:2` | 열 수 ≠ 정책+1 | `TestExitPresetsCompareInOneTable` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B3 | `if at 164:2` | 폼 수 ≠ 정책 수 | `TestExitPresetsCompareInOneTable` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B4 | `range at 167:2` | 폼 순회 | `TestExitPresetsCompareInOneTable` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B5 | `range at 168:3` | hidden 다섯 순회 | `TestExitPresetsCompareInOneTable` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B6 | `if at 169:4` | hidden 개수 ≠ 1 | `TestExitPresetsCompareInOneTable` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B7 | `range at 174:2` | 템플릿 조각 순회(7) | `TestExitPresetsCompareInOneTable` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B8 | `if at 183:3` | 조각이 템플릿에 없음 | `TestExitPresetsCompareInOneTable` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B9 | `if at 188:2` | 999 노출 | `TestExitPresetsCompareInOneTable` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B10 | `if at 191:2` | 「고정 목표 없음」 ≠ 1 | `TestExitPresetsCompareInOneTable` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B11 | `if at 199:2` | 읽기 전용 하네스의 폼 ≠ 0 | `TestExitPresetsCompareInOneTable` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
| B12 | `if at 202:2` | 읽기 전용 라벨 수 ≠ 정책 수 | `TestExitPresetsCompareInOneTable` | 해당 없음(a216 이전 시험) | PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`) |
