# a227 Design (v4 — v3 freeze r1 · r2 처분 + CGC 기준선 확장)

근거: `analysis/evidence.md`(1단계, 설치 0) · `analysis/review/freeze-r1.md`. 사용자 승인 「1번 승인 Gortex」(2026-12-05).
**design 이 evidence 의 「3단계 격리 설치 절차 초안」 보다 우선한다.** 초안과 다르면 이 문서를 따른다(초안의 3-2 clone · 3-3 config · 3-4 래퍼는 아래로 대체됨).

## 결정

- **D1 격리 — 필요한 경로만 연다(r1 B1).** `--ro-bind / /` 는 쓰지 않는다. Manager 실측(2026-12-05): 그 래퍼 안에서 docker 소켓 `_ping` 이 `OK rc=0` 이었고 호스트 PID 693 이 보였다. 아래 래퍼에서는 소켓이 없고 PID 는 4 였다.
  - **래퍼 골격:** `bwrap --unshare-all --new-session --die-with-parent --proc /proc --dev /dev --tmpfs /tmp --tmpfs /run`.
  - **읽기 전용으로 여는 것:** `/usr` 와 `/bin` · `/lib` · `/lib64` 심링크, `/usr/local/go`, `/etc` 중 go · 동적 링커에 필요한 최소(`/etc/passwd` · `/etc/group` · `/etc/nsswitch.conf` · `/etc/ld.so.cache` 등 — 실측해 목록을 기록), 모듈캐시 `/home/daniel/go/pkg/mod`.
  - **`$ISO` 안의 읽기 전용(r1 P2-5):** `bin/`(gortex 바이너리) · `etc/`(config · 래퍼 · 체크섬 원본).
  - **`$ISO` 안의 쓰기 가능:** `xdg/` · `tmp/` · `gocache/` · `log/` · `snap/`(측정 사본).
  - **그 밖:** `$HOME` 과 다른 모든 경로는 보이지 않는다. 환경은 `env -i` 로 비우고 evidence 3-4 의 변수를 넣는다(경로만 위 구조로 고침).
  - **측정 사본:** `git -C <a227 worktree> archive <base-commit> | tar -x -C $ISO/snap/TossOS` 로 만든다(283 MB, `.git` 7 GB 회피). Gortex 가 git 을 요구하면 사본 안에서 `GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 GIT_CEILING_DIRECTORIES=$ISO/snap git -c core.hooksPath=/dev/null init` 하고 커밋 1개를 만든다(r1 P3-6).
  - **래퍼 밖에서 도는 단계(r1 P2-4)는 이것뿐이다.** 각 단계의 환경과 허용 쓰기 위치를 함께 적는다.
    1. `gh release download`: `$ISO/dl` 과 gh 상태(`~/.config/gh` · `~/.local/state/gh`, 사전 · 사후 비교 대상)에 쓴다.
    2. 체크섬 · `tar`: `$ISO/dl` 에 쓴다.
    3. 정답 하네스(D3): `GOCACHE=$ISO/gocache-host GOFLAGS=-mod=readonly GOPROXY=off GOTOOLCHAIN=local` 로 돌린다.
    4. CodeGraph 질의(D5): 읽기만 한다. a227 worktree 의 `.codegraph/` 는 `make sdd-sync` 가 쓴다(저장소 표준 도구, 허용).
  - **사전 · 사후 점검:** evidence 3-6 에 `~/.local/state/gh` 와 `~/.cache/go-build` 크기를 더한다.
  - **멈춤 조건:** 허용 목록 밖 쓰기, `$ISO` 10 GB 초과, 래퍼 안 네트워크 · 소켓 · 호스트 PID 접근 성공, 쓰기 도구 노출. 하나라도 걸리면 되돌리고 멈춘 뒤 Manager 에 보고한다.
