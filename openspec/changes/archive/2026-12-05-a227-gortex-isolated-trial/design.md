# a227 Design (v6 — v3 freeze r1 · r2 처분 + CGC 기준선 확장 v4 + v4 freeze r1 · r2 처분, 최종 freeze)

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

## v4 freeze r1 처분 (v5 — 아래 W1 ~ W9 가 D8 ~ D11 보다 우선, `analysis/review/freeze-v4-r1.md`)

r1 판정: BLOCKER 1 · P1 3 · P2 5 · P3 7. 모두 받아들인다.

- **W1 문법 캐시(B1).** v4 근거의 「네트워크를 쓰는 코드는 셋뿐」 은 틀렸다. cgc 가 부르는 `tree_sitter_language_pack` 1.28.1 의 네이티브 확장(`_native.abi3.so`)이 문법 번들을 실행 중에 GitHub 에서 내려받는다(리뷰 실측: 래퍼 안 빈 HOME 에서 `get_language('go')` 가 `DownloadError`). 래퍼 netns 가 그것을 막으므로, 아래처럼 미리 채운 캐시로 대체한다.
  - **래퍼 밖 단계(V6 허용 목록에 더함):** 호스트 `~/.cache/tree-sitter-language-pack/v1.28.1/` 의 `manifest.json` 과 `bundles/*.tar.zst` 를 `$ISO/cgc/home/.cache/tree-sitter-language-pack/v1.28.1/` 로 **복사**한다(바인드 아님 — 풀기가 `libs/` · `.download.lock` 을 쓴다). 원본 · 사본 sha256 을 `cgc-pre.txt` 에 적는다. 새 다운로드 0, 호스트 캐시 무변경이다. 이것은 「설치」 가 아니라 기존 캐시의 사본이다.
  - **smoke 맨 앞 단언:** 래퍼 안에서 cgc venv python 으로 오프라인 `tree_sitter_language_pack.get_language('go')` 가 성공하고 `libs/libtree_sitter_go.so` 가 생긴다. 실패하면 멈춘다(래퍼에 네트워크나 호스트 `~/.cache` 를 여는 것으로 풀지 않는다).
  - **위험:** 번들 출처(12-03 21:24 누가 받았는지)는 미확인이고 패키지 자체 무결성 확인에 기댄다.
- **W2 완료 판정(P1-1, D9 완료 판정을 대체).** 색인 직후 · 질의 전에 아래를 전부 보고, 하나라도 어긋나면 「미완료」 다.
  1. `cgc index` 요약표(Function nodes · CALLS edges · parse failure 수)와 `failed to parse` 경고 줄을 원문으로 남긴다. **Go 파싱 실패는 0** 이어야 한다.
  2. **관련 파일 누락 0:** 표본 40 함수의 정의 파일과 판정 칸 정답 호출자 파일 전부에서, 정답 FuncDecl 수(`funcs.jsonl`)와 그 파일 경로의 Function 노드 수가 같아야 한다. 저장소 전체 대조는 참고 수치로 낸다.
  3. `CALLS ∪ HEURISTIC_CALLS` 총수 > 0 이어야 한다. 양성 대조 엣지 3 개(같은 패키지 직접 호출 · 패키지 간 호출 · 시험 파일 호출 — 정답에서 **질의 전에** 골라 `plan-cgc.md` 에 고정)가 그래프에 있어야 한다.
  4. 파일 수 대조는 남기되, 분모는 「`.go` 2,706(cgc 무시 규칙 — 기본 패턴 · 전역 · 저장소 `.cgcignore` · `.gitignore`, `tools/indexing/discovery.py:86-146` — 적용 뒤 제외 0, 리뷰 실측)」 로 적는다.
