# a227 Gortex 격리 시험 — 1단계 증거 (설치 0)

작성 2026-12-05. 방법: `gh api` 로 개별 파일·메타데이터 읽기, WebFetch 1건(dev.to), OSV/GHSA 조회.
Gortex 다운로드·실행·설치 0. 원문 사본: 이 파일 옆 `gortex-src/` (텍스트만, 실행 안 함).

기준 리비전: 코드 인용은 기본적으로 `main@5c77bb847` (2026-12-05T00:10Z).
최신 릴리스 `v0.64.12` 와 main 은 583 커밋 차이. 핵심 파일 9개를 두 리비전에서 blob sha 로 대조함:
`mcp_index.go`·`xdg.go`·`autostart.go`·`paths.go`·`semantic/config.go`·`embedding/provider.go`·`telemetry/send.go`·`upgrade.go` 는 같음,
`cmd/gortex/mcp.go` 만 다름(아래 6절). 나머지 인용은 main 기준이며 v0.64.12 와 같은지 안 봤음.

## 판정

**조건부 가능.** 로드맵의 중지 조건 둘(비 OSI 라이선스, 끌 수 없는 외부 전송)에 해당하지 않음.
조건은 「위험·조건」 절의 C1~C8.

## 1. 정체

- 저장소 `zzet/gortex`, Go(1.27.3, go.mod 1행대), 2026-04-06 생성, 별 2,804, 열린 이슈 298, archived 아님 (`gh api repos/zzet/gortex`).
- 최신 릴리스 `v0.64.12` 2026-12-01T02:06Z, 자산 37개. 그전 `v0.64.11` 2026-10-26. 릴리스 총 131개.
  월별 개수: 4월 35 · 5월 26 · 6월 34 · 7월 11 · 8월 11 · 9월 7 · 10월 6 · 11월 0 · 12월 1. 빈도가 줄었고 한 판에 변경이 큼(v0.64.12 = 병합 PR 377, 보안 권고 5건).
- 알려진 회귀·결함(열린 이슈, 2026-11-30~12-04): #1778 동시 편집 중 WAL 8–31 GB, #1738 WAL 31 GB, #1769 공유 워크스페이스에서 health 100 인데 파일 대부분이 조회 안 됨, #1739 감시자 패치 4–19분, #1737 untrack 시 reload 멈춤, #1915 · #1873 · #1735 Claude 훅 문제. 대부분 데몬·훅·다중 에이전트 경로이고 단발 embedded 경로와의 관련은 확인 못 함.
- 자원(릴리스 노트 v0.64.12): 시작 최대 메모리 4.43 GB, WAL 최대 1.1–1.5 GB. 측정 코퍼스는 TossOS 와 다름.
- 이 기계 상태: `/` 사용률 93%, 남은 공간 30 GB. RAM 38 GB, 20코어. `gortex` 바이너리·`~/.gortex`·`$XDG_RUNTIME_DIR/gortex.sock` 없음. `~/.claude.json`·`~/.claude/settings.json`·`~/.codex/config.toml` 에서 `gortex` 문자열 0건.

## 2. 라이선스

- 현재: **Apache-2.0**. `LICENSE.md` 원문이 Apache License 2.0 전문. main 과 `v0.64.12` 태그의 sha256 이 같음(`aaede525…cfce4`). GitHub 판정 SPDX `Apache-2.0`. README 187–189행, NOTICE 도 Apache-2.0.
- `LICENSE.md` 커밋 이력(`gh api commits?path=LICENSE.md`):
  - `16b945d29` 2026-04-06 MIT
  - `4579ea78a` 2026-04-07 「Not decided about license yet」
  - `86ca34cbd` 2026-04-11 PolyForm Small Business 기반 source-available
  - `28bafa7f8` 2026-05-23 「relicense gortex under Apache 2.0」. PolyForm 파생 문구, 상업 라이선스 기준, 경쟁 제품 예외 조항을 없앰. README, CONTRIBUTORS, Claude 플러그인 문구도 같은 커밋에서 고침.
- dev.to 글은 2026-04-19 게시이고 「Source available under PolyForm Small Business」라고 적음. 즉 4-11~5-23 PolyForm 시기의 글이고, 지금은 맞지 않음.
- 바이너리 조건: `.goreleaser.yml` 에 EULA 나 별도 license 파일 지정이 없음. archives `files:` 기본값이 LICENSE*·README* 를 넣는다는 것은 goreleaser 기본 동작에서 추정했고 tarball 은 안 열어 봄. **불일치 하나:** `.goreleaser.yml:144` 의 nfpm(deb/rpm/apk) 메타데이터가 `license: "Custom"` 으로 남아 있음(PolyForm 시절 잔재로 추정). tar.gz 를 쓰면 상관없음.
- 전이 의존성 라이선스: `THIRD_PARTY_NOTICES.md` 는 모듈 목록만 있고 라이선스 종류가 없음. 모듈별 라이선스는 **확인 못 함**. 로컬에서 내부 분석 도구로 쓰면 재배포가 아니라 영향은 낮다고 추정.