- **D2 도구 노출과 연기 시험(r1 P2-1).**
  - **노출 설정:** `preset` 은 쓰지 않는다. env allowlist(evidence 3-4 의 14 개, v0.64.12 에 실재함 — r1 확인)와 `GORTEX_TOOLS_MODE=hide` 를 쓴다. 쓰기 도구 `deny` 는 v0.64.12 가 실제로 읽는 파일(`.gortex.yaml`, 측정 사본 루트)에 둔다. `config.yaml` 에는 `allow_embedded` 만 둔다.
  - **격리 단언(래퍼 안):**
    - 네트워크 연결이 실패한다.
    - `find / -type s` 로 찾은 연결 가능한 소켓이 0 이다(자기 것 제외).
    - docker 소켓 `_ping` 이 실패한다.
    - `/proc` 의 PID 가 10 이하다.
    - `$ISO/bin` · `$ISO/etc` 에 쓰기가 실패한다.
  - **도구 단언(JSON-RPC `initialize` → `tools/list`):**
    - 노출 집합이 **기대 집합과 같다**(부분집합이 아님 — 빈 집합 통과 금지).
    - 노출 집합 ∩ v0.64.12 `daemon.ToolEffects` 의 쓰기 효과 도구 = ∅.
    - 숨긴 쓰기 도구 하나를 이름으로 부르면 거절된다.
    - `get_callers` 한 번이 응답한다.
- **D3 정답 세트(r1 P2-2).** 표준 라이브러리만 쓰는 Go 하네스(`analysis/_harness/`, `golang.org/x/tools` 금지 — 규칙 17)를 만든다.
  - **type-check:** `go list -deps -test -export -json` 의 export data 와 패키지별 `ImportMap` 으로 `go/importer` 를 채운다. 시험 변형 패키지(`p [p.test]`, `export_test.go`)와 외부 시험 패키지(`p_test`)도 type-check 한다. 실패한 패키지는 수와 이름을 보고하고 그 패키지의 엣지는 정답에서 뺀다(모르는 것을 정답으로 세지 않음).
  - **호출자(F):** 저장소 안 함수 G 의 본문(함수 리터럴은 G 로 귀속)에 있는 호출식의 정적 피호출자가 F 이면 G 를 F 의 호출자로 센다.
    - 정적 피호출자는 `types.Info.Uses` 로 푼 `*types.Func` 이다. 제네릭은 `Origin()` 으로 정규화한다.
    - 패키지 수준 초기화식의 호출은 `<pkg>.init` 의사 호출자로 센다.
    - 메서드 값 · 함수 값 참조는 「참조」 범주로 따로 센다.
  - **피호출자(F):** F 본문의 정적 피호출자 중 저장소 안 함수만 센다.
  - **동적 디스패치:** 인터페이스 메서드 호출은 「동적」 범주다. 구현 집합은 `types.Implements` 로 구한다. 인터페이스 I → 구현 타입 엣지 정답도 같은 방법이다.
  - **구성:** (A) 무태그 + `_test.go` 포함, (B) `-tags tossos_testseams` + `_test.go` 포함. 시험 파일을 뺀 수치도 함께 낸다. 그 밖의 빌드 태그 파일은 「구성 밖」 으로 수를 기록한다.
  - **자기 시험:** 하네스 자기 시험은 `TestA227` 접두다. 작은 고정물로 범주마다 1건 이상을 다룬다(정적 · 함수 리터럴 귀속 · 제네릭 · 외부 시험 패키지 · init · 메서드 값 · 인터페이스). `_` 디렉터리라 어떤 게이트에서도 돌지 않으므로 실행 명령 · 결과 원문을 `analysis/measure/harness-selftest.txt` 에 남긴다(r1 P3-7).
- **D4 표본(r1 P2-3).** 표본 목록 · 시드 · 선정 스크립트는 커밋한다.
  - (가) Manager 지정 12 함수(모두 base `8d49705f9` 에 있음 — Manager `rg -F` 확인):
    - `engine.(*ExitObserver).ObserveOnce` · `submit` · `applyFloor` · `endExitOrderCycle` · `runExternalBuyStage` · `capAtSellable` · `recordGivebackMarks` · `noteExitOrder` · `writeExitOrder`
    - `execgw.(*Issuer).IssueReduction`(구체 타입 메서드 — 인터페이스 `engine.ReductionIssuer` 경유 호출은 「동적」 범주)
    - `journal.(*Journal).recordExitJudgementTx`
    - `engine.(*Context).ExitObserver`
  - (나) 고정 시드 무작위 28 함수: High-risk 패키지 `internal/app/engine` · `internal/execgw` · `internal/journal` · `internal/exitpolicy` · `internal/riskcalc` · `internal/protection` · `internal/reconcile` · `internal/auth` 의 비시험 FuncDecl 전체에서 뽑는다. **호출자 수로 거르지 않는다.** 정적 호출자 0 인 함수(동적으로만 불림 · 죽은 함수)도 표본에 남겨, 그 함수에 대해 도구가 낸 호출자를 「동적 · 참조로 설명됨」 과 「설명 안 됨(FP)」 으로 가른다.
  - 인터페이스 5개: `execgw.OrderPager`, `execgw.ReductionIssuer`(있으면), 정답에서 구현 수가 많은 순 3개.
