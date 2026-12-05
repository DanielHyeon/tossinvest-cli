# a227 proposal-freeze 적대 리뷰 r2 (최종, 읽기 전용)

대상: `/home/daniel/tossos-work/a227` HEAD `bc644b8f6`(리뷰 전후 worktree clean, HEAD 불변 확인).
방법: design v2 · review · freeze-r1 · evidence · proposal · tasks 읽기. D1 래퍼를 그대로 재현해(gortex 없음) go · 단언을 scratchpad 사본에서 실측. Gortex 소스는 `gh api …/contents/<path>?ref=v0.64.12` 로만 읽음(실행 · 다운로드 0). codegraph sync · index 0. 소켓은 docker `_ping` 외 질의 0. 사본 · 스크립트는 끝나고 지움.

## 1. 판정

**BLOCKER 0 · P1 1 · P2 6 · P3 7.**
r1 BLOCKER(B1)의 래퍼 구조는 실측으로 닫혔다. 다만 그것을 확인하는 D2 단언의 검출력이 모자라다(N2).
P1(N1)은 판정 칸 결과를 정하는 설정이 빠진 문제다. 2.2 설치 전에 design 을 한 번 더 고쳐야 한다(문서 수정만 필요, 재리뷰 불요 수준).

## 2. r1 15 건 닫힘 표

| r1 | 판정 | 근거 |
|---|---|---|
| B1 소켓 · PID | 닫힘(구조) | D1 래퍼 재현 실측: `find / -type s` 0, docker `_ping` → `curl: (7) Couldn't connect`, `ls /proc` 숫자 4, IP 리터럴 `http://1.1.1.1` → rc 7(밖 대조군 301 rc 0), `/run/user` 없음, `$ISO/bin` · `$ISO/etc` touch → `Read-only file system`. 단언 검출력은 N2 |
| P1-1 색인 완료 전 질의 | 부분 | embedded 는 항상 `DEGRADED:` 노트라 「degraded 면 미완료」 가 글자대로면 모든 모드를 지움(N3). 예열 명령이 Gortex 캐시 키와 다름(N4) |
| P1-2 판정 칸 · FP 범주 · 여유폭 | 부분 | 칸 하나 · 분모 제외 · ≥10 은 들어감. 판정 칸이 미설정 env 로 정해짐(N1). 정규화 · type-check 실패의 처리와 한 함수 쏠림이 열려 있음(N7 · N8) |
| P2-1 config 층 · 부분집합 | 닫힘 | preset 없음, `.gortex.yaml` deny, 같음 · ToolEffects · 거절 단언. `find_files` 는 v0.64.12 `internal/mcp/tools_find_files.go:29 mcp.NewTool("find_files"` 에 있음 |
| P2-2 하네스 type-check | 닫힘 | 래퍼 안 `go list -deps -test -export` 실측: `accountbudget [accountbudget.test]|E|0`, `accountbudget_test [accountbudget.test]|E|3`(ImportMap 3), `golang.org/x/sys/unix|E|0`(읽기 전용 모듈캐시), export 없음은 `unsafe` 뿐 |
| P2-3 표본 | 부분 | 12 함수 모두 base 에 있음(`git grep` 확인, `submit` · `IssueReduction` 은 수신자로 갈림). `execgw.ReductionIssuer` 는 없음 — N10 |
| P2-4 래퍼 밖 단계 · env | 부분 | 목록 4 개 밖의 쓰기가 있음(N9) |
| P2-5 `$ISO` 전체 rw | 부분 | bin · etc 는 ro. 도구 정책 파일 둘은 여전히 rw 위치(N5) |
| P3-1 디스크 | 닫힘 | 단계별 du · 10 GB. 실측 참고: accountbudget 폐포 하나에 GOCACHE 124 MB, trimpath 판 추가 시 242 MB |
| P3-2 HEAD = base | 안 닫힘 | v2 단언 `git diff --stat <base> HEAD -- '*.go'` 는 3.1 이 `_harness/*.go` 를 커밋하면 비지 않음(N6) |
| P3-3 JSON 처리 | 부분 | CodeGraph 규칙은 들어감. Gortex `get_call_chain` depth 1 · limit · 잘림 기록이 빠짐(N13) |
| P3-4 문서 불일치 | 부분 | design 머리말 우선 규칙은 evidence 만 덮음. proposal 이 옛 래퍼를 서술(N11) |
| P3-5 tar · 두 출처 | 부분 | 절대경로 · `..` 판정은 들어감. 링크 · 항목 유형 · `--no-same-owner` 빠짐(N12) |
| P3-6 gh · git 전역 | 닫힘 | `~/.cache/gh` 만 빠짐(N9 에 포함) |
| P3-7 하네스 게이트 밖 | 닫힘 | `harness-selftest.txt` 기록 |

