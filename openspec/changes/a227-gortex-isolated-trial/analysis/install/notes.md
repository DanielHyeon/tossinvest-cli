# a227 설치 · 측정 실행 기록 — design 과 다르게 된 점, 첫 실행에서 찾은 것, 쓸기 귀속

이 디렉터리의 `etc/` 는 `$ISO=/home/daniel/a227-gortex/etc/` 사본이다. 저장소 밖 절대경로를 그대로 두었고, 고치지 않았다.

| 파일 | 하는 일 |
|---|---|
| `sandbox.sh` | 래퍼 |
| `assert-isolation.sh` · `assert-tools.py` | 격리 단언 · 도구 단언 |
| `mcpdrive.py` | MCP stdio 드라이버 |
| `diskguard.sh` | 디스크 상한 감시 |
| `state.sh` · `sweep.sh` | 사전 · 사후 스냅숏, V6 쓸기 |
| `gortex.yaml` · `config.yaml` | 래퍼가 읽기 전용으로 덮는 정책 파일 |
| `write-effect-tools.txt` | v0.64.12 `internal/daemon/mutating.go` ToolEffects 키 71 개 |

## design 과 다르게 한 것(Manager 확인 필요)

1. **도구 노출 preset.**
   - 첫 세션은 config 기본 preset `core` 가 GORTEX_TOOLS 허용 14 개와 합쳐져 도구 30 개가 노출됐다(`log/ctl-smoke1-core-preset-diskguard/`).
   - 그 30 개와 쓰기 효과 도구 71 개의 교집합은 0 이라 멈춤 조건(쓰기 도구 노출)은 아니었다.
   - `.gortex.yaml` 에 `mcp.tools.preset: ""` 를 두어 정확히 14 개로 맞췄다. 최종 두 세션 모두 14 개, 교집합 0 이다.
2. **데이터 파일 제외.**
   - 첫 세션에서 embedded 저장소가 openspec 의 json · md 등을 색인해 `$ISO` 가 9,924,874,660 B 까지 커졌다.
   - 디스크 감시가 9.8e9 문턱에서 gortex 를 죽였다. 10 GB 상한은 넘지 않았다(`log/diskguard.log`).
   - `.gortex.yaml` `exclude` 에 `*.json *.jsonl *.md *.mdx *.txt *.log *.gz *.tsv *.before *.after *.rc *.out *.diff *.patch *.meta *.svg *.png` 를 넣었다. 그 뒤 세션 최대 `$ISO` 는 5,650,673,093 B · 5,705,673,408 B 다.
   - Go 파일은 빼지 않았다(색인 3,644 파일 중 Go 노드 232,001).
   - 고아가 된 첫 세션 저장소와 호스트 측 `gocache-host` 는 지우고 다시 만들었다.
3. **인터페이스 이름.**
   - design 의 `execgw.ReductionIssuer` 는 없다. r2 N10 처분대로 `internal/app/engine/exitloop.go:135` 의 `engine.ReductionIssuer` 로 읽었다.
   - 상위 3 셋째 자리는 구현 20 개 동점 4 개였다. 키 사전순으로 `engine.ExitAlerter` 를 골랐다(`measure/plan.md`).
4. **디스크 감시 종료 조건.** 1 판은 `pgrep` 으로 끝을 판정했다. 2 판은 드라이버 timeline 의 `exit rc` 로 끝을 판정한다(`guard end ctl=…ctl-callgraph max=5705673408`).
   - **정정(gstack v3 P3-6):** 옛 기록 「1 판이 12:14:56 에 gortex 가 살아 있는데도 끝났다」 는 원문과 어긋난다. 판정 칸 세션 `log/ctl-smoke/timeline.txt` 는 `356.007 exit rc=0`(시작 12:08:59 + 356 s ≈ 12:14:55, 파일 mtime 12:14:55.93)이고, `diskguard.log` 의 1 판 종료 줄은 `12:14:56 guard end max=5650673093` 이다. 곧 1 판 감시는 세션 끝까지 덮었다.
   - 1 판 스크립트는 커밋되지 않았고 `$ISO/etc` 에도 없다(2 판으로 덮어씀). 판정 칸 세션을 지킨 것은 이 없는 1 판이다.
   - 커밋한 2 판 사본에는 `du` 실패 시 기록하고 gortex 를 끊는 줄을 더했다(사본에서만 — 다시 돌리지 않음).