- **D5 질의(r1 P1-1 · P3-2 · P3-3).**
  - **Gortex:** 색인이 **끝난 뒤에만** 질의한다.
    - 완료 증거는 stderr 의 `[gortex] indexed N files` 와 semantic(go-types) 완료 표지다. 둘 다 원문으로 기록한다.
    - GOCACHE 를 미리 데우고(래퍼 안 `go list -deps -test -export ./...`), `semantic.timeout_seconds` 를 넉넉히(예: 1800) 둔다.
    - 엣지마다 Gortex 가 주는 출처 등급(go-types · tree-sitter 등)을 기록한다. 완료 표지가 없거나 degraded 이면 그 모드의 수치는 「미완료」 로 표시하고 판정에 쓰지 않는다.
    - 질의는 CLI `gortex query callers|calls|implementations --format json` 이 되면 그것을, 아니면 MCP `get_callers` · `get_call_chain` · `find_implementations` 를 쓴다.
    - 모드는 typecheck(기본)과 `--semantic-mode callgraph` 둘을 따로 색인한다.
  - **CodeGraph 1.6.7:** a227 worktree 의 자체 색인을 쓴다(`make sdd-sync` 로 init — 지금은 「Not initialized」).
    - 일치 조건은 「HEAD 의 Go 파일이 base 대비 diff 0」 이다. `git diff --stat <base> HEAD -- '*.go'` 빈 출력으로 단언한다.
    - 질의는 `codegraph callers|callees|implementations --json --limit 1000 -p <a227 worktree>` 이다. 응답의 `truncated` · `ambiguous` 를 단언하고(잘렸거나 모호하면 `-f` 로 좁혀 다시 묻고 기록), `relationships` 가 calls 인 것만 센다.
  - **이름 정규화:** 패키지 경로 · 수신자 · 함수 리터럴 귀속 규칙은 하네스 코드에 둔다. 정규화 실패 건수를 보고하고, 이름이 같아 생기는 모호성은 파일 · 줄로 가른다.
- **D6 지표.**
  - 도구 × 관계 × 구성 × 모드마다 미시 · 거시 재현율 · 정밀도를 낸다. 함수별 원문 표는 `analysis/measure/` 에 둔다. 미시 재현율은 최대 호출자 함수(예: `Context.ExitObserver`)를 뺀 값도 함께 낸다.
  - 범주: 정적 · 동적 · 참조 · `<pkg>.init` · 시험 파일 · 구성 밖 · 정규화 실패 · 기타. FP · FN 은 범주별로 세고 범주마다 3건씩 손으로 확인한다.
  - 비용: 색인 벽시계 · 최대 RSS(`/usr/bin/time -v`, bwrap 아래에서 잡히는지 먼저 확인) · 디스크.
  - 수치마다 판(Gortex v0.64.12 · CodeGraph 1.6.7 · go1.26.5)과 사본 SHA 를 적는다.
  - 디스크 예산(r1 P3-1): 사본 283 MB · CodeGraph 약 270 MB · Gortex 두 모드 · GOCACHE 두 벌. 단계마다 `du` 로 재고 `$ISO` 10 GB 상한을 지킨다.
- **D7 판정 기준(사전 등록 — 결과를 보기 전에 고정, r1 P1-2).**
  - **판정 칸은 하나다:** 구성 (A) 무태그 + 시험 포함, Gortex typecheck(기본) 모드, 관계는 호출자. 나머지 칸은 참고로만 보고한다.
  - **판정 칸의 셈:**
    - 정답 = 정적 호출자.
    - 정밀도 분모에서 뺀다(따로 보고): 동적 디스패치 · 참조 · 구성 밖 파일로 설명되는 도구 출력.
    - 재현율은 정적 정답 엣지 기준이다.
  - Gortex 가 「후보 생성 슬롯」 에 쓸 만하다는 것은 아래 넷을 모두 만족할 때다.
    1. 판정 칸 호출자 미시 재현율이 CodeGraph 1.6.7 이상이다.
    2. CodeGraph 가 놓치고 Gortex 가 찾은 정적 정답 호출자 엣지가 **10 개 이상**이다(표본 40 함수 전체 합).
    3. 판정 칸 정밀도가 0.9 이상이다.
    4. D2 격리 · 도구 단언과 D1 사후 점검을 모두 통과한다.
  - 넷 다 만족하면 「채택 change 를 열 가치 있음」, 아니면 「가치 낮음」 으로 보고하고, 최종 결정은 사용자가 한다. 「미완료」 모드는 판정 칸에 쓸 수 없다. 판정 칸이 미완료면 판정은 「측정 불가」 다.