## 3. 의존성·CVE

- 직접 의존성(go.mod `require`, indirect 제외) 약 75개 + `go-sitter-forest/*` 문법 212개 + indirect 57개.
  무거운 것: tree-sitter 계열(`tree-sitter/go-tree-sitter v0.25.0`, 공식 문법 약 20개, `alexaandru/go-sitter-forest` 212개, cgo 필요), `modernc.org/sqlite v1.63.0`(순수 Go, SECURITY.md 595행), `golang.org/x/tools v0.53.0`(go/packages), `knights-analytics/hugot v0.9.0`, `yalue/onnxruntime_go`, `gomlx/go-huggingface`(임베딩), `mark3labs/mcp-go v1.7.0`, `google/go-github/v88`, `jackc/pgx/v5`, `charmbracelet/*`(TUI).
- cgo: **예**. 릴리스는 `CGO_ENABLED=1` 에 `-extldflags "-static"` 정적 링크(`.goreleaser.yml:46-75`). 소스 빌드에는 C 툴체인이 필요함.
- OSV 일괄 조회(2026-12-05): go.mod 의 모듈@판 344개(비 forest 132 + forest 212), 취약점 **0**.
  릴리스 바이너리에 정적으로 링크된 Go 표준 라이브러리 판은 안 봤음(빌드 이미지 `goreleaser-cross:v1.27`, `release.yml:243`).
- Gortex 자체 GHSA 11건(`gh api repos/zzet/gortex/security-advisories`). **전부 `v0.64.12` 이하에서 수정됨**:
  - v0.64.12 에서 수정(5건): `GHSA-7r63`(에이전트 쓰기가 `.git` 에 닿음, 비밀 가림 누락), `GHSA-pm83`·`GHSA-vv37`(eval-server Origin 검증 누락, 8.8), `GHSA-r4qw`(`/home` 추적 허용), `GHSA-mj98`(심링크로 저장소 밖 읽기), `GHSA-ccjq`(저장소 `.gortex.yaml` 의 `index.transforms` 가 임의 명령 실행, 7.8). `GHSA-ccjq` 의 patched 필드는 비어 있지만 v0.64.12 릴리스 노트 Security 절과 태그의 SECURITY.md 에 `GORTEX_ALLOW_LOCAL_TRANSFORMS` 게이트가 있음.
  - 그전 수정: `GHSA-vfwm`·`GHSA-2hvx` ≤v0.64.7, `GHSA-jh93` v0.64.2, `GHSA-6vhf`(CVE-2026-87003) 0.63.0, `GHSA-w42c`(CVE-2026-62964, write_file 저장소 탈출→코드 실행) v0.55.0.
  - 성격: 높음 9건 중 다수가 **MCP 쓰기 도구·HTTP 리스너·저장소 설정에서 명령 실행** 계열임. 쓰기 도구를 끄고 HTTP 를 안 쓰는 것이 기본 방어선이 됨.
- TossOS 저장소에는 `.gortex*` 파일이 없음. go:generate 지시문 0개, `import "C"` 0개.

## 4. 배포물 출처

- 릴리스 자산(v0.64.12): 각 아카이브와 패키지마다 `.sig`·`.pem`(cosign keyless), `checksums.txt`(+`.sig`/`.pem`), `multiple.intoto.jsonl`(SLSA provenance).
  `release.yml`: `sigstore/cosign-installer`, `cosign sign-blob`, 공개 뒤 전 서명 재검증 job(657–733행), `slsa-framework/slsa-github-generator/.github/workflows/generator_generic_slsa3.yml@v2.1.0`(750행). 이 로그는 실행 결과가 아니라 워크플로 정의임.
- 검증 명령(`docs/installation.md:151-183`): `cosign verify-blob --certificate-identity-regexp 'https://github\.com/zzet/gortex/\.github/workflows/.+@refs/tags/v.+' --certificate-oidc-issuer https://token.actions.githubusercontent.com`, `slsa-verifier verify-artifact --source-uri github.com/zzet/gortex --source-tag <TAG>`.
- 이 기계에는 `cosign`·`slsa-verifier` 가 **없음**. 깔려면 따로 승인이 필요함. 없으면 sha256 대조만 가능함.
- GitHub API 자산 다이제스트(v0.64.12): `gortex_linux_amd64.tar.gz` 61,361,041 B `sha256:ad9180abfe0a72d7d89327ec8ab62a6718c18f11ab4a9933361218aa44264d89`, `checksums.txt` `sha256:710f1d06d1edeae0b69a17a084cac6854676044907452b177f663b163d8d2d1b`.
- 소스 빌드: 가능함(`go install github.com/zzet/gortex/cmd/gortex@…`, C 툴체인 필요, `installation.md:187-212`). 그러나 go.mod 가 `go 1.27.3` 을 요구하고 이 기계는 `go1.26.5` 임. `GOTOOLCHAIN=auto` 면 **툴체인을 내려받음**. 소스 빌드는 툴체인 다운로드와 cgo 컴파일 승인이 따로 필요함. 바이너리 + 서명 검증 쪽이 단순함.