## 3. 새 발견

### N1 [P1] 판정 칸은 「시험 포함」 인데 Gortex v0.64.12 go-types 는 기본으로 시험 파일을 type-check 하지 않는다
- 위치: design D7 판정 칸, D2 노출 설정 / evidence 3-4 env, D5 모드.
- 결함: 판정 칸은 구성 (A) 무태그 + `_test.go` 포함 · Gortex typecheck 모드다. 그런데 v0.64.12 는 env 가 없으면 시험 파일을 go-types 에서 뺀다. 그 결과 시험 쪽 호출자는 tree-sitter 등급으로만 나오거나 아예 안 나온다. 래퍼 env(evidence 3-4)에는 이 변수가 없다.
- 근거(v0.64.12):
  - `internal/serverstack/shared_server.go:505 goanalysis.NewProvider(goMode, goTypesIncludeTests(), logger)`
  - `:1058-1061 return os.Getenv("GORTEX_GO_TYPES_TESTS") == "1" || strings.EqualFold(…, "true")`
  - `internal/semantic/goanalysis/typecheck_cache.go:519 Tests: false`
- 시나리오: 표본 정답의 큰 몫이 시험 호출자다. r1 CodeGraph 실측으로 `ExitObserver` 61 중 시험 56, `ObserveOnce` 27 중 25 다. 「typecheck 모드」 라는 이름의 칸이 실제로는 시험 절반을 tree-sitter 로 잰다. 기준 1 · 2 의 통과 · 실패가 측정 대상(도구 능력)이 아니라 빠진 env 하나로 갈린다. 이것을 결과를 본 뒤에 고치면 사후 조정이 된다.
- 수리: 다음 둘 중 하나를 지금 고정한다.
  - 래퍼 env 에 `GORTEX_GO_TYPES_TESTS=1` 을 넣는다. smoke 에서 시험 파일 호출자 한 건이 go-types 등급으로 나오는지 단언한다.
  - 판정 칸을 「시험 제외」 로 바꾼다.

### N2 [P2] D2 소켓 단언 `find / -type s` 는 바인드한 소켓과 상속 fd 를 못 본다(양성 대조군 없음). 네트워크 단언은 DNS 실패로 공허하다
- 위치: design D2 격리 단언.
- 실측(D1 래퍼 골격, gortex 없음):
  - **파일 바인드 대조군:** `--ro-bind /var/run/docker.sock /run/docker.sock` 를 더했다.
    - `stat -c %F` → `socket /run/docker.sock`
    - `find /run -type s` → 빈 출력. `find -L /run -type s` 도 빈 출력.
    - `find /run -printf "%Y %p\n"` → `s /run/docker.sock`
    - curl `_ping` → `OK rc=0`
    - 원인 추정: 마운트 지점의 dirent d_type(tmpfs 위 일반 파일)을 GNU find 가 그대로 쓴다.
  - **상속 fd:** 래퍼 밖 python 이 docker 소켓을 열고 `pass_fds` 로 래퍼를 띄웠다. 안에서 `find=0`, `/proc/self/fd` 에 socket 1 개, `printf "GET /_ping …" >&N` → `HTTP/1.0 200 OK`.
  - **네트워크:** 래퍼에 `/etc/resolv.conf` 가 없다. 그래서 `curl https://github.com` 은 `(6) Could not resolve host` 로, 넷 네임스페이스와 무관하게 실패한다. IP 리터럴 `http://1.1.1.1` 은 안에서 `(7)`, 밖에서 `301`.
- 시나리오: 구현자가 래퍼를 고치다 소켓 파일을 하나 바인드하거나, gortex 를 띄우는 드라이버가 CLOEXEC 아닌 소켓 fd 를 들고 있으면 B1 이 다시 열린다. 그래도 smoke 는 초록이다. 지금 Bash 도구에서 띄운 래퍼의 fd 는 0 · 1 · 2 뿐이다(실측). 따라서 현재 위험은 구현 편차에 달려 있다.
- 수리: 단언을 셋으로 바꾸고, 양성 대조군 1 회(소켓 하나를 일부러 바인드하면 빨강)를 smoke.txt 에 남긴다.
  - `find / -path /proc -prune -o -printf '%Y %p\n' | grep '^s '` 0 건.
  - 래퍼 머리에서 `/proc/self/fd` 가 0 · 1 · 2 뿐인지 확인하고, 아니면 exit.
  - IP 리터럴 연결 실패.

