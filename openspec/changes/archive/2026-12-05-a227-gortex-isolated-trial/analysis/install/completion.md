# a227 색인 완료 판정 근거 (design D5 · V3)

판: Gortex v0.64.12(`bin/gortex` sha256 `f7f412a0…d03e`, 정적 ELF). 사본: `git archive 8d49705f9`(tree `57effbd76062261e89c19bacee1358ed4560eb10`).

## 완료 표지 두 개

1. **go-types(semantic) 완료 로그.** 판정 문자열은 `"msg":"semantic enrichment complete","provider":"go-types"` 이고 `"partial":false` 여야 한다.
   - 실행한 바이너리가 직접 낸 caller 필드: `semantic/manager.go:1393`(완료) · `semantic/manager.go:1187`(시작, `"deadline":5400`).
   - 줄 번호는 v0.64.12 바이너리의 런타임 출력이다(아래 「사본 소스와의 차이」 참고).
2. **색인 끝 줄.** `[gortex] indexed N files (… nodes, … edges) in …ms`.
   - 형식 문자열은 `cmd/gortex/mcp.go`(세션 사본 533행)에 있다.
   - embedded 경로에서 이 줄은 `Index` 가 돌아온 뒤에 찍힌다.

## 지연 enrich 가 동기인가

동기다. 두 측정 세션 모두에서 같은 순서가 관측됐다(`smoke.txt` 의 timeline 원문).

| 세션 | go-types 시작 | 완료(`manager.go:1393`) | 결과(`indexer/indexer.go:4772`) | `[gortex] indexed` |
|---|---|---|---|---|
| typecheck | 60.5 s | 92.3 s | 96.0 s | 192.1 s |
| callgraph | 92.5 s | 110.6 s | 118.8 s | 224.8 s |

- 순서는 매번 「go-types 시작 → 완료 → indexer 결과 줄 → `[gortex] indexed` 줄」 이다.
- caller 가 `indexer/indexer.go:4772` 인 「semantic enrichment result」 줄은 indexer 안에서 enrich 결과를 받아 찍는다. 그 줄이 `[gortex] indexed` 보다 앞에 있으므로 enrich 는 Index 호출 안에서 끝난다.
- 질의는 두 세션 모두 `[gortex] indexed` 줄을 본 뒤에만 보냈다.
- 두 세션의 go-types 수치: `confirmed 189061 · added 409191 · refuted 0 · nodes_enriched 174314 · partial false`, duration_ms 31,820 (typecheck) · 18,082 (callgraph).

## 「미완료」 판정(V3)

「미완료」 는 아래 둘 중 하나일 때다. 판정 칸은 둘 다 아니다.

| 조건 | 판정 칸 실측 |
|---|---|
| 완료 표지가 없다 | 있음, `partial:false` |
| 판정 칸 출력의 go-types 등급(`origin: lsp_resolved`) 엣지가 0 이다 | 256 개 — 판정 칸 TP 256 개가 전부 lsp_resolved (`measure/metrics.json` `tp_lsp_resolved`) |

- `DEGRADED:` 노트는 embedded 가 initialize 에 항상 붙인다(`initialize-has-DEGRADED-note True`). V3 에 따라 판정 기준이 아니다.
- 시험 파일 go-types(V1):
  - env `GORTEX_GO_TYPES_TESTS=1` 을 넣었다(`etc/sandbox.sh`).
  - 연기 단언은 「시험 파일 lsp_resolved 호출자가 정답과 (파일, 줄) 일치 28 건」 이다(`smoke.txt` `test-file-caller-go-types PASS`).
- GOCACHE 예열 플래그(V7): `go list -trimpath -deps -export ./...` 와 `… -test …` 두 번을 래퍼 안에서 돌렸다(`smoke.txt` warm1 · warm2).
  - 세션 사본 `internal/semantic/goanalysis/typecheck_cache.go` 524행 `Tests: false`, 529행 `-trimpath` 를 근거로 했다.

## 사본 소스와의 차이(주의)

- evidence 단계의 세션 사본(`scratchpad/gortex-src/`, 커밋 안 함)에서 `semantic/manager.go` 의 로그 줄은 1236 · 1442 행이다. 런타임 caller 는 1187 · 1393 행이다.
- 따라서 그 사본의 `manager.go` 는 v0.64.12 태그와 같은 판이 아니다. 판이 확정된 것은 `mcp.v0.64.12.go` 하나뿐이다.
- 이 문서의 줄 번호 근거는 실행한 바이너리의 caller 필드다. 사본 줄 번호(`typecheck_cache.go`, `mcp.go`)는 「판 미확정 사본 기준」 이다.
- 태그 `zzet/gortex@v0.64.12` 를 다시 받아 대조하지 않았다(승인 범위 밖 다운로드). **안 봤음.**

## `--semantic-mode callgraph` 관측

- 바이너리 안 문자열 `callgraph` 는 1 번 나오고, 그것은 플래그 도움말 `Go analysis mode: typecheck or callgraph` 안에 있다(python 바이트 탐색).
- `golang.org/x/tools/go/callgraph` · `go/ssa` · `callgraph/{vta,cha,rta}` 기호는 0 번이다.
- 두 세션의 stderr 로그 메시지 종류는 종료 단계 줄을 빼면 같다. go-types 수치도 같다.
- 질의 130 건 중 126 건은 파싱 결과가 같았다. 나머지 4 건(`find_implementations`)은 순서만 다르고 집합은 같다.
- 결론: 이 판에서는 플래그가 받아들여지지만, 관측된 효과가 없다. 원인(코드 경로)은 소스 판이 확정되지 않아 **미확인**이다.