## 5. 네트워크·텔레메트리

- SECURITY.md 343–347행: 「No telemetry … no update or phone-home checks. With no LLM provider, federation, or forge tooling configured, Gortex makes no outbound network requests.」
- 텔레메트리(`docs/telemetry.md`, `internal/telemetry/send.go:29`): 익명 집계이고 **기본 OFF**. 기본 전송 엔드포인트가 **없음**(`GORTEX_TELEMETRY_ENDPOINT` 가 비면 전송 안 함). 끄는 법: `GORTEX_TELEMETRY=0`(최우선) 또는 `DO_NOT_TRACK=1`. 저장 위치 `<DataDir>/telemetry`(`xdg.go:98`). 설치 ID UUID 가 처음 쓸 때 만들어짐. 훅 진단 `~/.gortex/cache/hook-effectiveness.jsonl` 은 로컬 전용이고 훅에서만 씀.
- 업데이트 확인: `cmd/gortex/upgrade.go:35,138-155` 의 `latestReleaseVersion()` 이 `https://github.com/zzet/gortex/releases/latest` 를 GET 함. **`gortex upgrade` 를 실행할 때만** 부름. GitHub 코드 검색으로 `releases/latest` 를 찾으면 upgrade.go·upgrade_test.go 뿐이지만, 코드 검색은 기본 브랜치 색인이라 완전성은 보장 못 함.
- 기본값으로 켜진 네트워크 경로(끌 수 있음):
  1. **go-types 의미 분석의 모듈 다운로드.** `golang.org/x/tools/go/packages` 가 프로세스 환경을 그대로 물려받아 `go list` 를 돌림(`provider.go:322-328` `committedEnv` 는 committed 패스에서만 `GOWORK=off` 추가). 모듈이 없으면 GOPROXY(이 기계 기본 `https://proxy.golang.org,direct`)로 내려받으려 함(`module_gate.go:165` 주석 「GOPROXY download attempts」). → `GOPROXY=off GOFLAGS=-mod=readonly GOTOOLCHAIN=local` 로 끔.
  2. 임베딩 모델: 기본 `static`(바이너리에 GloVe 내장, 다운로드 0, `embedding/provider.go:70-73,104-106`). `local` 로 바꾸면 Hugging Face 에서 MiniLM 을 자동으로 받음(`hugot.go:25,208-245`). 끄는 법 `GORTEX_EMBEDDING_OFFLINE=1`(`hugot.go:193-206`).
  3. PR·forge 도구(`list_prs` 등, `post_review`): 호출할 때 GitHub API 나 `gh` 를 씀(SECURITY.md:361-362, mcp.md:712).
  4. LLM provider: 기본 없음(SECURITY.md:349-356). tiktoken 은 오프라인 로더임(`internal/tokens/models.go:221`).
- 결론: **끌 수 없는 외부 전송은 못 찾음.** 3단계에서는 네트워크 네임스페이스로 아예 막을 수 있음(이 기계에서 `bwrap --unshare-net` 실측 결과 `NET_BLOCKED`).

## 6. 쓰는 파일

| 명령 | 쓰는 곳 | 근거 |
|---|---|---|
| `gortex install` | `~/.claude.json`(MCP), `~/.claude/settings.json`(훅, `--no-hooks` 로 끔), `~/.claude/skills/gortex-*`, `~/.claude/commands/gortex-*.md`, `~/.claude/agents/`, `~/.claude/CLAUDE.md` 규칙 블록(`--no-claude-md`); codex 어댑터는 `~/.codex/config.toml`, `~/.codex/hooks.json`, `~/.codex/AGENTS.md`, `~/.agents/skills/gortex-*`, `~/.codex/agents/gortex-*.toml`; 그 밖에 어댑터 20여 개(`--agents` 로 고름) | `docs/agents.md:7-9,33-37,268-283`, `install.go:62-85` |
| `gortex init` | 저장소 `.mcp.json`, `.claude/settings.json`, `.claude/settings.local.json`(훅), `AGENTS.md` 마커 블록, `CLAUDE.md`(`@AGENTS.md` import), `.claude/skills/generated/*/SKILL.md`; 처음 실행 때 텔레메트리 안내 | `docs/agents.md:285-300`, `init.go:95-115`, `telemetry.md:117-121` |
| 데몬 시작 | 소켓 `$XDG_RUNTIME_DIR/gortex.sock`(Linux, `paths.go:70-71`), 덮어쓰기 `GORTEX_DAEMON_SOCKET`; pid·log 는 `<CacheDir>/daemon.pid`·`daemon.log`(덮어쓰기 `GORTEX_DAEMON_PIDFILE`·`_LOGFILE`, `paths.go:107-126`); 저장소 `<DataDir>/store`(`xdg.go:83`); **시작 때 이미 설치된 관리 파일(instruction profile·에이전트 파일) 갱신**(`daemon.go:269-270`, `agent_refresh.go:71-80` 이 `os.UserHomeDir()` 기준. 매니페스트가 없으면 안 씀, 160행) | 표시한 줄 |
| `gortex track` | 전역 `config.yaml` 에 저장소 목록. 추적한 루트는 모든 에이전트 세션이 읽고 **쓸 수 있는** 경계가 됨 | SECURITY.md:142,269-275 |
| `gortex mcp`(embedded) | 임시 저장소 `$TMPDIR/gortex-mcp-store-*/embedded.sqlite`(종료 때 지움, 48시간 지난 고아는 다른 실행이 정리, `mcp.go:207-227,397`); notebook 은 `--index` 를 명시하면 **그 저장소 안 `.gortex/`**, 추정 루트면 `<DataDir>/notebook-cache`(`mcp_index.go:66,70,88`); notes·feedback 은 `<CacheDir>`, savings 원장은 DataDir/CacheDir(`mcp.go:376-392`); active project 를 전역 config 에 기록(`mcp.go:459-463`) | 표시한 줄 |
| 공통 | `query-log.jsonl`(cache, 0600), 텔레메트리 디렉터리 | SECURITY.md:109 |

