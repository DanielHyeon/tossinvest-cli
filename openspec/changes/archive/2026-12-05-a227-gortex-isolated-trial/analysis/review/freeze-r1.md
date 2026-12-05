# a227 proposal-freeze 적대 리뷰 r1 (경량 1회, 읽기 전용)

대상: `/home/daniel/tossos-work/a227` branch `tools/a227-gortex-isolated-trial` HEAD `75d096e40`(worktree clean 확인).
Gortex 소스는 `gh api repos/zzet/gortex/contents/<path>?ref=v0.64.12` 로만 읽음(사본: scratchpad `gortex-src/`, 실행 0).
gortex 다운로드·실행 0, codegraph sync·index·install 0(status · callers 읽기만, primary checkout 대상).

## 1. 판정

**BLOCKER 1 · P1 2 · P2 5 · P3 7.** 1 개(BLOCKER)를 고치기 전에는 2.2(다운로드·설치)로 가지 말 것.

## 2. 발견

### B1 [BLOCKER] bwrap 래퍼가 unix 소켓과 PID 공간을 막지 않는다 — 「래퍼 밖 쓰기는 원리상 불가능」이 거짓
- 위치: evidence 3-4 래퍼, 3-6 끝 문단(「bwrap 아래에서는 원리상 불가능」), design D1 멈춤 조건, proposal What Changes.
- 결함: `--ro-bind / /` 는 파일 쓰기만 막는다. 경로 기반 unix 소켓의 `connect()` 는 읽기 전용 마운트에서도 된다. `--unshare-net` 은 TCP 와 추상 소켓만 막는다. `--unshare-pid` · `--new-session` 이 없어 호스트 프로세스도 보인다.
- 실측(같은 bwrap 인자, gortex 아님, 무해 질의):
  - `curl --unix-socket /var/run/docker.sock http://x/_ping` → `docker ping: OK rc=0`. 사용자는 `docker` 그룹(985)이라 root 와 같은 권한이다. `docker ps` 에 운영 엔진 `tossos-tossos-1` · `tossos-httpapi-1` 이 있다.
  - `dbus-send --bus=unix:path=/run/user/1000/bus … GetId` → `string "3fb46d34…"` 를 받았다. 세션 버스로 `systemd-run --user` 같은 샌드박스 밖 프로세스 기동이 가능하다(네트워크도 같이 열린다).
  - 연결 가능한 소켓 경로(이름만 나열, 내용은 안 읽었고 접속도 안 함): `/tmp/.X11-unix/X1`, `/tmp/.s.PGSQL.5432`, `~/.ssh/ssh-agent.sock`, `~/.codex/ipc/ipc.sock`, `~/.config/tossctl/.mode-control/modectl.sock`, `.alert-control/alerts.sock`, `.position-policy-runtime/runtime.sock`, `.strategy-runtime-read/runtime.sock`.
  - 샌드박스 안 `ls /proc` 숫자 항목 783 개 → 호스트 PID 공간이 그대로 보인다. `/proc/<gnome-shell pid>/environ` → `environ_readable`(내용은 안 읽음). `kill -0 <host pid>` → `can_signal_host_pid`. `ptrace_scope=1`.
- 실패 시나리오: 서명 검증 없이(체크섬만) 들인 바이너리, 또는 쓰기 도구 가드가 빠진 v0.64.12 operator 자세에서 실행 경로가 하나라도 열리면 다음이 가능하다. Docker API 로 운영 엔진을 정지시키면 손절이 사라진다(안전 불변식 4, [[엔진 정지 = 손절 없음]]). mode-control 소켓에 접근할 수 있고, 같은 uid 프로세스를 kill 할 수 있으며, 다른 프로세스의 env 토큰을 읽을 수 있다. 3-6 점검은 파일 몇 개의 개수·sha 만 보므로 이런 경로는 어느 것도 못 잡는다.
- 제안 수리(한 줄): `--ro-bind / /` 를 버리고 최소 바인드로 바꾼다 — `--unshare-all --new-session --die-with-parent --ro-bind /usr /usr`(+ `/lib*` · `/etc/{ssl,passwd,…}` 필요분) `--ro-bind /usr/local/go … --ro-bind ~/go/pkg/mod … --tmpfs /tmp --tmpfs /run --dir $HOME` 를 쓰고 쓰기 디렉터리만 `--bind` 한다. 연기 시험에 세 단언을 넣는다: 「래퍼 안 `find / -xdev -type s` 0」, 「docker `_ping` 실패」, 「`/proc` PID 수 ≤ 10」.