## 위험

- 하네스 정규화 결함이 측정에 섞일 수 있다. 정규화 실패 수 · 범주별 손 확인 · 자기 시험으로 대응한다. 표본 40 은 작아서 수치의 불확실성이 크다.
- 체크섬 「두 출처」(checksums.txt · GitHub API 다이제스트)는 둘 다 GitHub 이다. 전송 무결성만 보이고 진위(서명)는 못 보인다(r1 P3-5). 보고서에 「서명 검증 안 함」 과 함께 적는다. `tar -t` 목록은 판정한다: 기대 항목만 있어야 하고, 절대경로 · `..` 이 0 이어야 한다.
- v0.64.12 의 embedded operator 자세 가드 누락은 D1 래퍼(사본 · `$ISO` 일부만 쓰기 가능)와 D2 단언으로 막는다. 사본에 쓰기가 생겨도 사본이라 허용하되 기록한다.
- evidence 가 인용한 `gortex-src/` 사본은 세션 임시 폴더에만 있다(커밋 안 함, r1 P3-4). 코드 근거는 `zzet/gortex` 태그 `v0.64.12` 의 경로 · 줄로 다시 읽을 수 있다.

## r2 보정 (v3 — 아래가 위 D 항목보다 우선, Manager freeze 2026-12-05)

- **V1 시험 파일 type-check(r2 N1 P1).** 래퍼 env 에 `GORTEX_GO_TYPES_TESTS=1` 을 넣는다(v0.64.12 `shared_server.go:505,1058-1061` — 없으면 시험 파일은 tree-sitter 로만 잡힘). 판정 칸(D7: 무태그 + 시험 포함 · typecheck · 호출자)은 그대로다. 연기 시험에 「`_test.go` 안의 정적 호출자 하나가 go-types 등급으로 나옴」 단언을 더한다. 시험 제외 칸은 참고로 같이 낸다.
- **V2 격리 단언의 양성 대조(r2 N2).** 소켓은 `find / -xdev -printf '%Y %p\n'` 의 `s` 줄로 센다. 래퍼 안에서 `/proc/self/fd` 가 0 · 1 · 2 뿐인지 확인한다. 네트워크는 IP 리터럴 연결(예: `1.1.1.1:443`)의 실패로 단언한다(DNS 실패는 증거가 아님). 단언 스크립트를 한 번은 docker 소켓을 바인드한 양성 대조군으로 돌려 「탐지됨」 을 기록한다(그 대조군에서 보내는 요청은 `_ping` 하나뿐).
- **V3 색인 완료 판정(r2 N3).** embedded 의 `DEGRADED:` 노트(`mcp_index.go:97`, 항상 붙음)는 판정 기준이 아니다. 측정 전에 v0.64.12 소스에서 go-types(semantic) 완료 로그 문자열과, 지연 enrich 가 동기인지를 찾아 `analysis/install/completion.md` 에 인용한다. 「미완료」 는 그 완료 표지가 없거나, 판정 칸 출력의 go-types 등급 엣지가 0 인 경우로 정한다.
- **V4 도구 정책 파일 읽기 전용(r2 N5).** 측정 사본 루트의 `.gortex.yaml` 과 `xdg/config/gortex/config.yaml` 을 래퍼에서 `--ro-bind` 로 덮는다.
- **V5 D7 · D3 편향(r2 N7 · N8).**
  - D7 기준 2 는 「CodeGraph 가 놓치고 Gortex 가 찾은 정적 정답 호출자 엣지 ≥ 10, 그 엣지들이 **서로 다른 피호출 함수 3 개 이상**에 걸침」 으로 바꾼다.
  - 정규화 실패는 그 도구의 FN 으로 센다(보수 방향). 수는 따로 보고한다.
  - type-check 실패 패키지는 정답과 **두 도구 출력 모두**에서 뺀다. 표본 함수가 속한 패키지 또는 그 호출자 패키지 중 실패 비율이 5% 를 넘으면 판정은 「측정 불가」 다.