- **W3 질의 면 · 셈법 고정(P1-2 · P2-4).** CGC 첫 질의 **전에** `analysis/measure/plan-cgc.md` 를 커밋한다. 지위는 v3 `plan.md` 와 같고, 내용은 아래 다섯이다.
  1. **원칙 「에이전트가 보는 면」:** Gortex 를 `get_callers` 기본 출력(references 포함, 정밀도 0.892)으로 판정했으므로, CGC 판정 칸은 그 도구가 기본으로 보여 주는 집합인 `CALLS ∪ HEURISTIC_CALLS`(`analyze callers` · MCP 가 둘 다 씀)다. **민감도 표**를 같이 낸다: Gortex calls 만(1.000) 대 CGC `CALLS` 만, 그리고 CGC `resolution_tier ≤ 7` 만. 셈법에 따라 축 A 판정이 뒤집히면 보고서 머리에 「판정이 셈법에 민감함」 을 적는다(판정 자체는 사전 등록 셈법으로 한다).
  2. **질의:** `cgc analyze callers` 와 `cgc query` 의 stdout 은 쓰지 않는다. `analyze callers` 는 대상을 이름 · 경로로만 고르고, 결과가 비면 저장소 전체 이름 검색으로 조용히 넘어간다(`tools/code_finder.py:713-747`). `cgc query` 는 Rich 접기 · 마크업이 JSON 을 깬다(`cli_helpers.py:609`, 리뷰 실측).
  3. **읽기 경로:** 래퍼 안에서 cgc venv python 으로 `kuzu.Database(<W4 경로>, read_only=True)` 를 직접 열어, 행을 JSON 줄로 쓰는 하네스 `query_cgc.py` 를 쓴다. 질의는 대상 `t:Function` 을 `t.path`(절대) + `t.line_number`(정의 줄)로 고르고, `(c)-[r:CALLS|HEURISTIC_CALLS]->(t)` 의 `label(c), c.name, c.path, c.line_number, r.line_number, label(r), r.resolution_tier, r.confidence, r.confidence_label` 을 돌려준다. 대상 노드가 0 개 또는 2 개 이상이면 「노드 없음 / 모호」 로 적고 그 함수의 정답은 FN 이다. 질의는 순차로만 한다.
  4. **정규화:** `(호출자 파일, r.line_number = 호출 줄)` 로 한다(File 호출자 → `<pkg>.init` 처리). 경로 접두사 `$ISO/cgc/snap/TossOS/` 떼기는 하네스에 두고, 떼기 실패 수를 따로 센다.
  5. CGC Go 이름 규칙(리뷰 2절 — `tools/languages/go.py` `_find_functions` · `_extract_receiver` · `_get_parent_context`)을 하네스 주석에 인용한다.
- **W4 DB 경로 · 방어 env(P2-1 · P3-4 · P3-5).**
  - **DB 경로:** env 에 `CGC_RUNTIME_DB_PATH=$ISO/cgc/db/kuzudb` 를 넣는다(HOME 밖). 근거는 `cli/cli_helpers.py:170-171` 과 `config_manager.py:870-895` 이다. `KUZUDB_PATH` 는 CLI 경로에서 무시된다(`core/database_embedded_kuzu.py:187-190`). 단언: 색인 로그의 `Initializing KùzuDB at <그 경로>` 원문, 그 경로 생성, `$ISO/cgc/home/.codegraphcontext/global/db` 부재.
  - **방어 env:** `ENABLE_AUTO_WATCH=false`, `CGC_IGNORE_PROJECT_ENV=1`, `CGC_EMBEDDED_BUFFER_POOL_MB=2048`(고정 — 운영 엔진이 같은 호스트에서 돈다), `GIT_CEILING_DIRECTORIES=$ISO/cgc/snap`, `GIT_CONFIG_NOSYSTEM=1`, `GIT_CONFIG_GLOBAL=/dev/null`.
  - **cwd:** 래퍼 안 cwd 는 빈 디렉터리 `$ISO/cgc/cwd` 다. `_load_credentials` 가 cwd 의 `mcp.json` 을 읽는다(`cli/main.py:342-357`).