### P1-1 [P1] embedded 색인은 비동기이고 semantic 에는 120 초 시한이 있다 — 측정이 부분 그래프를 조용히 잴 수 있다
- 위치: design D2(연기 시험 직후 `get_callers`), D5, 위험 절의 「degraded 기록」(판별법 없음), tasks 2.4 · 3.3.
- 근거(v0.64.12 `cmd/gortex/mcp.go`):
  - 515–520행: `go func(){ errCh <- srv.ServeStdio() }()` 로 MCP 가 먼저 뜬다.
  - 521–533행: 「Background: index … graph populates while MCP is live」. `idx.Index` 가 끝나면 stderr 에 `[gortex] indexed %d files … in %dms` 를 찍는다.
  - 594–598행: `errCh` 가 돌아오면(stdin EOF) 프로세스가 끝난다.
  - `internal/config/config.go:1934-1936`: `Semantic{Enabled: true, TimeoutSeconds: 120}`.
- 실패 시나리오:
  - JSON-RPC 를 stdin 으로 흘려 넣고 닫으면 색인 전 질의가 빈 결과나 tree-sitter 결과를 받는다. 색인 도중에 프로세스가 끝날 수도 있다.
  - cold GOCACHE 에서 `go list -export`(전 저장소 + 시험)가 120 초를 넘으면 go-types 가 시한 초과로 빠진다. 그래도 수치는 「typecheck 모드」 로 보고된다.
- 제안 수리: 질의 전 stderr 의 `indexed N files` 줄과 semantic 완료·시한 초과 표지를 기다리고 기록한다. 래퍼 안에서 같은 env 로 GOCACHE 를 미리 데운다. `.gortex.yaml` 의 `semantic.timeout_seconds` 를 올린다. 결과 엣지마다 출처 등급(`lsp_resolved` 등)을 저장한다.

### P1-2 [P1] D7 사전 등록이 결정적이지 않다 — 갈림길이 열려 있다
- 위치: design D7 · D6 · D3.
- 결함: 비교 칸이 2 구성(무태그 · testseams) × 시험 포함·제외 × Gortex 2 모드(typecheck · callgraph) = 8 개다. 그런데 D7 은 어느 칸이 판정 칸인지, 두 모드 중 하나만 통과해도 되는지 정하지 않았다.
  - 정답은 정적 호출만 담는다. 인터페이스 디스패치 · 함수 값 · 「정답 밖」 태그 파일의 호출자를 도구가 내면 FP 인지 제외인지가 D7 정밀도 정의에 없다.
  - 실례: 표본 `Issuer.IssueReduction` 주변의 `exitloop.go:1620 o.opts.Issuer.IssueReduction` 는 `ReductionIssuer` 인터페이스 호출이다(`internal/app/engine/exitloop.go:135,184`). callgraph(VTA) 모드는 이런 실제 호출을 낸다. 정적 정답에서는 그것이 FP 가 되어 VTA 가 구조적으로 벌을 받는다.
  - 「CodeGraph 보다 높다」 는 여유폭이 없다. 엣지 수백 개 규모에서 한두 건 차이로 판정이 갈린다.
- 제안 수리: 판정 칸 하나를 고정한다(예: 무태그 + 시험 포함, 모드별 각각 판정). 정밀도 분모에서 「동적 정당 · 함수 값 · 구성 밖」 범주를 빼고, 그 범주는 따로 보고한다. 1번 기준은 「CodeGraph 가 놓친 정답 엣지 ≥ k 개(사전 고정)」 로 바꾼다. 슬롯 목적이 「누락 후보」 이므로 그쪽이 맞다.