- **V6 쓰기 판정(r2 N9).**
  - 래퍼 인자 끝에 `--remount-ro /` 를 둔다. 허용 바인드 밖 쓰기는 EROFS 로 드러나게 한다(tmpfs `/tmp` · `/run` 은 래퍼 안 전용이라 허용).
  - 래퍼 밖 단계마다 시작 전에 stamp 파일을 만들고, 끝에 `find $HOME /tmp -xdev -newer <stamp>` 쓸기를 한다. 결과가 허용 목록 밖이면 멈춘다. 허용 목록은 `$ISO` · `/home/daniel/tossos-work/a227`(`.codegraph/` · `.sdd/` · change 디렉터리) · `~/.config/go/telemetry`(호스트 go 텔레메트리 카운터) · gh 상태 · 세션 scratchpad 이다.
  - 쓸기 원문을 `analysis/install/` 에 남긴다.
- **V7 기타(r2 P3).**
  - GOCACHE 예열은 Gortex 와 같은 플래그(`-trimpath` 포함 — v0.64.12 소스에서 확인해 인용)로 한다.
  - CodeGraph 일치 단언은 `git diff --stat <base> HEAD -- '*.go' ':!openspec'` 빈 출력이다(하네스는 `openspec/` 아래).
  - D4 (나) 시드 `20261205`. 모집단은 구성 (A) 의 파일만이다(그 밖 태그 파일 제외).
  - `tar` 판정: 항목 유형이 일반 파일 · 디렉터리뿐이고, 링크 · 절대경로 · `..` 이 0 이어야 한다.
  - `/usr/bin/time -v` 는 래퍼 **안**에서 gortex 를 감싼다.
  - `get_call_chain` 을 쓰면 depth · limit 값을 기록한다.

## v4 — CGC 기준선 확장 (2026-12-05, 사용자 「1번으로 진행해」)

**왜:** 사용자 원문 요청은 「codegraphcontext 대신 Gortex 사용을 검토 해줘」 이다. 그런데 v3 의 D7 은 기준선을 CodeGraph 1.6.7 로 잡았다(Manager 설계 오류 — `analysis/report.md` 정정 절). 사용자는 「CodegraphContext와 비교 하라고 했던건데」 라고 지적했고, 재질의 1번(CGC 를 격리 HOME · 새 DB 로 측정, **cgc 실행 승인 포함**)을 골랐다. v4 는 **질문의 대상인 CGC 를 기준선으로** 다시 판정한다. 아래 D8 ~ D11 이 v4 범위다. v3 의 D1 ~ D7 · V1 ~ V7 측정값과 원문은 그대로 두고 참고 칸으로 남긴다.

**근거(Manager 실측, 2026-12-05, 설치본 `~/.local/share/uv/tools/codegraphcontext` — 소스 읽기만 했고 실행은 안 함):**
- cgc `0.6.13`(`cgc --version`), Python 3.14.5(uv).
- 내장 백엔드: `kuzu` 0.11.3 · `falkordb`/`falkordblite` · `ladybug`.
- 설정 디렉터리는 `cli/config_manager.py:69-70` `CONFIG_DIR = Path.home() / ".codegraphcontext"`, `CONFIG_FILE = CONFIG_DIR / ".env"` 이다. 백엔드 선택은 `core/__init__.py:164` 로, `CGC_RUNTIME_DB_TYPE` 이 있으면 그것을, 없으면 `DEFAULT_DATABASE` 를 쓴다. `kuzudb` 를 명시하면 Kùzu 로 고정된다(`:168-180`).
- 로컬(저장소) `.env` 는 per-repo 모드이거나 `CGC_LOAD_PROJECT_ENV=1` 일 때만 읽는다(`config_manager.py:354-401`).
- 네트워크를 쓰는 코드는 `core/bundle_registry.py` · `cli/registry_commands.py` · `viz/server.py` 뿐이다(`requests` grep). 색인 · `analyze` 경로에는 없다.
- SCIP 색인은 기본 꺼짐(`config_manager.py:111-114` `SCIP_INDEXER=false`)이고 `scip-go` 는 설치돼 있지 않다.
- 공유 DB `~/.codegraphcontext/global`(WORKFLOW 「CodeGraphContext 현재 상태」 — 공유 · 고장 · 복구는 사람 결정)은 **어떤 단계도 열거나 쓰지 않는다.**