5. **fd 단언.**
   - 래퍼 머리 검사는 자식 sh 가 부모의 `/proc/$PPID/fd` 를 나열한다. 목록이 정확히 `0 1 2` 이고, 0~2 가 소켓이 아니어야 한다.
   - 1 판은 명령 치환이 만든 fd 3 과 dash 가 저장한 fd 10 을 오탐했다.
   - Claude Bash 도구가 파이프라인 stdin 으로 소켓을 주므로, 래퍼는 `</dev/null` 로 부른다. 양성 대조 B · C 가 rc 97 로 막히는 것을 보였다.
6. **소켓 단언.**
   - design 문자 그대로의 `find / -xdev` 는 바인드된 docker 소켓을 못 봤다(양성 대조 A: xdev 0 · 전체 1).
   - `/proc` 만 뺀 전체 탐색을 같이 두고 둘 다 기록한다.
7. **tar 판정.** 첫 판정 FAIL 은 판정 스크립트 결함이었다(로캘 sort 순서). `LC_ALL=C` 로 다시 재어 PASS 다. 항목은 둘 다 같다(`smoke.txt` verify).
8. **CLI 질의 불가.** `gortex query` 는 daemon 이 필요하다(`query.go requireDaemonTool`). daemon 은 금지라 MCP 로 질의했다(D5 가 허용한 대안).
9. **`make sdd-infra`.**
   - `.sdd/.venv` 가 없어서 rc 2 가 아니었다. 그래서 대상 전체를 `UV_OFFLINE=1` 로 돌렸다. uv 캐시만으로 성공했다(`parse==1.18.0`, `typedb-driver==3.11.5`, 네트워크 없이).
10. **CodeGraph 업데이트 확인 끔.**
    - `CODEGRAPH_NO_UPDATE_CHECK=1 DO_NOT_TRACK=1` 로 돌렸다.
    - `~/.codegraph` 는 사전 · 사후 목록이 같다(`post.txt` state diff 에 변화 없음, s4 쓸기에도 없음).
11. **V6 쓸기 시점(구현 리뷰 r1 F3).** design V6(`design.md:102`)은 단계별 쓸기를 뜻했지만, 쓸기 셋은 측정이 끝난 뒤 한꺼번에 돌았다(`/home/daniel/a227-gortex/post/` 의 `sweep-s1.txt` 12:33:24 · `sweep-s4.txt` 12:33:33, 마지막 stamp `s4-codegraph` 12:24:58, metrics 산출 `final/` 12:29:56). s1 쓸기는 stamp 이후 전 구간을 덮으므로 귀속은 그대로이지만, 멈춤 조건이 측정 **전에** 걸릴 수는 없었다.
12. **v4(CGC) 쓸기 시점(구현 리뷰 v4-r1 P3-7).** v4 쓸기도 실행 뒤에만 돌았다. 1 차는 index1 뒤 15:38, 2 차는 index2 뒤 16:48 이다(`install/cgc-post.txt`). W7 은 래퍼 구조 단언(smoke)을 1 차 증거로 두므로 설계 결함은 아니지만, 쓸기로 멈춤 조건이 색인 도중에 걸릴 수는 없었다.

## V6 쓸기 — UNLISTED 귀속(`post.txt`)

**a227 이 만든 것.** 멈춤 조건 문자 그대로 해당한다. 되돌렸다.

| 경로 | birth | 원인 | 되돌림 |
|---|---|---|---|
| `~/.cache/uv/interpreter-v4/6d2168f0dfb77620/{6e28b12a…,4efd7d75…,8b3cae24…,c046fd27…,47cf4dda…}.msgpack` 5 개 | 12:24:59 ~ 12:25:02 | `make sdd-infra` 의 uv 인터프리터 정보 캐시 | 지움(sha256 기록) |
| `/home/daniel/tossos-work/a227/tools/sdd/__pycache__/check_index_freshness.cpython-312.pyc` | 12:25:06 | `make sdd-sync` 의 python 바이트코드. git ignored | 지움 |