### P2-1 [P2] D2 의 config 층은 v0.64.12 에서 효과가 없고, 옮기면 allowlist 를 넓힌다
- 위치: evidence 3-3(`$ISO/xdg/config/gortex/config.yaml` 의 `mcp.tools.{preset: nav, mode, deny}`), design D2 「+ config deny」.
- 근거:
  - `internal/config/global.go:160-168`: `GlobalMCPConfig` 는 `allow_embedded` 하나뿐이다. `mcp.tools` 는 `Config.MCP.Tools`(`config.go:1809`)에 있고, 그 파일은 `.gortex.yaml` 이다(`newConfigViper` `SetConfigName(".gortex")`, `Load` 는 cwd → `platform.ConfigDir()`, `config.go:1947-1953,2036`). 따라서 `deny` · `preset` · `mode` 는 조용히 무시된다.
  - 반대로 `.gortex.yaml` 로 옮기면 `mergeToolPolicyEnv`(`tool_presets.go:428-442`)가 config 의 preset `nav` 를 유지하고 env 이름을 Allow 로 더한다. 노출 집합이 `navPresetTools`(explore · smart_context · read_file · search_text · find_overrides …) ∪ allowlist 가 되어 「⊆ allowlist」 단언이 깨진다.
  - allowlist 14 개 이름은 v0.64.12 에 있다(`NewTool("get_callers"…)` 등, `tool_profile` 은 `tool_profile.go:177`, `find_files` 는 preset 목록에서만 확인). 따라서 이름 불일치 때문에 모두 숨겨져 공허하게 통과하는 경우는 아니다. 다만 단언이 「부분집합」 뿐이라 비어 있어도 통과하는 구조는 남아 있다.
  - D2 의 쓰기 계열 부분 문자열 목록은 권위 목록 `internal/daemon/mutating.go ToolEffects`(surface_memories · notebook_save · feedback · scaffold · save_scope · set_active_project · enrich_* · overlay_* · simulate_chain …)보다 좁다.
- 제안 수리: `.gortex.yaml`(ConfigDir)에 `deny` 만 두고 preset 은 없앤다. 또는 `GORTEX_TOOLS` 에 `-name` delta 를 쓴다. 연기 시험은 다음 셋을 단언한다: 노출 집합 == 기대 집합(필수 `get_callers` · `get_call_chain` · `find_implementations` 포함), 노출 ∩ `ToolEffects` 키 = ∅, 숨긴 도구 하나를 호출하면 거절.

### P2-2 [P2] D3 의 `go list -deps -export -json` 만으로는 이 저장소를 type-check 할 수 없다
- 위치: design D3.
- 근거:
  - 이 저장소에는 `export_test.go` 23 개, `package *_test` 를 쓰는 파일 319 개가 있다. x_test 패키지는 p 의 **시험 변형**("p [p.test]")을 import 해야 하므로 `-test` 와 패키지별 `ImportMap` 처리가 필요하다.
  - 실측(래퍼와 같은 bwrap · env, scratch GOCACHE): `go list -test -export … ./internal/riskcalc` → `riskcalc_test [riskcalc.test]|…|E`, ImportMap 이 채워진다. export 가 없는 것은 `unsafe` 뿐이다.
  - 소스에서 check 한 객체와 export data 객체는 identity 가 다르다. 그래서 이름 키 정규화가 필수다.
  - 제네릭 함수 파일 6 · 제네릭 수신자 1: 인스턴스 메서드는 `Func.Origin()` 정규화가 필요하다.
  - 패키지 수준 `var` 초기화식 · `init` 의 호출자 정의가 없다.
- 제안 수리: D3 에 `go list -test -deps -export -json` + ImportMap 별 importer, `Origin()` 정규화, 「패키지 초기화」 를 별도 호출자 범주로 명시한다.

### P2-3 [P2] 표본 정의가 모호하고 선정 조건이 편향된다
- 위치: design D4.
- 근거:
  - `Issuer.IssueReduction` 후보가 둘이다.
    - `execgw.(*Issuer).IssueReduction(ReductionRequest)`(`internal/execgw/issue.go:86`): 비시험 정적 호출자는 `flatten.(*Saga).decisionFor`(`flatten.go:667`)뿐이다.
    - exit loop 의 `o.opts.Issuer.IssueReduction(ReductionIssuance)`: `ReductionIssuer` 인터페이스 → `RiskGuardian.IssueReduction`(`riskguardian.go:587`).
    - CodeGraph `callers IssueReduction` 은 targets 6 · ambiguous True 다.
  - 「정답 호출자 ≥ 1」 조건은 인터페이스로만 불리는 함수와 죽은 함수를 표본에서 뺀다. 그런데 누락 후보 가치(VTA)와 FP 행동이 드러나는 곳이 바로 그 모집단이다.
  - 미시 지표는 소수 함수에 쏠린다. CodeGraph 기준으로 `ExitObserver` 61 호출자(시험 56), `ObserveOnce` 27(시험 25)이고, 12 개 중 7 개는 호출자가 1 이하다.