### N3 [P2] D5 의 「degraded 면 미완료」 는 embedded 에서 항상 참이고, 「semantic 완료 표지」 는 문자열이 정해져 있지 않다
- 근거(v0.64.12):
  - `cmd/gortex/mcp.go:441 srv.SetDegradedNote(embeddedModeNote(plan))`
  - `cmd/gortex/mcp_index.go:97 const lead = "DEGRADED: no gortex daemon is reachable, so this session is served by an embedded, single-tree server. …"`. 모든 분기가 lead 로 시작한다.
  - 색인 완료 줄은 `mcp.go` 의 `[gortex] indexed %d files (%d nodes, %d edges) in %dms` 뿐이다.
  - `internal/indexer/deferred_enrich_scope.go` 에 지연 semantic 패스(`markPendingEnrichFull`)가 있다. 「indexed」 줄이 go-types 완료 뒤에 찍히는지는 안 봤다.
- 시나리오: 글자대로 읽으면 두 모드가 모두 「미완료」 가 되어 D7 이 언제나 「측정 불가」 다. 아니면 구현자가 결과를 본 뒤 degraded 의 뜻을 정하게 된다.
- 수리: 정의를 셋으로 고정한다.
  - degraded = go-types(semantic) 층 표지다. embedded `DEGRADED:` 노트는 예상 표지로 기록만 한다.
  - semantic 완료 · 시한 초과 표지 문자열을 v0.64.12 소스에서 인용해 design 에 고정한다.
  - 표지가 없으면 「미완료」 다.

### N4 [P3] GOCACHE 예열 명령이 Gortex 가 쓰는 캐시 키와 다르다
- 근거: v0.64.12 `typecheck_cache.go:524 BuildFlags: append(…, "-trimpath")`, `:519 Tests: false`.
- 실측: 래퍼 안 같은 패키지에서 다음 순서로 돌렸다.
  - 무플래그 재실행 0.08 s, GOCACHE 123,912 KB(변화 없음).
  - `-trimpath -buildvcs=false` 판 → 5.53 s, GOCACHE 241,852 KB.
- 영향: D5 예열 `go list -deps -test -export ./...` 는 Gortex 의 cold 시간을 줄이지 못하고 GOCACHE 만 두 배로 만든다. 시한 1800 s 가 있어 결과를 왜곡할 위험은 낮다.
- 수리: 예열을 `go list -trimpath -deps -export ./...` 로 바꾼다. N1 에서 시험을 켜면 `-test` 를 붙인다.

### N5 [P2] r1 P2-5 잔여 — 도구 정책 파일 둘이 쓰기 가능한 위치에 있다
- 결함:
  - 쓰기 도구 `deny` 가 있는 `.gortex.yaml` 은 측정 사본 루트 `snap/` 에 있다. `snap/` 은 rw 다.
  - `allow_embedded` 가 있는 `config.yaml` 은 `$XDG_CONFIG_HOME/gortex/config.yaml` 에 있다. D1 은 「`etc/`(config) ro」 와 「`xdg/` rw」 를 함께 적었지만, XDG_CONFIG_HOME 을 어디로 둘지는 정하지 않았다(evidence 3-4 는 `$ISO/xdg/config`).
- 시나리오: typecheck 모드 실행이 `.gortex.yaml` 을 바꾸면 callgraph 모드 실행이 넓어진 정책으로 뜬다. r1 P2-5 의 「다음 실행의 제약을 같은 프로세스가 바꾼다」 와 같은 구조다.
- ro 가능성: v0.64.12 `runMCP` 는 `ActiveProject` 를 메모리에만 둔다(`mcp.go:443-451`). 디스크 쓰기는 `--track` 일 때 `AddRepo` 뿐이다. 따라서 두 파일을 ro 로 둬도 동작이 막히지 않는 것으로 보인다(실행 미확인).
- 수리: `--ro-bind $ISO/etc/gortex.yaml $SNAP/.gortex.yaml` 과 `--ro-bind $ISO/etc/config.yaml $ISO/xdg/config/gortex/config.yaml` 를 쓴다. D2 단언에 두 파일 쓰기 실패와 모드 사이 sha 동일을 더한다.

