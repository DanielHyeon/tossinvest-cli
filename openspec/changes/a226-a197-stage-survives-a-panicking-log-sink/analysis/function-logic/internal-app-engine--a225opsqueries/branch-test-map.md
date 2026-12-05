# Branch Test Map: `a225OpsQueries`

- Source: `internal/app/engine/a225_evidence_probe_test.go` (246-272) — 편집 전 판(대상 파일 = base `c7fec3694` 와 같은 바이트). AST branches 5.
- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage-pre.json` · `.log`, 편집 전 HEAD).
- a226 의 새 시험(design 「시험」 1~8)은 3.1 RED 뒤 post 판에서 이 표에 들어감.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `if at 250:2` | `if err != nil {` | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 L307 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) | 해당 없음(편집 전) | base 에서 FAIL(파일 없음 — red-a225-path.txt) |
| B2 | `range at 255:2` | `for _, line := range strings.Split(string(raw), "\n") {` | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 L307 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) | 해당 없음(편집 전) | base 에서 FAIL(파일 없음 — red-a225-path.txt) |
| B3 | `if at 257:3` | `if strings.HasPrefix(trimmed, "-- Q") {` | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 L307 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) | 해당 없음(편집 전) | base 에서 FAIL(파일 없음 — red-a225-path.txt) |
| B4 | `if at 261:3` | `if strings.HasPrefix(trimmed, "--") \|\| trimmed == "" \|\| label == "" {` | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 L307 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) | 해당 없음(편집 전) | base 에서 FAIL(파일 없음 — red-a225-path.txt) |
| B5 | `if at 265:3` | `if strings.HasSuffix(trimmed, ";") {` | 호출 시험: `TestA225EvidenceOpsQueries`(호출 자리 L307 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음) | 해당 없음(편집 전) | base 에서 FAIL(파일 없음 — red-a225-path.txt) |
