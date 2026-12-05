# Branch Test Map: `a225OpsQueries`

- Source: `internal/app/engine/a225_evidence_probe_test.go` (246-288) — 편집 후 판(a226 3.1 RED · 3.2 GREEN — freeze `5d8cf023d` 기준). AST branches 8.
- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt` 에서 FAIL 한 것. GREEN: 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `range at 252:2` | `for _, pattern := range []string{` | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 base L307 · 편집 뒤 L323 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) | FAIL(red-a225-path.txt): `TestA225EvidenceOpsQueries`(편집 전 파일 못 찾음) | PASS(selected 시험) |
| B2 | `if at 257:3` | `if err != nil {` | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 base L307 · 편집 뒤 L323 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) | FAIL(red-a225-path.txt): `TestA225EvidenceOpsQueries`(편집 전 파일 못 찾음) | PASS(selected 시험) |
| B3 | `if at 262:2` | `if len(found) != 1 {` | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 base L307 · 편집 뒤 L323 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) | FAIL(red-a225-path.txt): `TestA225EvidenceOpsQueries`(편집 전 파일 못 찾음) | PASS(selected 시험) |
| B4 | `if at 266:2` | `if err != nil {` | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 base L307 · 편집 뒤 L323 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) | FAIL(red-a225-path.txt): `TestA225EvidenceOpsQueries`(편집 전 파일 못 찾음) | PASS(selected 시험) |
| B5 | `range at 271:2` | `for _, line := range strings.Split(string(raw), "\n") {` | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 base L307 · 편집 뒤 L323 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) | FAIL(red-a225-path.txt): `TestA225EvidenceOpsQueries`(편집 전 파일 못 찾음) | PASS(selected 시험) |
| B6 | `if at 273:3` | `if strings.HasPrefix(trimmed, "-- Q") {` | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 base L307 · 편집 뒤 L323 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) | FAIL(red-a225-path.txt): `TestA225EvidenceOpsQueries`(편집 전 파일 못 찾음) | PASS(selected 시험) |
| B7 | `if at 277:3` | `if strings.HasPrefix(trimmed, "--") \|\| trimmed == "" \|\| label == "" {` | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 base L307 · 편집 뒤 L323 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) | FAIL(red-a225-path.txt): `TestA225EvidenceOpsQueries`(편집 전 파일 못 찾음) | PASS(selected 시험) |
| B8 | `if at 281:3` | `if strings.HasSuffix(trimmed, ";") {` | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 base L307 · 편집 뒤 L323 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) | FAIL(red-a225-path.txt): `TestA225EvidenceOpsQueries`(편집 전 파일 못 찾음) | PASS(selected 시험) |