- **W5 정규화 범주 · 측정 불가 문턱(P2-2).** CGC 측정 **전에** 하네스에 범주 `not_in_package` 를 넣는다. 대상은 `go list` 패키지 밖 `.go`(리뷰 실측 61 개: `openspec/changes/archive/**` 37 — 생산 함수 변이 사본 포함 — 와 함수 없는 파일 24)이고, 「구성 밖」 과 같이 정밀도 분모에서 빼고 따로 센다. 목록은 계산식으로 만들고 계산식을 커밋한다. 넣은 뒤 v3 수치(Gortex · CodeGraph 판정 칸)가 바뀌지 않음을 다시 돌려 기록한다(바뀌면 멈추고 보고). D11 에 「판정 칸 CGC 원출력 중 `norm_fail` 비율 > 5 % 이면 측정 불가」 를 더하고, `precision_normfail_as_fp` 를 같이 낸다.
- **W6 판정 — 두 축 사전 등록(P1-3, D11 을 대체).** CGC 측정 전에 고정한다. Gortex · CodeGraph 수치는 이미 공개돼 있다.
  - **축 A — 사용자 원문 질문 「CGC 대신 Gortex」:**
    - 기준: (A1) CGC 가 놓치고 Gortex 가 찾은 정적 정답 호출자 엣지 ≥ 10 이고 피호출 함수 ≥ 3 개에 걸친다. (A2) Gortex 판정 칸 정밀도 0.892 ≥ CGC 판정 칸 정밀도(W3 셈법). (A3) CGC 측정 「완료」(W2) · `norm_fail` ≤ 5 %(W5) · 격리 구조 단언 통과(W7).
    - v4 기준 1(재현율 Gortex ≥ CGC)은 A1 에 포함되므로 뺀다(Gortex 256/257 — A1 이면 CGC TP ≤ 247).
    - 결과는 「Gortex 가 CGC 보다 나음 / 나음 아님 / 측정 불가」 만 말한다.
  - **축 B — 슬롯 기여:** 각 도구가 CodeGraph 1.6.7 위에 더한 정적 정답 호출자 엣지 수와 피호출 수다. 문턱은 D7 V5 와 같은 ≥ 10 · ≥ 3 이다. Gortex 는 이미 4 · 1(미달)이다.
  - **결과 → 선택지(미리 적음, 최종 결정은 사용자):**

    | 축 A | 축 B | 결과 |
    |---|---|---|
    | 나음 | Gortex 충족 | 「대체 change 를 열 가치 있음」 |
    | 나음 | Gortex 미달 | 「Gortex 가 CGC 보다 낫지만 CodeGraph 위 기여가 낮음 — 대체보다 CGC 무대체 은퇴 쪽 근거」 |
    | 나음 아님 | — | 「대체 이득 없음」 — CGC 축 B 결과로 「CGC 복구 · 유지」 와 「무대체 은퇴」 를 가르는 근거를 같이 냄 |
    | 측정 불가 | — | 「측정 불가」 |

    현재 Gortex 축 B 가 이미 미달이므로, 첫째 칸은 도달할 수 없다. 이 사실은 보고서에 미리 적는다.
- **W7 격리 · 공유 영역 점검(P2-5 · P3-1 · P3-6).**
  - **1차 증거는 구조 단언이다:** 래퍼 안에서 `test ! -e /home/daniel/.codegraphcontext`, `--remount-ro /`, 빈 HOME 을 확인한다.
  - **메타데이터 비교는 2차다.** 변화가 있으면 경로 · 크기 · mtime 과 그 시각에 살아 있던 프로세스(pid · comm · etimes — cmdline 은 남기지 않음)를 기록한다. cgc 래퍼 실행 시간 창 밖이거나 redis · relate 소유 파일(`global/db/temp-*.rdb` · `falkordb` · `db/relate/`)이면 「설명됨」 이다. 창 안의 설명 안 되는 변화만 멈춤이다.
  - **`pgrep`:** `pgrep -af '^(/[^ ]*/)?(cgc|codegraphcontext)( |$)'` 로 실행 파일 이름에 고정한다.
  - **python 심링크:** 바인드는 실제 경로 `cpython-3.14.5-…` 에 하고, `--symlink <실제> <중간 경로 …/cpython-3.14-linux-x86_64-gnu>` 를 더한다(리뷰 실측 — 없으면 rc 127).
  - **WORKFLOW 예외 명시:** WORKFLOW 「CodeGraphContext 현재 상태」 는 「`codegraphcontext` 명령은 직접 실행 · 설치하지 않는다」 와 「에이전트는 `~/.codegraphcontext` · redis · cgc 프로세스를 건드리지 않는다」 를 정한다. 사용자 「1번으로 진행해」(cgc 실행 승인)는 **이 래퍼 안 실행에만 한정된 예외**다. 공유 영역 · redis · 다른 cgc 프로세스는 여전히 건드리지 않는다.