- 되돌릴 수 없는 것: 위 부모 디렉터리들(`~/.cache/uv`, `…/6d2168f0dfb77620`, `tools/sdd`, worktree 루트)의 mtime.
- 두 명령은 Manager 지시 단계(3.4)다. design V6 허용 목록에 uv 캐시 · worktree `tools/**/__pycache__` 가 없어서 생긴 것이다. Gortex(래퍼 안)에서 난 쓰기는 아니다.

**a227 이 아닌 것.** 근거는 시각 · 경로 · 프로세스다.

- `~/.cache/go-build/**` 23,873:
  - 병행 a226 세션이 냈다. `go test -timeout 30m ./...` 가 PID 1929885 로 12:18:26 에 시작했고, cwd 는 `/home/daniel/tossos-work/a226` 다.
  - 같은 때 `~/.cache/go-build` 크기가 59,556,686,607 B 에서 1,297,645,297 B 로 줄었다. 256 하위 디렉터리 mtime 이 전부 12:19 ~ 12:25 다. `trim.txt` 는 2026-12-04 17:16 그대로다.
  - 누가 비웠는지는 **미확인**이다(a227 의 호스트 go 명령은 전부 `GOCACHE=$ISO/gocache-host` 로 돌았다).
  - df 사용률이 93% 에서 64% 로 바뀐 것도 이것이다.
- `/home/daniel/tossos-work/a226/**` 138: 병행 a226 worktree 다.
- `/tmp/srcimporter*_cgo_*.o` 74(11:50 · 11:53 · 11:54 · 12:19):
  - `go/importer` source 모드가 만든 것이다(저장소 `internal/strategyhandoff/mint_census_test.go` 가 그 모드를 씀).
  - a227 하네스는 `importer.ForCompiler(fset, "gc", …)`(export data)만 쓰고, 호스트 go 명령은 `TMPDIR=$ISO/tmp-host` 로 돌았다.
  - 12:19 묶음은 a226 `go test` 와 시각이 같다. 11:5x 묶음의 주체는 **미확인**이다.
- `/tmp/a210-engine-home-*`(12:19): a226 `go test` 의 시험 HOME 이다.
- `~/.cache/uv/simple-v21/pypi/*` · `…/92ad83f1….msgpack` · `environments-v2` · `archive-v0`(12:01 ~ 12:16): a226 쪽 시각이다(a226 디렉터리 mtime 12:16:19 와 같음).
- 그 밖:
  - 데스크톱 · 하네스: RustDesk, Chrome scoped dir, `.npm/_logs`(11:59), systemd 타이머 stamp, `/tmp/.s.PGSQL.5432*`(11:56), `~/.claude/{cache,ponytail-*}`(Claude 하네스 · SessionStart 훅).
  - a227 은 npm · postgres 를 돌리지 않았다.

**쓸기 뒤에 a227 이 쓴 것(되돌리지 못함).**

- 12:36 쯤 하네스 커밋 전 점검에서 `go vet ./openspec/changes/a227-gortex-isolated-trial/analysis/_harness/` 를 `GOCACHE` 지정 없이 한 번 돌렸다. 그래서 `~/.cache/go-build` 에 썼다.
- 같은 때 병행 a226 `go test`(PID 1929885)가 같은 캐시에 쓰고 있었다. a227 항목만 골라낼 수 없어 지우지 않았다.
- 하네스는 표준 라이브러리만 import 한다. 모듈 다운로드는 없다.

## Gortex 응답에 붙는 「Session note」

`get_callers` · `get_call_chain` 응답 JSON 뒤에 에이전트를 향한 지시문이 붙는다. 예: 「answer NOW with your current best candidate …」. 하네스는 `raw_decode` 로 첫 JSON 만 읽고 뒤 글은 버린다. 이 글은 신뢰하지 않는 데이터로 다뤘다.
