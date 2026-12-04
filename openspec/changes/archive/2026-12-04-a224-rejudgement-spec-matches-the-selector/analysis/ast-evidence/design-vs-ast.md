# a224 1.1 — design D1~D3 ↔ AST 대조

판정: **D1 · D2 · D3 모두 AST 와 일치.** 문서 수정 필요 없음.

## 산출물

| 파일 | 만든 명령(worktree 루트, HEAD `6aa81a380`) | rc |
|---|---|---|
| `journal--ExitSnapshotQuarantine_NeedsReJudgement.ast.json` | `go run ./tools/logic-map --file internal/journal/exit_snapshot.go --func ExitSnapshotQuarantine.NeedsReJudgement` | 0 |
| `engine--ExitObserver_workingSet.ast.json` | `go run ./tools/logic-map --file internal/app/engine/exitloop.go --func ExitObserver.workingSet` | 0 |
| `journal--activeExitSnapshotQuarantineTx.ast.json` | `go run ./tools/logic-map --file internal/journal/exit_snapshot.go --func activeExitSnapshotQuarantineTx` | 0 |
| `journal--ExitSnapshotQuarantine_NeedsReJudgement.return-expr.json` | `return_expr.go.txt` 를 `.go` 로 빌드해 `<bin> internal/journal/exit_snapshot.go ExitSnapshotQuarantine.NeedsReJudgement` | 0 |
| `INDEX.md` | `python3 ast_index.py > INDEX.md` | 0 |

- source_sha256: `exit_snapshot.go` `54122a55c1258c1e…`, `exitloop.go` `4d7dd7832ada25a3…`(`sha256sum` 과 같음). `exitloop.go` 는 a220 아카이브 증거와 같은 해시.
- `go1.26.5 linux/amd64`.
- **보조 산출물 이유**: `NeedsReJudgement` 는 분기 0 · return 1 개(L784)라 판정 전부가 return 식 하나다. logic-map ast.json 은
  return 의 위치만 담고 식(연산자 · 피연산자)을 담지 않으므로, D1 의 `<`(「다르면」이 아님)와 D2 의 `==` 첫 항을 손 읽기 없이 고정하려고
  `go/ast` 이항 연산 트리를 따로 뽑았다(`return_expr.go.txt` — `./...` 빌드에 잡히지 않게 `.txt`; 표준 라이브러리만 씀).
- 생산 호출자: `rg -n NeedsReJudgement internal --glob '!*_test.go'` → 호출은 `internal/app/engine/exitloop.go:717` 하나(1058 은 주석).

## 대조표

| design | 주장 | AST 근거 | 일치 |
|---|---|---|---|
| D1 방향 | 「현재보다 낮으면」 재판정 — `q.SelectorRevision < exitpolicy.RecoverySelectorRevision` | `NeedsReJudgement` ast.json: branches `null`(0), returns L784 1개 → 판정은 식 하나. return-expr.json: 최상위 `&&`(L784)의 **y = BinaryExpr op `<`**(L785), x=`q.SelectorRevision`, y=`exitpolicy.RecoverySelectorRevision`. `!=` 아님 → 높은 개정 · 같은 개정은 false. | 예 |
| D1 기록 없음 | 기록 없음 = 가장 낮음(0) | `activeExitSnapshotQuarantineTx` ast.json L826-841: 분기 B1 if L834(`sql.ErrNoRows` → L835 반환), 대입 `=` L839(`q.SelectorRevision = revision.Int64`, `revision sql.NullInt64`) → NULL 은 0. 현재 개정 상수 `internal/exitpolicy/recovery.go:62` `RecoverySelectorRevision int64 = 3` → 0 < 3. | 예 |
| D2 사유 | 재판정 대상은 `QuarantineReasonAmbiguousRecovery` 만, 같은 식의 첫 항 | return-expr.json: 최상위 `&&` 의 **x = BinaryExpr op `==`**(L784), x=`q.Reason`, y=`QuarantineReasonAmbiguousRecovery`(`exit_snapshot.go:99` = `"ambiguous_recovery"`). `&&` 이므로 다른 사유(`stored_snapshot_corrupt` · `legacy_policy_identity_unknown`)는 개정과 무관하게 false. | 예 |
| D3 호출자 | `workingSet` 의 `active && !q.NeedsReJudgement()` 가 재판정 대상이 아닌 활성 격리를 판정 대상에서 뺀다 | `workingSet` ast.json L620-780: B21 if L712(`ActiveExitSnapshotQuarantine` 호출 L712 의 `qerr != nil`) → B23 if L713(`cycle.Err == nil`) 뒤 L716 `continue`; **B22 else / B24 if L717**(호출 `q.NeedsReJudgement` L717) → 본문 L718-720 `refused = append(...ErrExitSnapshotQuarantined...)` · `continue`; **B25 else / B26 if L721**(`active`) → L733 `reJudging = true`, L734 `reJudgeVersion = q.Version`. | 예 |

## 한계(안 본 것)

- logic-map ast.json 은 `if` 조건식 원문과 `continue` 를 담지 않는다. B21/B24/B26 의 조건식 원문과 `continue` 는 위 sha 의 소스 L712-733 을 인용한 것이다
  (분기 위치 · 호출 위치는 AST, 조건 텍스트는 같은 해시의 소스 줄).
- `refused` 이후 경로(경보 · 판정 생략)는 이 change 의 주장 밖이라 AST 를 뽑지 않았다(a220 `analysis/ast-evidence/` 의 `workingSet` · `judge` 와 같은 해시).