- **D8 CGC 격리 실행.**
  - **래퍼:** v3 D1 · V2 · V6 래퍼를 그대로 쓴다(`--unshare-all --new-session --die-with-parent`, 필요한 경로만 바인드, 끝에 `--remount-ro /`).
  - **더해서 읽기 전용으로 여는 것:** `~/.local/share/uv/tools/codegraphcontext` · `~/.local/share/uv/python/cpython-3.14.5-linux-x86_64-gnu`(심링크를 따라간 실제 경로 — 실측해 기록).
  - **래퍼 안 `HOME`:** `$ISO/cgc/home`(쓰기 가능, 빈 채로 시작)이다. 진짜 `~/.codegraphcontext` · `~/.local/bin` · 그 밖의 `$HOME` 은 보이지 않는다.
  - **env:** `env -i` 로 비운다. 넣는 변수는 `HOME`, `PATH`(cgc 의 venv `bin` 과 `/usr/bin`), `DEFAULT_DATABASE=kuzudb`, `CGC_RUNTIME_DB_TYPE=kuzudb`, `SCIP_INDEXER=false`, `CGC_LOAD_PROJECT_ENV` 미설정, `LANG=C.UTF-8` 이다. Kùzu DB 경로 변수는 v0.6.13 소스에서 이름을 찾아 `$ISO/cgc/home` 아래로 명시하고 인용한다.
  - **측정 사본:** `$ISO/cgc/snap/TossOS` 에 v3 와 같은 base(`analysis/base-commit.txt`)를 새로 `git archive` 해서 만든다. Gortex 사본(`$ISO/snap`)은 재사용하지 않는다(`.gortex.yaml` · git init 흔적 오염 방지). 사본에 `.env` 가 0 개인지 단언한다.
  - **단언:**
    - 래퍼 안에서 `ls -la $HOME`(빈 디렉터리)와, 진짜 `~/.codegraphcontext` 경로의 부재(`test ! -e /home/daniel/.codegraphcontext`)를 확인한다.
    - v3 격리 단언(소켓 0 · IP 리터럴 연결 실패 · PID ≤ 10 · `/proc/self/fd`)을 다시 돌린다.
    - `cgc` 실행 뒤 `$ISO/cgc/home` 아래에 Kùzu DB 가 생겼는지, 그리고 선택된 백엔드 로그 줄(「Using KùzuDB (explicit)」)을 원문으로 남긴다.
  - **공유 DB 무변경 점검(래퍼 밖, 읽기만):**
    - 사전 · 사후에 `find ~/.codegraphcontext -xdev -printf '%T@ %s %p\n' | sort` 를 비교한다. 메타데이터만 보고 **파일 내용은 열지 않는다**(`.env` · `relate-auth.env` 포함).
    - `pgrep -af 'cgc|codegraphcontext'` 를 사전 · 사후 비교한다. 다른 세션의 cgc 프로세스가 원래 있으면 기록만 하고 건드리지 않는다.
    - 차이가 나면 멈춘다. 단, 다른 세션 cgc 의 정상 동작으로 설명되는 변화는 원인을 기록하고 Manager 에 보고한다.
  - **허용 쓰기(V6 쓸기 목록에 더함):** `$ISO/cgc/`. 래퍼 밖에서 cgc 를 부르는 단계는 없다.