- **W8 기준선 판 · 설정 표기(P2-3).** 보고서와 축 A 질문 문장에 「CGC 0.6.13(2026-12-03 설치, 주체 미확인) · 기본 설정 · tree-sitter 모드」 를 적는다. 위험에는 둘을 적는다: 「TossOS 사용 당시(~12-02) 판 · 설정과 같다는 증거 없음(공유 `.env` 는 안 읽음)」, 「WORKFLOW 현재 상태가 12-03 이후 변화(0.6.13 · relate) 를 반영 안 함」. 설정 키 이름 대조(`grep -oE '^[A-Z_]+=' ~/.codegraphcontext/.env`, 값 없음)는 사람이 할 일로 보고서의 열린 질문에 둔다.
- **W9 인용 정정(P3-2 · P3-3 · P3-7).**
  - base 는 change 루트 `base-commit.txt`(`8d49705f9842212ed862791999d2a059a04e6ae4`)다.
  - 사본 쓰기 위험 인용은 `cli/project_config.py:37-40` 이 아니라 `.cgcignore` 자동 생성(`core/cgcignore.py:93-100`)이다. base 에 추적되는 `.cgcignore` 가 있어 생기지 않을 것으로 본다. 사후에 사본과 `git archive` 의 차이 목록을 기록한다.
  - 질의는 W3 의 읽기 전용 Kùzu 경로로 하므로 `cgc query` 잠금 · 재기동 문제는 해당 없다.

## v4 freeze r2 처분 (v6 — 최종 freeze. 아래 X1 ~ X10 이 W1 ~ W9 · D8 ~ D11 보다 우선, `analysis/review/freeze-v4-r2.md`)

r2 판정: BLOCKER 0 · P1 3 · P2 6 · P3 10. 모두 받아들인다. 수리 문구는 r2 파일의 해당 「수리」 블록을 **글자 그대로** 정본으로 쓴다(아래는 요약과 우선순위다). freeze 상한 2 라운드에 도달했으므로 Manager freeze 한다(2026-12-05).

- **X1 캐시 권한(N1, W1 복사 단계 대체).** r2 N1 의 `install -d -m 700` · `install -m 600` 블록으로 복사한다. smoke 단언에 「`stat -c %a $C` = 700」 을 더한다. `Refusing to use cache directory` 가 나오면 허용하는 수리는 `chmod 700 $C` 하나뿐이다. `TREE_SITTER_LANGUAGE_PACK_CACHE_DIR` 는 쓰지 않는다.
- **X2 판정은 축 A 만 — 축 B 폐기(N2 · N8, W6 대체).**
  - **축 B 를 뺀 사유(원문):** 판정 칸에서 CodeGraph 1.6.7 미탐 정적 정답 엣지 = 4(피호출 1, `ObserveOnce`, metrics.json `codegraph|callers|A|tests` fn=4). 어떤 도구도 ≥ 10 · ≥ 3 에 닿을 수 없으므로, 이 표본에서 슬롯 기여는 판별되지 않는다. v5 W6 의 「첫째 칸 도달 불가 — Gortex 축 B 가 이미 미달이므로」 는 불완전한 설명이었다(CGC 에게도 원리적으로 미달). 보고에는 각 도구가 「CodeGraph 미탐 4 중 찾은 수」 만 숫자로 낸다(Gortex 4/4 · CGC x/4).
  - **결과표:** r2 N2 수리 2 의 네 줄(나음 · 혼재 · 나음 아님 · 측정 불가)을 그대로 쓴다. A1 · A2 · A3 의 정의는 W6 축 A 를 따르되, A3 은 X3 · X5 를 반영한다.
  - **보고서 머리 한 줄:** 「이 측정은 Gortex 와 CGC 의 우열만 판정한다. 대체 여부는 판정하지 않는다.」 사용자에게도 CGC 측정 전에 같은 문장으로 알린다(Manager 보고).