- 제안 수리: 12 개를 `패키지경로.(수신자).이름 @ base 파일:줄` 로 고정한다. 「정적 호출자 0 · 동적만」 층을 따로 n 개 둔다. 판정은 함수별 표와 거시 지표를 같이 본다.

### P2-4 [P2] 하네스 · CodeGraph 가 래퍼 밖에서 도는데 D1 은 「래퍼 밖은 다운로드 · 체크섬 · 압축 해제뿐」 이라고 한다. 그 env 도 정해져 있지 않다
- 위치: design D1 · D3 · D5, evidence 3-6 #4(`~/.cache/go-build` mtime, modcache 개수).
- 실패 시나리오: 하네스의 `go list -export` 를 기본 env 로 돌리면 `~/.cache/go-build` 에 써서 3-6 #4 가 거짓 멈춤을 낸다. 모듈이 빠지면 GOPROXY 로 받으므로 네트워크가 나간다. `make sdd-sync` 가 쓰는 경로도 3-6 기준에 없다. Gortex 는 `-trimpath -buildvcs=false` 를 쓰므로(evidence §8), 하네스가 trimpath 없이 돌면 GOCACHE 를 공유하지 못하고 두 벌이 된다.
- 근거(긍정): 같은 env(`GOPROXY=off GOFLAGS=-mod=readonly GOTOOLCHAIN=local GOWORK=off CGO_ENABLED=0`, 읽기 전용 모듈캐시, `--unshare-net`)에서 `go list -deps -test ./...` 가 무태그 rc 0, `-tags tossos_testseams` rc 0 이다. 즉 모듈캐시가 충분하고 읽기 전용 모듈캐시에서도 실패하지 않는다(evidence 「남은 위험」 첫 항목 해소, go1.26.5).
- 제안 수리: 하네스를 래퍼와 같은 env · `GOCACHE=$ISO/gocache` · `-trimpath` 로 돌린다. D1 에 「래퍼 밖 단계」 로 하네스 · `make sdd-sync` · `codegraph callers` 를 명시하고, 각각이 쓰는 경로를 3-6 예외로 적는다.

### P2-5 [P2] `$ISO` 전체가 래퍼 안에서 쓰기 가능하다 — 시험 대상이 자기 제약을 고칠 수 있다
- 위치: evidence 3-4 `--bind "$ISO" "$ISO"`.
- 결함: `$ISO/bin/gortex`, `run-gortex-mcp.sh`, `xdg/config/gortex/*`(allow_embedded · deny), `dl/`(체크섬 원본)이 모두 rw 다. 다음 실행의 제약과 증거를 같은 프로세스가 바꿀 수 있다.
- 제안 수리: bin · 래퍼 · config · dl 은 `--ro-bind` 하고, `tmp` · `xdg/{data,cache,run}` · `gocache` · `log` · `home` · `snap` 만 `--bind` 한다(B1 수리와 같이 한다).

### P3
1. **디스크 추정 없음.** 실측: 사본 `git archive 8d49705f9 | wc -c` = 282,613,760 B(Go 만 28.6 MB), primary `.codegraph` 266 MB, `.sdd` 28 MB. a227 worktree 는 `codegraph status` → 「Not initialized」 라서 3.4 의 sdd-sync 가 전체 init(약 250 MB, 1~2 분)을 한다. `$ISO` 10 GB 상한에는 GOCACHE(두 구성 + 시험, trimpath 여부별) · embedded 저장소 × 2 모드가 들어가는데 추정이 없다. → 2.3 에서 미리 데운 GOCACHE 크기를 재 상한을 검산하고, 모드 사이에 `$ISO/tmp` 저장소를 비운다.
2. **D5 「HEAD = base-commit」 은 불가능하다.** worktree HEAD 는 base 다음 docs 커밋이고, 3.1 뒤에는 `_harness/*.go` 도 CodeGraph 색인에 들어간다. → 「`git diff --stat base HEAD -- '*.go' ':!openspec/changes/a227-*'` = 0」 으로 바꾼다.
3. **CodeGraph JSON 처리 규칙이 없다.** 실측 모양: `{symbol, targets, ambiguous, definitions[{definition, callers[{id,name,kind,filePath,startLine,relationships,lines}], edges[{metadata{confidence,resolvedBy,refName}}]}], callers, total, limit, truncated}`. → `truncated=false` 와 `ambiguous` 를 단언하고, `relationships` 는 `calls` 만 센다. `codegraph implementations` 는 있으므로 D5 의 「있으면」 은 「있음」 으로 고친다. Gortex 쪽도 `get_call_chain` 은 다단이므로 depth 1 로 하고, 결과 limit · 잘림을 기록한다.
4. **문서 불일치.**
   - evidence 3-2(`git clone`)와 D1(`git archive`)이 다르다.
   - 3-3 파일명은 P2-1 과 같은 문제다.
   - evidence 머리의 「원문 사본: 이 파일 옆 `gortex-src/`」 가 커밋돼 있지 않다(`git ls-files` 에 evidence.md 만 있음) — [[인용된 하네스가 저장소에 없다]].