- 경로 규칙(`internal/platform/xdg.go:20-98`): 기본값은 전부 `$HOME/.gortex`. `XDG_CONFIG_HOME`·`XDG_DATA_HOME`·`XDG_CACHE_HOME` 가 **절대경로일 때만** `<XDG>/gortex` 로 옮겨짐. 데몬 소켓만 `XDG_RUNTIME_DIR` 을 따름.
- **설치·init 없이 MCP 만 띄우기: 가능함.** `gortex mcp` 는 먼저 데몬에 붙거나 자동으로 띄우려 함(`mcp.go:262`). 자동 기동은 `GORTEX_AUTOSTART=0|false|off|no` 로만 끔(`autostart.go:10-22`). 데몬이 없으면 사용자 수준 config(`<ConfigDir>/config.yaml`)에 `mcp.allow_embedded: true` 가 있어야 embedded 단발 서버로 감(`mcp.go:230-243`). 저장소 `.gortex.yaml` 로는 켤 수 없음.
  - 데몬이 없을 때 「embedded 로 넘어가는」 오류 분류(`daemon.ShouldFallBackToEmbedded`)는 **안 읽음**. 소켓 파일이 없을 때 넘어가는지는 3단계에서 실측해야 함.
- **훅 없이 쓰기: 가능함.** 훅은 `install`·`init` 만 씀. embedded 경로는 훅을 쓰지 않음(`mcp.go:250-560` 을 읽은 범위).
- **watcher 끄기:** embedded 는 `--watch` 기본값이 false 이고 `if mcpWatch` 일 때만 `indexer.NewWatcher`(`mcp.go:66,570-595`). 데몬은 추적 저장소마다 fsnotify 가 붙고 끄는 스위치를 못 찾음(`docs/onboarding.md:272`, `multi-repo.md:247-268` 에는 debounce·storm 만 있음). → 데몬을 쓰지 않음.
  - 주의: `--index`·`--watch` 를 주면 「deprecated and ignored」 경고가 stderr 에 나오는데(`mcp.go:105-113`), embedded 경로에서는 실제로 씀(`mcp.go:333-341,570`). 문서와 코드가 어긋나므로 3단계에서 실측함.
- **색인 위치 돌리기: 가능함.** XDG 3종 + `TMPDIR`(embedded 저장소) + `GORTEX_DAEMON_SOCKET`. 에이전트 파일 갱신이 `$HOME` 기준이라 `HOME` 도 격리하는 편이 안전함.
- **v0.64.12 만의 차이(위험):** v0.64.12 의 embedded 는 `srv.ServeStdio()` 를 cwd 없이 부름. main 에서는 `ServeStdioInDir(stdioCWD)` 로 고쳐짐(diff 530–540행). SECURITY.md:258-261: cwd 없는 세션(embedded stdio 대체 경로 포함)은 **operator 자세**를 받아 에이전트 채널 가드(.git·에이전트 설정 쓰기 거부)가 **적용되지 않음**. → v0.64.12 embedded 에서는 쓰기 도구를 반드시 막아야 함(C4).

## 7. MCP 도구