- **X3 완료 판정 정의(N3 · N4 · N19, W2 대체 · 보충).**
  - **W2.2:** r2 N3 수리의 집합 정의를 쓴다. 정답 정의 줄 = `funcs.jsonl`(구성 A)에서 `file == F` 인 행의 `start` 를 중복 없이 모은 것이고, `init` 이 참이면서 사본의 그 줄이 `func` 로 시작하지 않는 행은 뺀다. 개수가 아니라 집합을 비교한다. `plan-cgc.md` 에 r2 예측(133/133 · 전체 2,450/2,450)을 적는다.
  - **「미완료」 는 환경 원인에만 쓴다:** r2 N4 수리 문구 그대로다. 그 밖의 것은 CGC 측정값(FN)으로 센다. 양성 대조 셋 중 「같은 패키지 직접 호출」 하나만 배관 단언이고 나머지 둘은 보고용이다.
  - **Go 파싱 실패 세기:** stderr 의 `Error parsing <…>.go with go parser` 줄과 `Failed to initialize parser for go` 로 센다(N19). 요약표의 「Files failed to parse」 는 언어를 가르지 않는다. 개별 파일 파싱 예외는 N4 에 따라 CGC 측정값이다(그 파일의 정답 엣지는 CGC FN). 파서 초기화 실패만 미완료다.
- **X4 DB 단언(N5, W4 단언 · D8 로그 줄 단언 대체).** r2 N5 수리 1 ~ 4(DB 경로 존재 · 크기, read_only 열기와 노드 수 대조, HOME 아래 global/db 부재, stderr 오류 0 줄)를 쓴다. D8 · W4 의 INFO 로그 줄 단언은 폐기한다(기본 실행에서 출력 안 됨).
- **X5 셈법 · 정규화(N7 · N9 · N10 · N11 · N13 · N14 · N16).**
  - **민감도:** `precision_not_in_package_as_fp` 를 낸다(N7). W3.1 의 둘째 민감도는 「`confidence_label = 'EXTRACTED'` 만」 으로 바꾼다(N10 — 「`CALLS` 만」 과 「tier ≤ 7」 은 같은 집합). 어느 민감도로든 A2 가 뒤집히면 보고서 머리에 「판정이 셈법에 민감함」 을 적는다.
  - **떼기 실패:** 원래 절대경로 그대로 metrics 에 넘긴다(→ `norm_fail`). 5 % 문턱은 분자 Σ `norm_fail`(떼기 실패 포함), 분모 Σ 판정 칸 `raw_items`(중복 제거 전)다(N9 · N14). `test_metrics.py` 에 「사본 밖 절대경로 → norm_fail」 을 더한다.
  - **호출 줄 대체 순서:** `r.line_number > 0` → Function 호출자의 `c.line_number` → 이름이다. 셋 다 실패하면 `norm_fail` 이다(N11).
  - **None 처리:** CGC 판정 칸 정밀도가 None(TP + FP = 0)이면 A3 실패, 곧 측정 불가다(N13).
  - **비 Go 호출자:** CGC 열에서만 FP 로 세고 수를 적는다(N16).