5. **3-1 압축 해제와 체크섬.**
   - `tar -t` 는 출력만 하고 판정하지 않는다. → 목록 == {gortex, LICENSE*, README*} 이고, `tar -tv` 에 심링크 · 절대경로 · `..` 가 없음을 단언한 뒤 `--no-same-owner` 로 푼다.
   - 「두 출처」 는 둘 다 GitHub 릴리스 자산 쪽이라 무결성만 보이고 진위는 못 보인다. 이를 보고서에 명시한다(사용자 선택은 그대로 둔다).
6. **3-6 보강.**
   - `gh` 가 쓸 수 있는 `~/.local/state/gh` · `~/.cache/gh` 를 점검 대상에 넣는다(지금 없음, 이번 `gh api` 호출 뒤에도 없음, `~/.config/gh/*` mtime 은 7-10 · 10-24 로 변화 없음).
   - 사본이 어떤 git 저장소 안에도 있지 않음을 단언하고 래퍼 env 에 `GIT_CEILING_DIRECTORIES=$ISO/snap` 를 넣는다. stray `$HOME/.git` 이 재발한 이력이 있다([[빈 stray .git]]). 현재는 `/home/daniel/.git` · `/tmp/.git` 둘 다 없다.
   - D1 의 사본 `git init` + 커밋은 `GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 -c core.hooksPath=/dev/null` 로 한다.
7. **하네스는 어떤 게이트에서도 돌지 않는다.**
   - `go list ./...` 는 `_` 디렉터리를 건너뛴다(133 패키지 중 `/_` 0 개, 명시 경로로는 해소됨 실측). `make lint` 의 gofmt 대상은 `./cmd ./internal ./tools/logic-map` 뿐이다(Makefile 236). → 3.1 에 `go test ./openspec/changes/a227-…/analysis/_harness/` 실행 기록을 명시한다.
   - check_analysis 의 TestIndex 는 추적된 `*_test.go` 를 전부 이름으로 색인한다(2330–2338행). 시험 이름이 겹치지 않게 `TestA227…` 접두를 쓴다.
   - 게이트 ⑤: 새 파일은 base 쪽 소스가 없어서 `flush()` 가 바로 돌아오므로(`_changed_existing_functions` 642–650행) 요구 FLM 은 0 이다. 따라서 `skip_specs` 와 「생산 diff 0」 은 정합한다.

## 3. 안 본 것
- Gortex `ShouldFallBackToEmbedded` 분류, `tools_search` 가 hide 모드에서 등록되는지(등록되면 「⊆ allowlist」 단언이 거짓 멈춤), `find_files` 의 실제 `NewTool` 위치.
- Gortex go-types 의 `includeTest` 기본값, 함수 리터럴 귀속 방식, `get_callers` 응답 모양과 limit.
- 전 저장소 `go list -deps -test -export ./...` 의 cold 시간과 GOCACHE 크기. riskcalc 하나만 돌렸고, scratch GOCACHE 는 이 리뷰 전(12-02)부터 있던 것이라 크기 측정으로 못 쓴다.
- `make sdd-sync` 가 go 를 돌려 `~/.cache/go-build` 를 쓰는지.
- `/usr/bin/time -v` 가 bwrap 아래 자손 RSS 를 제대로 잡는지.
- tossctl 소켓은 경로 이름만 봤다. 접속하거나 내용을 읽지 않았다. 운영 config · 저널 · 토큰은 읽지 않았다.
- v0.64.12 와 main 의 차이는 위에서 인용한 파일만 v0.64.12 ref 로 직접 읽었다.