- 표면(mcp.md:48-200): 기본은 **compact 21개**(`hide` 모드): `explore, search, read, relations, trace, analyze, ask, change, review, pr, recall, workspace, response, capabilities, edit, refactor, remember, workspace_admin, overlay, session, publish_review`. legacy 전체는 약 180개(`full`).
- 쓰기·부작용 도구(SECURITY.md:180-184, mcp.md):
  - 파일 수정: `write_file, edit_file, edit_symbol, rename_symbol, batch_edit, move_inline, safe_delete_symbol, apply_code_action, fix_all_in_file`
  - 파일 생성: `export_graph, generate_docs, generate_wiki, generate_skill`
  - 경계 확장: `track_repository`(·`workspace_admin track`), `index_repository`
  - 외부 게시: `post_review`·`publish_review`
  - Gortex 저장소 쓰기: `store_memory, save_note, suppress_finding`
  - compact 표면에서는 `edit`·`refactor`·`change`·`workspace_admin`·`remember`·`publish_review` 가 이것들로 연결됨.
- 일반 쉘·명령 실행 도구는 문서에서 **못 찾음**. `get_test_targets` 는 실행 명령을 반환만 하고 실행하지는 않음(mcp.md:641). 프로세스 실행은 git, LSP, 설정한 LLM·forge, 설정한 transform·plugin 뿐(SECURITY.md:369-386).
- 끄는 설정:
  - 프리셋 `readonly`(「mutating tools 를 뺀 전부」, mcp.md:110) 또는 `nav`(편집기 없는 탐색)
  - `GORTEX_TOOLS=<도구,도구,…>` 명시 allowlist + `GORTEX_TOOLS_MODE=hide`(목록에서 지우고 호출도 막음, mcp.md:128)
  - 운영자 config `mcp.tools.deny` 는 모든 세션의 상한(mcp.md:119,160-170)
  - `readonly` 의 정확한 구성원 목록은 **안 셈**. → 명시 allowlist 를 권장함.

## 8. Go 분석 방식

- 3층(`internal/semantic/config.go:111-160`, `docs/lsp.md`):
  1. tree-sitter(cgo, 항상)
  2. **go-types**(우선순위 1, 기본 켜짐, `Mode: "typecheck"`): 프로세스 안에서 `golang.org/x/tools/go/packages` 를 씀. LSP 가 아님.
  3. scip-go(2), gopls(3): PATH 에 바이너리가 있을 때만 씀. EagerLSP 기본 false(`config.go:53-62`). 진단·코드 액션 도구 호출 때 지연 기동함.
- go-types 가 실행하는 것: `go list` 를 `NeedTypes|NeedTypesInfo|NeedSyntax|NeedCompiledGoFiles`(`provider.go:2154-2188`)와 `NeedExportFile`(`typecheck_cache.go:518-522`)로 부름.
  - `-export`·`-compiled` 는 **go 컴파일러를 돌리고**, cgo 패키지면 C 컴파일러도 돌림. `-buildvcs=false`, `-trimpath` 를 붙임(`provider.go:295-319`). 결과물은 GOCACHE 에 씀.
  - **`go generate` 는 돌리지 않음**(go list 는 generate 를 실행하지 않음, Go 일반 지식). 테스트·패키지 코드를 실행하지 않음. Go 에는 build script 가 없음.
  - 빌드 태그는 기본 컨텍스트만 씀. `GOFLAGS=-tags=…` 가 없으면 태그 파일이 빠짐. TossOS 비시험 Go 파일 중 `//go:build` 가 있는 파일 154개. 그중 어떤 태그가 빠지는지는 안 셈.
  - 테스트 패키지 포함 여부 `p.includeTest` 의 기본값은 안 봤음.
- TossOS 운영 빌드는 `CGO_ENABLED=0`(Dockerfile:9). 따라서 `CGO_ENABLED=0` 을 줘도 분석 대상이 운영 빌드와 같고 C 컴파일러가 돌지 않음.
- gopls: `~/go/bin/gopls` 가 있지만 이 셸의 PATH 에는 없음(`command -v gopls` 결과 없음). 끄는 법: `GORTEX_LSP_DISABLE=all`(SECURITY.md:499-502). Go 저장소에서 gopls 가 빌드 코드를 돌리는 위험은 rust-analyzer·Gradle 계열보다 작음. 하지만 gopls 도 `go list` 를 돌리고 GOPROXY 를 탐(gopls 동작은 일반 지식, Gortex 코드 아님).
- `--semantic-mode callgraph`: SSA + **VTA 호출 그래프**, 약 15–30초(`goanalysis/provider.go:37`). 인터페이스 디스패치 엣지 측정에 후보임.
- 4단계에서 쓸 질의:
  - legacy 이름: `get_callers`(역방향, `caveat` 필드에 `coverage_incomplete` 등), `get_call_chain`(정방향), `find_implementations`, `find_usages`, `get_class_hierarchy`, `get_dependencies`/`get_dependents`, `graph_query`(예 `nodes kind=function name~X | traverse calls in`), `graph_stats`
  - compact 이름: `relations`, `trace`
  - CLI: `gortex query callers|calls|implementations <id> --format json`(cli.md:276-286). 데몬이 필요한지는 확인 못 함.
- 엣지 출처 등급: `ast_inferred`, `text_matched`, `lsp_resolved`, `lsp_dispatch`(lsp.md:5-9). go-types 결과가 어떤 등급명인지는 안 봤음.