### N6 [P3] D5 CodeGraph 일치 단언이 결정적으로 실패한다(r1 P3-2 의 제외 pathspec 이 빠짐)
- `'*.go'` pathspec 은 `openspec/changes/a227-…/analysis/_harness/*.go` 와도 맞는다. tasks 순서는 3.1(하네스 커밋) → 3.4(CodeGraph)다.
- 하네스 고정물에 표본과 같은 함수 이름이 있으면 CodeGraph `ambiguous` · 거짓 호출자가 생긴다.
- 수리: `git diff --stat <base> HEAD -- '*.go' ':!openspec/changes/a227-gortex-isolated-trial/**'` 로 바꾼다. CodeGraph 응답 정의 경로에 `openspec/` 이 0 개인지 단언한다.

### N7 [P2] D7 기준이 한 함수에 쏠리고, 정규화 실패의 처리가 정해지지 않았다
- 기준 2 「놓친 엣지 ≥ 10(40 함수 합)」 은 `Context.ExitObserver` 하나의 시험 호출자로 채워질 수 있다(r1 실측 시험 56). 「누락 후보」 슬롯의 가치를 생성자 하나의 시험 호출자가 대신 증명하게 된다.
- 기준 1 「미시 재현율」 이 D6 의 두 값(전체 · 최대 함수 제외) 중 어느 것인지 적혀 있지 않다.
- 도구 출력 중 정규화에 실패한 것이 정밀도 분모에서 FP 인지 제외인지 없다. CodeGraph 출력의 정규화 실패가 「CodeGraph 가 놓침」 으로 세지면 기준 2 가 Gortex 쪽으로 부풀어 오른다.
- 수리: 기준 2 는 최대 함수를 뺀 합 ≥ 10(또는 서로 다른 함수 ≥ k)으로 둔다. 기준 1 은 「최대 함수 제외 미시」 로 명시한다. 정규화 실패는 두 도구 모두 분모 · 놓침에서 빼고, 건수가 기준(예 정답의 5 %)을 넘으면 「측정 불가」 로 둔다.

### N8 [P2] D3 「type-check 실패 패키지 엣지는 정답에서 뺀다」 가 한쪽만 빼서 정밀도를 깎는다
- 정답에서만 빼고 도구 출력에서는 빼지 않는다(D7 분모 제외 목록에 없음). 그래서 그 패키지에서 도구가 맞게 찾은 호출자가 FP 로 세진다.
- 하네스에서 가장 새로운 코드는 시험 변형 · x_test 처리다. 그 부분이 실패하면 시험 호출자 묶음이 통째로 정답에서 빠지고, 도구 쪽에는 FP 로 남는다.
- 상한이 없어서, 결함 많은 하네스도 「모르는 것을 정답으로 세지 않음」 으로 통과한다.
- 수리: 실패 패키지에 속한 엣지는 정답과 두 도구 출력에서 모두 빼서 대칭으로 만든다. 표본 함수의 패키지나 그 호출자 패키지가 하나라도 실패하면 「측정 불가」 로 사전 등록한다.

### N9 [P2] 허용 쓰기 목록 · 멈춤 조건 「목록 밖 쓰기」 는 지금의 사후 점검으로 판정할 수 없다
- **래퍼 밖 단계 누락.** D1 은 「이것뿐」 이라고 하지만 아래가 빠져 있다.
  - `git archive | tar -x` → `$ISO/snap`
  - `install` → `$ISO/bin`(래퍼 안에서는 ro 라 밖에서 해야 함)
  - config · 래퍼 → `$ISO/etc`
  - 사본 `git init`
  - `make sdd-sync` 가 쓰는 `.sdd/index-state.json`(`tools/sdd/check_index_freshness.py:60`)
  - `~/.cache/gh`
  - 호스트 go 텔레메트리. 실측: 호스트 `go version` 한 번 뒤 `~/.config/go/telemetry/local/go@go1.26.5-…-2026-12-05.v1.count` mtime 이 11:32:19 로 갱신됐다. `go telemetry` → `local`.
- **점검 방식.** 사후 점검(evidence 3-6 + 2 항목)은 지정한 파일 몇 개만 보는 열거형이다. 목록 밖 쓰기를 찾는 쓸기가 없다. `~/.cache/go-build` 크기는 병행 세션이 계속 바꾸므로 거짓 멈춤 · 거짓 통과를 모두 낸다.
- **래퍼 안.** 목록 밖 경로 쓰기는 루트 tmpfs 로 조용히 성공하고 종료 때 사라진다. 실측: `HOME write ok`, `/ write ok`, `$ISO/dl mkdir ok (tmpfs)`, 호스트에는 흔적 0. 호스트는 안전하지만 「쓰려 했다」 는 사실이 기록되지 않는다.
  - `HOME=$ISO/home` 은 env 에 있지만 바인드 목록에 없다(evidence 3-0 은 만든다).