- **D9 CGC 색인 · 질의.**
  - **모드:** 기본 tree-sitter(`SCIP_INDEXER=false`)만 잰다. TossOS 가 CGC 를 쓰던 모드가 그것이다(SCIP 는 `scip-go` 설치가 필요한데, 외부 도구 도입은 사람 승인 사항이라 범위 밖 — 보고서에 「SCIP 모드 미측정」 으로 적는다).
  - **색인:** `cgc index <사본>`(정확한 하위 명령 · 플래그는 v0.6.13 `--help` 원문으로 기록)을 `/usr/bin/time -v` 로 감싸 잰다.
  - **완료 판정:**
    - rc 0 이어야 한다.
    - 그래프의 Go 파일 노드 수를 사본의 `.go` 파일 수(cgc 기본 `IGNORE_DIRS` 적용 뒤)와 대조한다. 차이가 1% 를 넘으면 「미완료」 다.
    - 파서 오류 줄 수를 원문으로 남긴다.
  - **질의:** 이름 충돌을 파일 · 줄로 가를 수 있는 Cypher 질의(`cgc query` 또는 `analyze callers|calls` — 둘 중 파일 경로 · 줄을 돌려주는 쪽)를 쓴다. 질의 문자열을 하네스(`query_cgc.py`)에 둔다. 출처 등급이 없으므로 모든 엣지를 「tree-sitter 이름 해소」 로 기록한다.
  - **이름 정규화:** v3 D5 의 정규화 규칙을 재사용한다. CGC 의 Go 메서드 · 함수 리터럴 · 수신자 표기 규칙은 실측해 하네스 주석에 적는다. 정규화 실패는 CGC 의 FN 으로 센다(V5, 보수 방향).
- **D10 지표.**
  - v3 D6 그대로다. 같은 정답 세트(`analysis/measure/` 의 정답 · `sample.json` — 다시 만들지 않는다)에 CGC 열을 더한다.
  - 판정 칸은 v3 D7 과 같다: 구성 (A) 무태그 + 시험 포함, 관계는 호출자. CGC 는 빌드 태그를 모르므로 구성 밖 파일에서 나온 출력은 v3 규칙대로 정밀도 분모에서 빼고 따로 센다.
  - 비용(벽시계 · 최대 RSS · 디스크)을 Gortex · CodeGraph 와 같은 표에 낸다.
- **D11 판정 기준 — 사전 등록(CGC 측정 전 고정. Gortex · CodeGraph 수치는 이미 공개돼 있다는 점을 기록함).**
  - **질문:** 「CGC 대신 Gortex 를 쓸 만한가」. 비교 대상은 Gortex v0.64.12 typecheck 판정 칸(이미 측정됨: 재현율 0.9961 = 256/257, 정밀도 0.892 = 256/287)과 CGC 0.6.13 tree-sitter 판정 칸이다.
  - Gortex 가 「CGC 자리를 대신할 가치 있음」 은 아래 넷을 모두 만족할 때다.
    1. Gortex 판정 칸 호출자 미시 재현율 ≥ CGC 의 값.
    2. Gortex 판정 칸 정밀도 ≥ CGC 의 값.
    3. CGC 가 놓치고 Gortex 가 찾은 정적 정답 호출자 엣지가 10 개 이상이고, 서로 다른 피호출 함수 3 개 이상에 걸친다.
    4. CGC 측정이 「완료」(D9)이고, D8 공유 DB 무변경 점검과 격리 단언을 통과한다. 공유 DB 점검이 실패하면 판정 전에 멈춘다.
  - **결과 문구:** 넷 다 만족하면 「Gortex 가 CGC 보다 나음 — 대체 change 를 열 가치 있음」, 아니면 「대체 이득 낮음」 이다. CGC 가 「미완료」 면 「측정 불가」 다.
  - **참고로 함께 낸다(판정 아님):** 기존 D7 결과(Gortex vs CodeGraph — 「가치 낮음」)와 CGC vs CodeGraph(CodeGraph 가 놓치고 CGC 가 찾은 정적 엣지 수 = CGC 슬롯 자체의 기여)다. 사용자는 이것으로 「대체」 · 「보류」 · 「CGC 무대체 은퇴」 를 고른다.
  - 최종 결정은 사용자가 한다.

**v4 위험**
- CGC 는 tree-sitter 이름 해소라, 동명 함수에 대해 FP 가 많을 수 있다. 그것은 측정 대상이지 하네스 결함이 아니다. 하네스 결함과 가르기 위해 FP 범주별 3 건을 손으로 확인한다.
- `cgc index` 가 사본 안에 프로젝트 설정 디렉터리를 만들 수 있다(`cli/project_config.py:37-40`). 사본이라 허용하되 기록한다.
- 다른 프로젝트 세션이 공유 DB 를 쓰는 중이면 사전 · 사후 메타데이터가 바뀔 수 있다. 원인을 프로세스 목록으로 가르고, 가를 수 없으면 「판정 보류」 로 Manager 에 보고한다.