## 9. 다중 저장소 공유

- 데몬 모델: **사용자당 데몬 하나 + SQLite 저장소 하나**(`<DataDir>/store`). 모든 추적 저장소가 그 하나를 같이 씀. 여러 MCP 클라이언트는 소켓 프록시(`gortex mcp`)로 붙음. 단일 작성자라 CGC 의 공유 Kùzu 잠금 충돌 같은 구조는 **아님**.
- 대신 결합 위험이 있음:
  - 추적 루트의 합집합이 모든 세션의 읽기·쓰기 경계가 됨(SECURITY.md:163-175,269-275). TossOS 세션이 다른 추적 프로젝트(StockOS 등)를 절대경로로 쓸 수 있음.
  - 데몬 하나가 죽거나 막히면 전 프로젝트가 영향을 받음(#1737·#1778·#1769).
  - 소켓 기본값 `$XDG_RUNTIME_DIR/gortex.sock` 이 사용자 전역임.
- embedded 모델: 프로세스마다 비공개 임시 저장소. 공유와 잠금이 없고 실행할 때마다 다시 색인함(architecture.md:56, `mcp.go:381-397`).
- 권장: 프로젝트 공유를 피하려면 embedded + 프로젝트 전용 XDG·TMPDIR. 데몬을 쓸 때도 `GORTEX_DAEMON_SOCKET` 과 XDG 를 프로젝트마다 따로 둠.

## 3단계 격리 설치 절차 초안 (승인 뒤에만)

전제: 전용 디렉터리 `ISO=/home/daniel/a227-gortex`(ext4, `/mnt/D` FUSE 회피). 저장소·전역 설정에는 쓰지 않음.

### 3-0 사전 측정 (설치 전)
```sh
set -euo pipefail
ISO=/home/daniel/a227-gortex; TOSS=/mnt/D/Axipient/workspace/TossOS
mkdir -p "$ISO"/{dl,bin,home,xdg/config/gortex,xdg/data,xdg/cache,xdg/run,tmp,gocache,log,snap,pre}
git -C "$TOSS" rev-parse HEAD > "$ISO/pre/toss-head"
git -C "$TOSS" status --porcelain=v1 --ignored > "$ISO/pre/toss-status"
for f in ~/.claude.json ~/.claude/settings.json ~/.claude/CLAUDE.md ~/.codex/config.toml ~/.codex/AGENTS.md ~/.gitconfig; do
  [ -e "$f" ] && printf '%s %s\n' "$(grep -c -i gortex "$f" || true)" "$f"; done > "$ISO/pre/global-gortex-count"
sha256sum ~/.claude/settings.json ~/.claude/CLAUDE.md ~/.codex/config.toml > "$ISO/pre/global-sha" 2>/dev/null || true
ls -d ~/.gortex ~/.claude/skills/gortex-* ~/.claude/commands/gortex-* ~/.claude/agents/gortex-* ~/.agents/skills/gortex-* ~/.codex/agents/gortex-* /run/user/1000/gortex.sock /tmp/gortex-* 2>&1 | tee "$ISO/pre/absent"   # 전부 「No such file」 이어야 함
ls ~/go/pkg/mod/cache/download | wc -l > "$ISO/pre/modcache-count"
df -B1 / > "$ISO/pre/df"
```
`~/.claude.json` 은 Claude 가 계속 고쳐 쓰므로 sha 를 비교하지 않고 `gortex` 문자열 개수만 비교함.

### 3-1 다운로드·검증 (`gh` 읽기만, 실행 0)
```sh
gh release download v0.64.12 -R zzet/gortex -D "$ISO/dl" \
  -p gortex_linux_amd64.tar.gz -p 'gortex_linux_amd64.tar.gz.*' -p 'checksums.txt*' -p multiple.intoto.jsonl
cd "$ISO/dl"
grep ' gortex_linux_amd64.tar.gz$' checksums.txt | sha256sum -c -        # OK 여야 함
sha256sum gortex_linux_amd64.tar.gz   # ad9180ab…4d89 (GitHub API 다이제스트)와 같아야 함
# 선택(cosign·slsa-verifier 설치 승인 시): installation.md:162-181 의 두 명령
mkdir x && tar -tzf gortex_linux_amd64.tar.gz && tar -xzf gortex_linux_amd64.tar.gz -C x   # 목록 먼저 확인
install -m 0755 x/gortex "$ISO/bin/gortex"
```

### 3-2 측정 대상 고정 사본 (TossOS 는 읽기만)
```sh
git clone --no-hardlinks --no-checkout "$TOSS" "$ISO/snap/TossOS"
git -C "$ISO/snap/TossOS" checkout --detach "$(cat "$ISO/pre/toss-head")"
```

### 3-3 사용자 수준 config (`$ISO/xdg/config/gortex/config.yaml`)
```yaml
mcp:
  allow_embedded: true
  tools:
    preset: nav
    mode: hide
    deny: [write_file, edit_file, edit_symbol, rename_symbol, batch_edit, move_inline,
           safe_delete_symbol, apply_code_action, fix_all_in_file, index_repository,
           track_repository, post_review, publish_review, export_graph, generate_docs,
           generate_wiki, generate_skill, store_memory, save_note, suppress_finding]
```
`semantic`·`embedding`·`telemetry` 는 기본값(go-types 켬, static, OFF)을 그대로 둠. 이 키 이름이 v0.64.12 config 로더에서 그대로 먹는지는 3단계 첫 실행의 `tool_profile` 출력으로 확인함.

### 3-4 실행 래퍼 (`$ISO/run-gortex-mcp.sh`)
루트를 읽기 전용으로 두고 `$ISO` 만 쓰기 가능, 네트워크 없음, 환경을 비우고 필요한 값만 넣음.
```sh
#!/bin/sh
ISO=/home/daniel/a227-gortex; SNAP=$ISO/snap/TossOS
exec /usr/bin/bwrap --ro-bind / / --bind "$ISO" "$ISO" --dev /dev --proc /proc \
  --unshare-net --die-with-parent --chdir "$SNAP" \
  /usr/bin/env -i \
    HOME="$ISO/home" PATH="$ISO/bin:/usr/local/go/bin:/usr/bin:/bin" LANG=C.UTF-8 \
    XDG_CONFIG_HOME="$ISO/xdg/config" XDG_DATA_HOME="$ISO/xdg/data" \
    XDG_CACHE_HOME="$ISO/xdg/cache" XDG_RUNTIME_DIR="$ISO/xdg/run" TMPDIR="$ISO/tmp" \
    GORTEX_DAEMON_SOCKET="$ISO/xdg/run/gortex.sock" GORTEX_DAEMON_PIDFILE="$ISO/xdg/run/daemon.pid" \
    GORTEX_DAEMON_LOGFILE="$ISO/log/daemon.log" \
    GORTEX_AUTOSTART=0 GORTEX_TELEMETRY=0 DO_NOT_TRACK=1 \
    GORTEX_EMBEDDING_OFFLINE=1 GORTEX_LSP_DISABLE=all \
    GORTEX_TOOLS="graph_stats,search_symbols,find_files,get_symbol,get_file_summary,get_callers,get_call_chain,find_usages,find_implementations,get_class_hierarchy,get_dependencies,get_dependents,graph_query,tool_profile" \
    GORTEX_TOOLS_MODE=hide \
    GOPATH=/home/daniel/go GOMODCACHE=/home/daniel/go/pkg/mod GOCACHE="$ISO/gocache" \
    GOPROXY=off GOFLAGS=-mod=readonly GOTOOLCHAIN=local GOWORK=off CGO_ENABLED=0 \
  "$ISO/bin/gortex" mcp --index "$SNAP" 2>>"$ISO/log/mcp.stderr"
```
- 먼저 같은 bwrap·env 로 `go list -deps ./... >/dev/null` 를 사본에서 돌려 봄. GOPROXY=off 에서 모듈캐시가 충분한지, 읽기 전용 모듈캐시에서 go 가 실패하지 않는지 확인함. 실패하면 go-types 가 degraded 로 떨어져 측정이 tree-sitter 만 재게 됨.
- `$SNAP` 안에 `.gortex/` notebook 이 생길 수 있음. 사본이라 허용함.

### 3-5 수동 MCP 등록 (저장소 파일 아님, 사용자가 위치를 고름)
`$ISO/mcp.json`:
```json
{ "mcpServers": { "gortex-a227": { "type": "stdio", "command": "/bin/sh",
  "args": ["/home/daniel/a227-gortex/run-gortex-mcp.sh"] } } }
```
세션 한정 로드: `claude --mcp-config /home/daniel/a227-gortex/mcp.json`. 설정 파일에 쓰지 않는 방식으로 알고 있으나 미실측이므로, 실행 뒤 `~/.claude.json` 의 gortex 개수로 확인함. 측정을 스크립트로 할 경우 MCP 등록 없이 래퍼에 JSON-RPC 를 stdin 으로 넣는 방식도 됨.

### 3-6 사후 점검 (각 실행 뒤)
1. `git -C $TOSS status --porcelain=v1 --ignored` 를 `pre/toss-status` 와 비교함. 같아야 함. `.codegraph/` 는 기존 sync 훅이 쓰는 곳이므로 비교에서 제외함.
2. `find $TOSS -name '.gortex*'` 결과 0이어야 함.
3. `pre/global-gortex-count` 와 `pre/global-sha` 를 다시 계산해 같은지, `pre/absent` 의 목록이 여전히 없는지 확인함.
4. `ls ~/go/pkg/mod/cache/download | wc -l` 가 같아야 함. `~/.cache/go-build` 의 mtime 이 그대로인지 봄.
5. `pgrep -af gortex` 가 0이어야 함(종료 뒤). `/tmp/gortex-*` 와 `/run/user/1000/gortex.sock` 이 없어야 함.
6. `du -sh $ISO` 와 `df` 로 디스크를 봄. **$ISO 가 10 GB 를 넘으면 중지함.**
7. `$ISO/log/mcp.stderr` 에서 「embedded server」 줄을 찾음(데몬이 아닌 embedded 로 떴다는 증거). 또 `allow`·`deny`·`ignored` 경고가 있는지 봄.

전용 디렉터리 밖에 쓰기가 하나라도 보이면 되돌리고 중지함. bwrap 아래에서는 원리상 불가능하지만, 래퍼 밖에서 실행한 명령(3-1·3-2)도 같은 점검에 포함함.

## 위험·조건

- **C1 판 고정** `v0.64.12`. 공개 GHSA 11건이 전부 수정된 첫 판이고, 이전 판에는 높음 등급 5건이 열려 있음. main 은 583 커밋 앞서 있고, 다음 판(docs/upgrade-v0.64.13.md)은 미출시임.
- **C2 배포물 검증** sha256 두 출처(checksums.txt, GitHub API 다이제스트)를 대조함. cosign·SLSA 검증은 해당 도구 설치 승인이 별도로 필요함. 승인이 없으면 「서명 검증 안 함」으로 기록함.
- **C3 install·init·track·daemon 금지** embedded 단발만 씀. `GORTEX_AUTOSTART=0` 을 줌. 데몬이 시작 때 에이전트·instruction 파일을 갱신하는 코드가 있음(`daemon.go:269-270`).
- **C4 쓰기 도구 차단** 명시 allowlist + hide + config deny 를 씀. 근거: v0.64.12 embedded stdio 는 cwd 없이 떠서 operator 자세를 받아 `.git`·에이전트 설정 가드가 적용되지 않음. 과거 GHSA 다수가 쓰기 도구 탈출이었음.
- **C5 네트워크 차단** bwrap `--unshare-net` + `GOPROXY=off` + `GORTEX_EMBEDDING_OFFLINE=1` + `env -i` 로 토큰 환경변수를 넘기지 않음.
- **C6 빌드 코드 실행 범위** go-types 는 `go list -export` 로 컴파일러를 돌림. `CGO_ENABLED=0`, `GOTOOLCHAIN=local`, `GORTEX_LSP_DISABLE=all` 을 줌. TossOS 에 go:generate 와 cgo 가 없으므로 실행되는 저장소 코드는 0으로 추정함.
- **C7 디스크** `/` 가 93%, 30 GB 남음. 열린 이슈에 WAL 8–31 GB 사례가 있음. embedded 임시 저장소도 `$ISO/tmp` 아래이므로 10 GB 상한을 넘으면 중지함.
- **C8 측정 공정성** go-types 는 기본 빌드 태그만 봄(태그 파일 154개). tree-sitter 기반 CodeGraph 와 대상 파일 집합이 다를 수 있으므로 4단계 정답 세트를 만들 때 태그를 명시함. typecheck 모드와 callgraph(VTA) 모드를 따로 기록함.
- 남은 위험:
  - bwrap 아래 읽기 전용 모듈캐시에서 go 가 실패할 가능성(미실측)
  - `ShouldFallBackToEmbedded` 의 분류 미확인. 소켓이 없을 때 embedded 로 넘어가지 않으면 설정만 바꿔서는 못 띄움.
  - `--index` 「deprecated」 경고와 실제 사용이 어긋남(실측 필요)
  - `readonly`·`nav` 구성원 미열거. allowlist 로 우회함.
  - 전이 의존성 라이선스 미확인
  - 코드 인용 대부분이 main 기준이고 v0.64.12 와의 동일성은 9개 파일만 확인함
  - GitHub 코드 검색은 기본 브랜치 색인이라 「없음」 주장(업데이트 확인 등)의 완전성은 보장 못 함

## 출처
- https://github.com/zzet/gortex (README, LICENSE.md, NOTICE, SECURITY.md, docs/*.md, .goreleaser.yml, .github/workflows/release.yml, go.mod, cmd/gortex/*.go, internal/**)
- https://github.com/zzet/gortex/commit/28bafa7f8 (재라이선스)
- https://github.com/zzet/gortex/releases/tag/v0.64.12
- https://github.com/zzet/gortex/security/advisories (GHSA 11건)
- https://api.osv.dev/v1/querybatch (344 모듈, 0건), https://api.osv.dev/v1/query (github.com/zzet/gortex → GHSA-w42c / GO-2026-7003)
- https://dev.to/zzet/i-built-a-code-intelligence-engine-because-nothing-else-worked-for-my-cross-repo-setup-2bc3 (2026-04-19, PolyForm 표기)
- https://betterstack.com/community/guides/ai/gortex-code-knowledge-graph/ (검색 결과에만 나옴, 본문은 안 읽음)