- 수리:
  - 래퍼 밖 단계마다 허용 경로를 다 적는다. 호스트 go 는 `XDG_CONFIG_HOME=$ISO/xdg-host` 로 텔레메트리를 `$ISO` 로 돌린다.
  - 사전 stamp + `find ~ /tmp -xdev -newer stamp` 를 허용 정규식으로 거른 결과 0 을 판정으로 쓴다(병행 세션 경로는 사전에 예외로 적는다).
  - 래퍼 끝에 `--remount-ro /` 를 둔다. 실측: 목록 밖 쓰기 → `Read-only file system` 으로 보이고, 바인드한 경로와 `--tmpfs /tmp` 는 그대로 쓰인다.
  - `home/` 은 바인드하거나 env 에서 뺀다.

### N10 [P3] D4 표본 정의 잔여
- `execgw.ReductionIssuer` 는 없다. 실재하는 것은 `engine.ReductionIssuer`(`internal/app/engine/exitloop.go:135`)다. 「(있으면)」 때문에 조용히 빠지고 인터페이스 표본이 4 개가 된다.
- 시드 값이 design 에 없다. smoke(2.4)가 3.2 보다 먼저 돌므로 결과를 본 뒤 시드를 고를 여지가 있다.
- 모집단 「비시험 FuncDecl」 에 태그 파일이 들어 있다(engine 12 · execgw 2 · journal 3 파일, `//go:build`). 거기서 뽑힌 함수는 판정 칸에서 「구성 밖」 이 된다.
- 수리: 이름을 `engine.ReductionIssuer` 로 고친다. 시드 값을 지금 적는다. 모집단은 구성 (A) 파일로 둔다.

### N11 [P3] proposal What Changes 가 옛 래퍼를 서술한다
- proposal 에 「루트를 읽기 전용으로 두며」 가 남아 있고, evidence 3-6 끝의 「bwrap 아래에서는 원리상 불가능」 이 그대로다. design 우선 규칙은 evidence 만 덮는다.
- 수리: proposal 한 줄을 「필요 경로만 바인드(D1)」 로 고친다.

### N12 [P3] tar 판정 잔여
- 「기대 항목만 · 절대경로 · `..` 0」 은 들어갔다. 심링크 · 하드링크 · 장치 항목 판정(`tar -tvzf` 의 첫 글자가 `-` 뿐인지)과 `--no-same-owner` 가 빠졌다.
- 심링크 `gortex` 가 오면 `install` 은 링크 대상의 내용을 `$ISO/bin` 으로 복사한다.

### N13 [P3] 비용 · 질의 기록 잔여
- `/usr/bin/time -v` 를 래퍼 **밖**에서 쓰면 bwrap 의 RSS 만 잡힌다. 실측: 400 MB 할당 python 이 밖에서는 `Maximum resident set size (kbytes): 1836`, 안에서는 `419564` 였다. D6 「먼저 확인」 은 이 실측으로 끝났으니 「래퍼 안에서 time」 으로 고정한다. ru_maxrss 는 합이 아니라 가장 큰 단일 프로세스 값이라는 점도 적는다.
- Gortex `get_call_chain` 의 depth 1 · limit · 잘림 기록이 D5 에 없다(r1 P3-3 잔여).

## 4. 안 본 것
- gortex 바이너리의 동적 의존(.so · `/etc` 추가 필요분)은 안 봤다. go · curl · python3 은 D1 의 `/etc` 4 개 파일(passwd · group · nsswitch.conf · ld.so.cache)로 돌았다.
- v0.64.12 의 semantic 완료 · 시한 초과 로그 문자열, 지연 enrich 가 embedded `Index` 안에서 동기인지는 안 봤다(N3).
- hide 모드에서 `tools_search` 가 노출되는지(되면 「같음」 단언이 거짓 멈춤), `gortex query` CLI 가 데몬을 요구하는지는 안 봤다.
- 저장소 전체 `go list -deps -test -export ./...` 의 시간 · GOCACHE 크기는 안 쟀다. accountbudget 폐포만 쟀다(무 trimpath 124 MB, + trimpath 242 MB).
- `make sdd-sync`(codegraph init)가 `~/.codegraph/` 에 쓰는지는 실행하지 않아 모른다.
- 표본 12 함수의 호출자 수는 다시 세지 않았다(r1 수치 인용).
- 운영 config · 저널 · 토큰은 읽지 않았다. docker 소켓은 `_ping` 2 회(양성 대조군 · 상속 fd)만 보냈다.