- **X6 범주 이름 · 사실 정정(N15, W5 보충).** 범주 이름은 `no_answer_range`(정답 범위 없는 `.go`)다. 계산식은 `base .go − funcs.jsonl 파일 − out_of_config` 이다. 내역: archive 35 + 진행 중 a087 `//go:build ignore` 2 + 패키지 안 함수 없는 파일 24. 범주를 넣은 뒤 v3 수치 불변 재확인(W5)은 그대로다.
- **X7 pgrep(N6, W7 대체).** `pgrep -af '(^|[ /])(cgc|codegraphcontext)( |$)'` 를 쓴다. 양성 대조(scratchpad 의 shebang 스크립트 `cgc` + sleep)를 한 번 돌려 잡히는지 기록한다. 자기 셸 · pgrep 은 pid 로 뺀다. pid · comm · etimes 만 남긴다.
- **X8 `query_cgc.py` 실행 조건(N12).** `env -i`, `python -I`, `kuzu` 만 import 한다. `codegraphcontext` import 금지는 코드 주석과 grep 단언으로 둔다. `buffer_pool_size` 를 1 GiB 로 명시한다. 래퍼 안에서 돌린다.
- **X9 버퍼 풀(N18).** 색인 중 Kùzu `Buffer manager exception` 이 나면 환경 원인이다. 한 번에 한해 `CGC_EMBEDDED_BUFFER_POOL_MB=4096` 으로 다시 색인하고 두 판을 모두 기록한다. 그 이상은 올리지 않는다(운영 엔진과 메모리를 같이 씀).
- **X10 tasks 동기(N17).** tasks 6.2 · 6.3 문장에 W1 · X1 · W4 · X4 · W7 · X7 을 넣는다.

## Manager 결정 Y1 — 색인 SIGSEGV 처분 (2026-12-05, freeze 뒤 첫 사건)

**사실(원문: `analysis/measure/cgc-index.txt`):** 첫 색인 `index1` 이 1:03:29 만에 signal 11 로 끝났다(rc 139). 최대 RSS 는 16,008,808 kB 였다. 커널 로그는 `cgc[…]: segfault at 108 … in _kuzu.cpython-314-x86_64-linux-gnu.so` 다. 색인 stderr 에는 Buffer manager exception · Traceback · Go 파싱 실패 · 파서 초기화 실패가 모두 0 줄이고, 종료 시점 MemAvailable 은 약 11.7 GB(시스템 OOM 아님)였다. 남은 DB 는 X8 의 1 GiB 읽기 버퍼로 열리지 않았다(Buffer manager exception).

**분류:** 이 크래시는 X3 의 환경 원인 목록(문법 · 파서 초기화 · DB 경로 · 권한 · 디스크 · 버퍼 풀 오류)에 없다. cgc 자신의 DB 엔진(Kùzu 0.11.3) 안의 null 역참조이므로 **도구 측 실패**로 분류한다(r2 N4 — 도구 결함을 「미완료(환경)」 로 빼지 않음). X9 의 재색인 조건(색인 중 Buffer manager exception)에도 해당하지 않는다.

**결정:**
1. **재현 1 회:** **같은 설정 그대로**(버퍼 풀 2048, 같은 사본 · env · 래퍼) 새 DB 경로 `$ISO/cgc/db2/kuzudb` 로 한 번 다시 색인한다. 파라미터를 바꾸지 않으므로 사후 조정이 아니다. 목적은 결정성 확인 하나다. Manager 메모리 감시(MemAvailable < 4 GiB → cgc TERM)를 다시 건다.
2. **재현되면(2/2 크래시):** CGC 출력이 없으므로 X5(정밀도 None → A3 실패)에 따라 축 A 는 「측정 불가」 다. 보고서 머리에 사실 문구를 함께 적는다: 「CGC 0.6.13(Kùzu 백엔드, 기본 tree-sitter)은 TossOS base `8d49705f9` 색인 중 SIGSEGV 로 끝남(2/2, 각 약 1 시간 · RSS 약 16 GB). 같은 표본에서 Gortex v0.64.12 는 약 3 분 · 7 GB 로 색인을 마침.」 이 문구는 판정이 아니라 관측이며, 결정은 사용자가 한다.
3. **재현되지 않으면:** 그 판으로 6.5 ~ 6.7 을 진행하고 두 판을 모두 기록한다. 질의 읽기 버퍼(X8 1 GiB)가 부족하면 4 GiB 로 한 번 올리는 것을 허용한다. 읽기 전용 질의의 버퍼는 그래프 내용 · 판정 값에 영향이 없다. 그 이상은 올리지 않는다.
4. **다른 백엔드는 이번 범위가 아니다**(FalkorDB Lite · LadybugDB — 설계 변경이고 freeze 상한 도달). 필요하면 사용자 결정 선택지에 넣는다.
5. **V6 쓸기 UNLISTED 418 건 — Manager 확인:** 경로별로 묶어 보니 node-compile-cache 376 · npm 17 · RustDesk 5 · gnome-shell · Xorg · wireplumber · dconf · ollama · reticle · postgres 소켓 · systemd-resolved · Claude 캐시였다. cgc · codegraph · tree-sitter · kuzu · go · a227 경로는 0 건이다. a227 와 무관하므로 멈춤 조건이 아니다.

## Manager 결정 Y2 — 기본 버퍼 풀로 1 회 색인 (2026-12-05, 구현 적대 리뷰 v4 r1 P1 처분)

**사실:** index1 · index2 는 `CGC_EMBEDDED_BUFFER_POOL_MB=2048`(W4 — 운영 엔진 메모리 보호를 위해 Manager 가 고른 값)로 돌았다. cgc 0.6.13 의 실제 기본값은 「4 GiB, 단 시작 시 가용 메모리의 절반 이하(최소 256 MiB)」 다(`core/database_embedded_kuzu.py:28 · 90-108` `resolve_embedded_buffer_pool_size`). 이 호스트에서는 4 GiB 이고, 2048 은 **비기본값**이다. 같은 docstring 은 버퍼 풀 예약이 뒷받침되지 않을 때 LadybugDB(Kùzu 계열)가 SIGSEGV 로 죽은 사례를 기록한다. 그러므로 「기본 설정에서 색인 실패」 라는 문구는 근거를 넘는다. Manager 의 사용자 보고(「CGC 는 TossOS 저장소 색인을 끝내지 못함」)도 같은 과장이었다.

**결정:**
1. `CGC_EMBEDDED_BUFFER_POOL_MB` 를 **설정하지 않은 채**(cgc 기본값) 새 DB 경로 `$ISO/cgc/db3/kuzudb` 로 한 번 색인한다(index3). 나머지 설정 · 래퍼 · 사본은 같다. 이것은 「기본 설정」 이라는 질문(W8)에 맞추는 것이지, 결과를 보고 고른 조정이 아니다. 판정 규칙(X2 · X3 · X5)은 바꾸지 않는다.
2. **시작 순간 기록:** MemAvailable 과, 그 값으로 계산한 기대 풀 크기(`min(4 GiB, max(256 MiB, avail/2))`)를 남긴다. 래퍼 안 env 전체(값 포함 — 시크릿 없음)를 덤프해 기록한다(리뷰 P3-3).
3. 메모리 감시: 색인 시작부터 MemAvailable < 4 GiB 면 cgc 에 TERM 을 보낸다(리뷰 P3-4 — 처음부터 덮음). 발동하면 환경 원인으로 기록하고 재시도하지 않는다.
4. **결과 처리:**
   - **완료되면:** 이 판(기본 설정)으로 6.5 ~ 6.7 을 진행한다. index1 · index2 는 「비기본 풀 2048 에서 2/2 크래시」 관측으로 함께 적는다. 질의 읽기 버퍼는 X8(1 GiB)이고, 부족하면 Y1.3 대로 4 GiB 한 번까지 허용한다.
   - **크래시면:** 축 A 는 「측정 불가」(Y1.2 와 같은 경로)다. 관측 문구는 「기본 풀(시작 시 계산값 N) 1 회 · 풀 2048 2 회, 모두 SIGSEGV」 처럼 **잰 범위만** 적는다.
5. **보고서 문구 범위(리뷰 P1 · P2, 어느 결과든):**
   - 관측 · 질문 · 선택지의 「기본 설정」 · 「이 저장소에서 색인 못 함」 을 실제로 잰 설정 범위로 한정한다.
   - 「측정 불가」 가 나오는 경로가 「도구 측 실패 → 출력 0 → 정밀도 None → A3 실패」 이고, A1 은 FN 셈으로는 자명하게 충족된다는 점을 적는다. 이 비대칭이 r2 N4 가 경고한 것과 같은 모양이라는 점도 적는다.
