# a227 v4(CGC 기준선) freeze 적대 리뷰 r1 (읽기 전용)

대상: `/home/daniel/tossos-work/a227` HEAD `aca7a10ad`(리뷰 시작 · 끝 worktree clean). 범위: design v4 「CGC 기준선 확장」 D8 ~ D11 · tasks 6, 그리고 그것이 기대는 v3 하네스(`_harness/metrics.py` · `query_codegraph.py` · `query_gortex.py`) · `measure/plan.md` · `report.md`.
방법: 설치된 cgc 0.6.13 소스(`~/.local/share/uv/tools/codegraphcontext/lib/python3.14/site-packages/codegraphcontext/`, 아래 경로는 이 기준 상대)를 읽음. **cgc 실행 0, `~/.codegraphcontext` 안 파일 열기 0**(메타데이터 `find -printf` 만, `.env`/auth 이름 줄은 걸러 냄). 실행한 것은 scratchpad 안 bwrap 실험뿐이다: cgc venv 의 python 으로 `tree_sitter_language_pack` 과 `rich` 만 import(cgc 모듈 import 0). 설치 0, docker · redis 조작 0.

## 1. 판정

**BLOCKER 1 · P1 3 · P2 5 · P3 7.**
D8 래퍼 그대로는 cgc 가 Go 파서를 못 얻는다(B1, 실측). 그리고 D9 완료 판정은 그 실패를 「완료」 로 통과시킬 수 있는 모양이다(P1-1). 질의 면 · 엣지 등급 · 판정 문구는 CGC 출력을 보기 전에 더 고정해야 한다(P1-2 · P1-3). 격리 자체(공유 DB · redis · 데몬 도달)는 소스상 막혀 있다 — 2절.

## 2. 확인한 것(결함 아님)

- design 인용 줄은 맞다: `cli/config_manager.py:69-70`(CONFIG_DIR · CONFIG_FILE), `:111-114`(SCIP 기본 false), `:354-401`(load_config 의 로컬 .env 조건), `core/__init__.py:164 · 168-180`(백엔드 선택 · `Using KùzuDB (explicit)` 로그 `:179`).
- HOME: `Path.home()` 는 `$HOME` 을 쓴다(설정돼 있으면 passwd 조회 없음). 실측: 빈 HOME 으로 띄운 cgc venv python 에서 tree-sitter 캐시 경로가 `$HOME/.cache/...` 로 나왔다. 래퍼 안 `/home/daniel` 은 bwrap 이 만든 중간 디렉터리 뿐이고 `--remount-ro /` 라 거기 쓰기도 EROFS 다 — HOME 이 새도 진짜 `~/.codegraphcontext` 에 닿지 않는다.
- FalkorDB/redis: `DEFAULT_DATABASE`/`CGC_RUNTIME_DB_TYPE=kuzudb` 명시면 `core/__init__.py:168-180` 에서 바로 Kùzu 로 가고 `redislite` · `falkor_worker` 경로를 안 탄다. TCP 6379 · 추상 소켓은 `--unshare-all` 의 netns 로, unix 소켓 파일은 바인드 안 함으로 막힌다.
- 데몬 · watcher: index 경로의 watcher 는 `ENABLE_AUTO_WATCH=true` 일 때만(`cli/cli_helpers.py` index_helper 끝부분), 기본 false. index 경로의 subprocess 는 `git rev-parse` 하나뿐(P3-4). Kùzu extension INSTALL/LOAD 0.
- Go 시험 파일: `IGNORE_TEST_FILES` 는 설정 키만 있고 어디서도 읽지 않는다(`rg` 0) → `_test.go` 색인됨. 빌드 태그는 tree-sitter 가 모르므로 모든 태그 파일이 색인된다(v3 「구성 밖」 규칙으로 처리 가능).
- 무시 규칙: base `8d49705f9` 의 `.go` 2,706 개(시험 1,614) 중 cgc 기본 패턴(`tools/indexing/constants.py`) · 전역 `.cgcignore` · 저장소의 **추적되는** `.cgcignore`(b12669558) · `.gitignore` 에 걸리는 것은 0 개(경로 대조 실측).
- Go 이름 규칙(D9 「실측해 하네스 주석에」 의 사전 답): Function 노드 `name` 은 메서드 이름만, 수신자는 `receiver_type`/`class_context` 에 `*` 를 뗀 타입 문자열(제네릭이면 `Foo[T]`) — `tools/languages/go.py` `_find_functions` · `_extract_receiver`. 함수 리터럴은 노드가 없고 그 안의 호출은 감싼 FuncDecl 로 귀속(`_get_parent_context`) — 정답 D3 규칙과 같다. 패키지 수준 호출은 호출자가 File 노드(줄 없음)이고 CALLS 엣지에 호출 줄 `line_number` 가 있다 — 그래서 정규화는 **엣지의 호출 줄**로 해야 `<pkg>.init` 에 맞는다(P1-2 수리에 포함).

## 3. 발견

### B1 [BLOCKER] D8 래퍼 안에서 Go 파서를 못 얻는다 — tree-sitter-language-pack 1.28.1 은 문법을 실행 중에 GitHub 에서 내려받는다
- 위치: design v4 근거 121행 「네트워크를 쓰는 코드는 `bundle_registry` · `registry_commands` · `viz/server` 뿐(`requests` grep)」, D8 env · 단언.
- 근거: cgc 는 `utils/tree_sitter_manager.py` 에서 `tree_sitter_language_pack.get_language(...)` 를 부른다. 이 패키지(1.28.1)의 `_native.abi3.so`(5.9 MB, Rust)는 문법 번들을 `$HOME/.cache/tree-sitter-language-pack/v1.28.1/` 로 받아 푼다(`api.py` `download` · `cache_dir`, 바이너리 문자열 `downloading parser bundle`, `Failed to fetch manifest from https://github.com/...`). Python `requests` grep 으로는 안 보인다. 대체 경로 `tree_sitter_languages` 는 venv 에 없다.
- 실측(scratchpad, bwrap `--unshare-all`, 빈 HOME, cgc 모듈 import 0):
  - `get_language('python')` · `get_language('go')` → 둘 다 `DownloadError … Failed to fetch manifest from https://github.com/xberg-io/tree-sitter-language-pack/releases/download/v1.28.1/parsers.json: … Temporary failure in name resolution`. 빈 HOME 에 `.cache/.../.download.lock` 만 생김.
  - 호스트 캐시(`~/.cache/tree-sitter-language-pack/v1.28.1/`, 2026-12-03 21:24, `manifest.json` + `bundles/linux-x86_64-…tar.zst` 23,711,048 B, `libs/` 에 go 없음)에서 `manifest.json` 과 번들만 **복사**해 넣으면 같은 래퍼에서 `OK python` · `OK go`, `libs/libtree_sitter_go.so` 가 풀림.
- 시나리오: `tree_sitter_manager._load_tree_sitter_dependencies` 가 ImportError 를 내고 Go 파서 초기화가 실패하면 `graph_builder.get_parser` 가 경고 뒤 None(`tools/graph_builder.py:143-148`) → `.go` 가 「no parser」 로 건너뛰어진다. 운이 좋으면 D9 파일 수 대조가 0 대 2,706 으로 잡아 「측정 불가」 로 끝나고(측정 한 판 낭비), 운이 나쁘면 구현자가 막힌 자리를 풀려고 래퍼에 네트워크나 호스트 `~/.cache` 쓰기를 여는 쪽으로 간다 — 둘 다 v4 가 원하는 결과가 아니다.
- 수리:
  1. 래퍼 밖 단계(V6 목록에 추가)로 `~/.cache/tree-sitter-language-pack/v1.28.1/{manifest.json,bundles/*.tar.zst}` 를 `$ISO/cgc/home/.cache/tree-sitter-language-pack/v1.28.1/` 로 **복사**한다(바인드 아님 — 풀기가 `libs/` 와 `.download.lock` 을 쓴다). 원본 · 사본 sha256 을 `cgc-pre.txt` 에 적는다. 새 다운로드 0, 호스트 캐시 무변경.
  2. D8 단언에 「래퍼 안 오프라인 `get_language('go')` 성공 + `libs/libtree_sitter_go.so` 생성」 을 cgc 색인 **전에** 넣는다.
  3. 근거 121행을 「Python `requests` 외에 네이티브 확장이 문법을 내려받는다(래퍼 netns 가 막음 — 미리 채운 캐시로 대체)」 로 고친다. 번들 출처(누가 12-03 에 받았는지 미확인 · 패키지의 sha256 대조에 기댐)를 위험에 한 줄 적는다.

### P1-1 [P1] D9 완료 판정(「Go 파일 노드 수 ≈ `.go` 수, 1 %」)은 파싱 실패와 엣지 유실을 통과시킨다
- 위치: design D9 완료 판정 143-146행, D11 기준 4.
- 근거:
  - 파싱이 실패한 파일도 File 노드는 생긴다: `tools/indexing/pipeline.py:186-197` — `error` 가 있고 `unsupported` 가 아니면 `add_minimal_file_node`. 파서 예외는 `tools/graph_builder.py:527-535` 에서 `parse_failed` 딕트로 바뀐다. → 모든 Go 파일이 파싱 실패여도 File 노드 수는 맞는다(전칭 판정이 빈 내용에 통과하는 모양).
  - CALLS 쓰기는 배치 단위로 조용히 버려질 수 있다: `tools/indexing/persistence/writer.py` `_write_batch` 의 `if _is_binder_exception(e): continue`(1080-1086 부근) — 파일 수는 그대로다.
  - 1 % 는 2,706 중 27 파일까지 허용하는데, 빠진 파일이 표본 함수나 정답 호출자 파일이면 재현율이 직접 깎인다. 1 % 는 판정에 닿는 파일을 겨냥하지 않는다.
- 수리(전부 색인 직후 · 질의 전 · 결과 기록):
  1. `cgc index` 요약표(`cli_helpers.py` `_print_index_execution_summary`)의 Function nodes · CALLS edges · parse failure 수와 `… file(s) failed to parse` 경고 줄을 원문으로 남긴다. Go 파싱 실패 0 이 아니면 「미완료」.
  2. **관련 파일 0 누락:** 표본 40 함수의 정의 파일과 판정 칸 정답 호출자 파일 전부에 대해, 그 파일의 정답 FuncDecl 수(`funcs.jsonl`)와 그 파일 경로의 Function 노드 수가 같아야 한다(다르면 「미완료」). 전체 저장소는 같은 대조를 참고 수치로.
  3. `CALLS ∪ HEURISTIC_CALLS` 총수 > 0, 그리고 양성 대조 엣지 3 개(같은 패키지 직접 호출 · 패키지 간 호출 · 시험 파일 호출, 정답에서 미리 골라 고정)가 그래프에 있어야 한다.
  4. 파일 수 대조는 남기되 분모를 「`.go` 2,706(무시 규칙 적용 뒤, 이 리뷰 실측 0 제외)」 로 적는다 — 「`IGNORE_DIRS` 적용 뒤」 는 실제 규칙(기본 패턴 + 전역 · 저장소 `.cgcignore` + `.gitignore`, `tools/indexing/discovery.py:86-146`)과 다르다.

### P1-2 [P1] 질의 면과 엣지 등급이 고정되지 않았다 — D9 「출처 등급 없음」 은 사실이 아니고, 남은 선택지가 정밀도 기준의 칼날 위에 있다
- 위치: design D9 질의 147행(「`cgc query` 또는 `analyze callers` — 둘 중 파일 · 줄을 돌려주는 쪽」, 「출처 등급이 없으므로 … 기록」), D11 기준 2.
- 근거:
  - CGC 엣지에는 등급이 있다: `tools/indexing/resolution/calls.py:29-50` 의 `resolution_tier` 1 ~ 9 · `confidence` · `confidence_label`(EXTRACTED/INFERRED/AMBIGUOUS). tier ≥ 8 은 **다른 관계 이름** `HEURISTIC_CALLS` 로 쓰인다(`writer.py:943-949`; tier 8 = 「여러 후보 중 사전순 첫째」, tier 9 = 「같은 파일 대체」). 「모든 엣지를 tree-sitter 이름 해소로 기록」 하면 이 구분이 판정에서 사라지고, 질의 Cypher 가 `[:CALLS]` 만 쓰느냐 `[:CALLS|HEURISTIC_CALLS]` 를 쓰느냐가 구현자 손에 남는다. Gortex 정밀도 0.892 는 이미 알려져 있으므로 이 선택 하나가 기준 2 의 결과를 정할 수 있다 — 사후 조정 위험.
  - `cgc analyze callers` 는 측정에 못 쓴다: `tools/code_finder.py:713-747` — 대상은 `{name, path}` 로만 고르고(줄 없음 → 같은 파일의 동명 메서드가 합쳐짐), `path` 를 절대경로로 바꾸지 않으며(callees 쪽 `:778` 은 바꿈, 그래프는 절대경로 저장 `cli_helpers.py:328-332`), **결과가 비면 조용히 이름만으로 저장소 전체를 다시 묻는다(`:730-747`)**. D4 는 정적 호출자 0 인 함수를 일부러 표본에 남기므로, 그 함수들에서 남의 동명 함수 호출자가 대량으로 쏟아진다. 출력도 Rich 표다(JSON 없음).
  - `cgc query` 의 stdout 은 그대로 파싱하면 깨진다: `cli_helpers.py:609` `console.print(json.dumps(records, indent=2))`. 실측(cgc venv 의 rich, 파이프): 긴 경로 문자열 **안에** 줄바꿈이 들어가고(80 열 접기), `[bold]` 같은 대괄호 토막은 마크업으로 지워진다. 앞에 「Resolving context…」 · 「Using database…」 줄도 같은 stdout 에 나온다. `COLUMNS=100000` 이면 접기는 사라지나 마크업 삭제는 남는다(실측).
  - 이름 정규화: 그래프 경로는 절대경로라 `metrics.normalize` 의 저장소 상대 경로와 맞추려면 접두사를 떼야 한다. 떼기에 실패하면 모든 출력이 `norm_fail` → 정밀도 분모에서 빠진다(P2-2 와 연결).
- 수리: CGC 첫 질의 **전에** `measure/plan-cgc.md` 를 커밋해(v3 `plan.md` 와 같은 지위) 아래를 고정한다.
  1. 원칙 「에이전트가 보는 면」: Gortex 는 `get_callers` 기본 출력(references 포함)으로 판정했으니, CGC 도 그 도구가 기본으로 보여 주는 집합 = `CALLS ∪ HEURISTIC_CALLS`(`analyze callers` · MCP 가 둘 다 씀)를 판정 칸으로 한다. `CALLS` 만 · tier ≤ 7 만은 민감도로 같이 낸다.
  2. 질의는 대상 노드를 `path`(절대) + `line_number`(정의 줄)로 고르는 Cypher: `MATCH (c)-[r:CALLS|HEURISTIC_CALLS]->(t:Function) WHERE t.path = … AND t.line_number = … RETURN label(c), c.name, c.path, c.line_number, r.line_number, label(r), r.resolution_tier, r.confidence, r.confidence_label`. 대상이 0 개 또는 2 개 이상이면 「노드 없음/모호」 로 적고 정답은 FN.
  3. 정규화는 `(caller 파일, r.line_number = 호출 줄)` 로 한다(File 호출자 · `<pkg>.init` 처리). 경로 접두사 `$ISO/cgc/snap/TossOS/` 떼기를 하네스에 두고, 떼기 실패 수를 따로 센다.
  4. 읽기 경로는 둘 중 하나로 고정: (a) 래퍼 안에서 cgc venv python 으로 `kuzu.Database(<db>, read_only=True)` 를 직접 열어 행을 JSON 으로 쓰는 하네스(Rich 우회, cgc 가 쓴 DB 만 읽음), 또는 (b) `cgc query` + `COLUMNS=100000` + 마지막 JSON 블록만 파싱 + 같은 조건의 `count(*)` 질의와 행 수 대조. (a) 를 권한다.

### P1-3 [P1] D11 판정은 질문의 절반에만 답하고, 결과 문구가 v3 증거와 어긋날 수 있다
- 위치: design D11 153-162행.
- 근거:
  - 기준 1(재현율 Gortex ≥ CGC)은 기준 3 에 포함된다. Gortex 는 257 중 256 을 찾았으므로 「CGC 가 놓치고 Gortex 가 찾은 엣지 ≥ 10」 이면 CGC TP ≤ 247 < 256 이 자동이다. 기준 1 은 CGC 가 257/257 일 때만 갈린다 — 사실상 장식이다.
  - 실제 판정은 「CGC 가 Gortex 찾은 정적 엣지 ≥ 10 개(피호출 ≥ 3)를 놓침」 AND 「CGC 정밀도 ≤ 0.892」 AND 완료다. 이 둘은 「Gortex 가 CGC 보다 나은가」 에 대한 답이다.
  - 그러나 결과 문구 「대체 change 를 열 가치 있음」 은 슬롯의 가치에 대한 주장이다. 이 슬롯(SDD 4단계 「관련 문맥 · 누락 후보」)의 일은 3단계 CodeGraph 가 못 본 것을 더하는 것이고, WORKFLOW 의 CGC 가치 척도(유효 포착 2/56)도 그 기준이다. v3 는 Gortex 가 CodeGraph 위에 더한 정적 엣지가 4 개 · 피호출 1 개임을 이미 보였다. 그러니 CGC 가 약하면 D11 은 「대체 change 를 열 가치 있음」 을 내고, 같은 보고서의 참고 칸은 「슬롯 기여 낮음」 을 말하게 된다. 이번 정정의 반대 방향 오류다(기준선을 질문에 맞추는 것은 맞지만, 판정 문구가 결정 선택지를 대신 고르면 안 됨).
- 수리: D11 을 두 축의 사전 등록 표로 바꾼다(CGC 측정 전 고정).
  - 축 A(사용자 원문 질문 — 「CGC 대신 Gortex」): 지금의 기준 2 · 3 · 4(기준 1 은 지우거나 「기준 3 에 포함됨」 으로 적음). 결과는 「Gortex ≥ CGC / Gortex < CGC / 측정 불가」 만 말한다.
  - 축 B(슬롯 기여 — 대체할 만한가): 각 도구가 CodeGraph 1.6.7 위에 더한 정적 정답 엣지 수 · 피호출 수(D7 V5 와 같은 문턱 ≥ 10 · ≥ 3). Gortex 는 이미 4 · 1.
  - 결과 → 선택지 대응을 미리 적는다. 예: A=나음 & B(Gortex)=충족 → 「대체 change 를 열 가치 있음」; A=나음 & B 둘 다 미달 → 「Gortex 가 CGC 보다 낫지만 둘 다 CodeGraph 위 기여가 낮음 — 대체보다 CGC 무대체 은퇴 쪽 근거」; A=못함 → 「대체 이득 없음」. 최종 결정은 사용자.

### P2-1 [P2] Kùzu DB 경로 변수는 `KUZUDB_PATH` 가 아니라 `CGC_RUNTIME_DB_PATH`(또는 전역 옵션 `--db-path`)다
- 위치: D8 env 129행(「Kùzu DB 경로 변수는 소스에서 이름을 찾아」).
- 근거: CLI 는 `get_database_manager(db_path=runtime_path or ctx.db_path)`(`cli/cli_helpers.py:170-171`, `runtime_path = os.getenv("CGC_RUNTIME_DB_PATH")`). 전역 모드 `ctx.db_path` 는 항상 채워진다(`config_manager.py:1146-1152` → `_default_global_db_path` `:870-895`, 첫 줄이 `CGC_RUNTIME_DB_PATH`, 없으면 `CONFIG_DIR/global/db/kuzudb`). `KUZUDB_PATH` 는 `db_path` 인자가 None 일 때만 읽히므로(`core/database_embedded_kuzu.py:187-190`) CLI 경로에선 무시된다. `--db-path` 는 `cli/main.py:3596` 에서 같은 변수를 세운다.
- 영향: `KUZUDB_PATH` 만 넣어도 DB 는 `$ISO/cgc/home/.codegraphcontext/global/db/kuzudb` 로 가므로 누출은 아니다. 다만 「명시했다」 는 기록이 거짓이 되고, 경로가 공유 DB 와 같은 상대 모양(`.codegraphcontext/global/db/…`)이라 사후 점검 grep 이 헷갈린다.
- 수리: env 에 `CGC_RUNTIME_DB_PATH=$ISO/cgc/db/kuzudb`(HOME 밖, `$ISO/cgc/` 아래)를 넣고 인용을 위 줄로 바꾼다. 단언: 색인 로그 `Initializing KùzuDB at <그 경로>` 원문 + 그 경로 생성 + `$ISO/cgc/home/.codegraphcontext/global/db` 부재.

### P2-2 [P2] 어느 Go 패키지에도 없는 `.go` 61 개의 출력이 「구성 밖」 이 아니라 「정규화 실패」 로 분류된다. 대량 정규화 실패에 대한 「측정 불가」 문턱도 없다
- 위치: D9 이름 정규화 148행 · D10, `_harness/metrics.py:71-91`.
- 근거(실측, base 2,706 개 대 `/home/daniel/a227-gortex/answers/A`): 정답 함수 파일 2,450 + `out_of_config` 195(빌드 태그만, `internal` 178 · `cmd` 12 · `tools` 5) 밖의 `.go` 가 61 개다. 37 개는 `openspec/changes/archive/**`(그중 33 개는 `_`/`.` 디렉터리 — 예: `…a112…/analysis/review-8.5-2026-10/_codex-r2/A-no-record.go` 같은 **생산 함수 변이 사본**), 24 개는 함수 없는 파일(`internal/console/templates*.go` 등). `go list` 는 이들을 안 보지만 cgc 는 전부 색인하고 동명 함수로 호출을 잇는다. `normalize` 는 `by_file` 에 없으면 `norm_fail` 을 돌려준다(`out_of_config` 에 없으므로). v3 에선 Gortex · CodeGraph 판정 칸 `norm_fail` 이 0 이라 드러나지 않았다.
- 영향: 변이 사본에서 나온 호출자는 「설명되는 구성 밖」 인데 「정규화 실패」 로 집계돼 보고가 틀어진다. 반대로 경로 떼기 결함처럼 정규화가 대량으로 실패하면 출력이 정밀도 분모에서 빠져 CGC 정밀도가 높게(또는 None) 나오고, 기준 2(Gortex 0.892 ≥ CGC)를 하네스 결함이 정한다.
- 수리: (1) 「go list 패키지 밖 `.go`」 목록(위 61 개, 계산식과 함께)을 `out_of_config` 에 더하거나 별도 범주 `not_in_package` 로 「구성 밖」 처리 — **CGC 측정 전에** 하네스에 넣고 v3 수치가 바뀌지 않음(0 건)을 다시 돌려 확인. (2) V5 의 5 % 규칙과 같은 꼴로 「판정 칸 CGC 원출력 중 `norm_fail` 비율 > 5 % 이면 측정 불가」 를 D11 에 넣고, `precision_normfail_as_fp` 를 같이 낸다.

### P2-3 [P2] 기준선의 판 · 설정 출처가 적혀 있지 않다 — 0.6.13 은 TossOS 가 CGC 를 쓰던 때의 판이 아니다
- 위치: v4 근거 116-118행, D9 「TossOS 가 CGC 를 쓰던 모드가 그것이다」.
- 근거: `codegraphcontext-0.6.13.dist-info` · `ladybug` 설치 시각 2026-12-03 21:20, tree-sitter 캐시 12-03 21:24 — CGC 가 멈춘 12-02 **뒤**다(다른 프로젝트 세션의 업그레이드로 보임, 주체 미확인). 공유 영역에는 WORKFLOW(12-02 기준)에 없는 것도 있다: `~/.codegraphcontext/.env.bak-2026-12-03`, `db/relate/` · `global/db/relate/`, 실행 중 `relate` 프로세스(약 40 시간) · `redis-server`(약 3.5 일). 공유 `.env` 의 비비밀 설정(`ENABLE_INHERIT_RESOLVE`, `SKIP_EXTERNAL_RESOLUTION`, `INDEX_VARIABLES` 등 — 호출 해소에 영향)은 안 읽었으므로 모른다.
- 영향: 보고가 「CGC 의 성능」 이라 쓰면 「TossOS 가 쓰던 CGC」 로 읽힌다. 실제로 재는 것은 「0.6.13 기본 설정」 이다.
- 수리: 보고서 · D11 질문 문장에 「CGC 0.6.13(2026-12-03 설치) · 기본 설정 · tree-sitter 모드」 를 적고, 「TossOS 사용 당시 판 · 설정과 같다는 증거 없음」 을 위험에 둔다. 설정 키 이름 대조가 필요하면 사람이 `grep -oE '^[A-Z_]+=' ~/.codegraphcontext/.env`(값 없음)를 돌리게 할지 사용자에게 묻는다 — 에이전트는 열지 않는다. WORKFLOW 「현재 상태」 가 12-03 이후 변화를 반영하지 않는다는 점도 보고에 한 줄.

### P2-4 [P2] Gortex 정밀도 값(0.892 대 calls 만 1.000)과 CGC 쪽 짝을 함께 고정하지 않으면 기준 2 가 비대칭이다
- 위치: D11 154행 · 기준 2, report 19행.
- 근거: Gortex FP 31 은 전부 `kind: references`(get_callers 가 같이 주는 참조)다. D11 은 0.892 를 박았지만, CGC 쪽에서 무엇을 세는지는 P1-2 대로 아직 열려 있다. 짝이 안 맞으면(예: Gortex 는 references 포함, CGC 는 tier ≤ 7 만) 기준 2 는 도구가 아니라 셈법을 비교한다.
- 수리: P1-2 의 「에이전트가 보는 면」 원칙으로 짝을 명시한다 — 판정은 Gortex 0.892(references 포함) 대 CGC `CALLS ∪ HEURISTIC_CALLS`. 민감도 표로 「Gortex calls 만 1.000 대 CGC CALLS 만」 을 같이 내고, 두 셈법에서 판정이 뒤집히면 보고서 머리에 「판정이 셈법에 민감함」 이라고 적는다(판정 자체는 사전 등록 값으로).

### P2-5 [P2] 공유 DB 메타데이터 비교의 멈춤 조건이 무관한 프로세스에 인질로 잡힌다
- 위치: D8 135-138행, D11 기준 4, v4 위험 167행.
- 근거: 공유 영역에는 지금 살아 있는 쓰기 주체가 둘이다(`redis-server` — RDB 를 `global/db/temp-*.rdb` · `falkordb` 로 저장, `relate` — `db/relate/wal`). `pgrep -af 'cgc|codegraphcontext'` 는 이 둘에 걸린다(실측: `redis-server`, `relate`, 그리고 pgrep 을 띄운 셸 자신). 2026-12-04 이후 메타데이터 변화는 0 이었지만(실측 13:59), redis 백그라운드 저장 한 번이면 「차이 → 멈춤 → 판정 보류」 가 된다. 반면 격리의 진짜 증거는 구조(래퍼 안 `test ! -e /home/daniel/.codegraphcontext` + `--remount-ro /`)다.
- 수리: (1) 구조 단언을 기준 4 의 1차 증거로 둔다. (2) 메타데이터 비교는 변화가 있으면 「경로 · 크기 · mtime 과 그 시각에 살아 있던 프로세스(pid · comm · etimes, cmdline 은 남기지 않음 — 비밀 노출 회피)」 를 기록하고, **cgc 래퍼 실행 시간 창 밖**이거나 redis/relate 소유 파일이면 설명됨으로 처리한다. 창 안의 설명 안 되는 변화만 멈춤. (3) `pgrep` 은 자기 셸을 빼도록 `pgrep -f '^(/[^ ]*/)?(cgc|codegraphcontext)( |$)'` 처럼 실행 파일 이름에 고정한다.

### P3
- **P3-1 python 심링크 사슬.** 「심링크를 따라간 실제 경로만 바인드」 하면 cgc 가 안 뜬다. `bin/python` → `…/uv/python/cpython-3.14-linux-x86_64-gnu/bin/python3.14`(**중간 심링크**) → `cpython-3.14.5-…`, `pyvenv.cfg` 의 `home` 도 중간 심링크를 가리킨다. 실측: 실제 경로만 바인드 → `env: '…/codegraphcontext/bin/python': No such file or directory`(rc 127). `--symlink <실제> <중간 경로>` 를 더하면 뜸. 수리: D8 에 그 `--symlink` 한 줄을 적는다.
- **P3-2 base 경로 오기.** D8 130행 `analysis/base-commit.txt` 는 없다. 실제는 change 루트의 `base-commit.txt`(`8d49705f9842212ed862791999d2a059a04e6ae4`).
- **P3-3 사본 쓰기 인용 오기.** v4 위험 166행 `cli/project_config.py:37-40` 은 `prompt` 명령만 쓰고(`cli/main.py:630-693`) index 경로는 안 탄다. 사본에 쓸 수 있는 것은 `.cgcignore` 자동 생성(`core/cgcignore.py:93-100`, `build_ignore_spec` `:276-278`)인데, base 에 추적되는 `.cgcignore` 가 이미 있어 생기지 않는다(그 파일이 쓰임 — 2절). 수리: 인용을 고치고, 사후에 사본 `git archive` 대비 차이 목록을 기록.
- **P3-4 git 하위 프로세스.** 색인이 `git rev-parse HEAD` 를 사본 cwd 에서 부른다(`utils/git_utils.py:19-23`, `writer.py:284`). 래퍼 안이라 해는 없지만 env 에 `GIT_CEILING_DIRECTORIES=$ISO/cgc/snap GIT_CONFIG_NOSYSTEM=1` 를 넣어 위로 올라가 `.git` 을 찾지 않게 한다(v3 가 `$ISO/snap` 에 git init 을 했으므로 경로가 겹치면 엉뚱한 HEAD 를 읽을 수 있음).
- **P3-5 방어용 env 와 cwd.** `ENABLE_AUTO_WATCH=false`, `CGC_IGNORE_PROJECT_ENV=1`(`config_manager.py:425-429`), `CGC_EMBEDDED_BUFFER_POOL_MB` 고정값(미설정이면 실행 순간 가용 메모리의 절반 · 최대 4 GiB — `core/database_embedded_kuzu.py:90-123`, RSS 비교가 흔들리고 운영 엔진 컨테이너가 같은 호스트에서 돈다). cwd 는 빈 디렉터리로 — `_load_credentials` 가 cwd 의 `mcp.json` 을 조건 없이 읽는다(`cli/main.py:342-357`).
- **P3-6 WORKFLOW 예외 명시.** WORKFLOW 는 「`codegraphcontext` 명령은 직접 실행 · 설치하지 않는다」 · 「에이전트는 `~/.codegraphcontext` · redis · cgc 프로세스를 건드리지 않는다」 고 한다. D8 은 공유 DB 줄만 인용한다. 사용자 「1번으로 진행해」(cgc 실행 승인)가 **이 래퍼 안 실행에 한한 예외**임을 D8 에 그 두 줄과 함께 적는다. B1 수리의 캐시 복사가 「설치」 가 아님(새 다운로드 0, 기존 캐시 사본)도 같이.
- **P3-7 질의 비용 · 잠금.** `cgc query` 는 호출마다 서비스를 다시 띄우고 Kùzu 를 쓰기 모드로 연다(`cli_helpers.py:596-603`, Kùzu 는 읽기 세션 인자 없음). 순차로만 부르고 병렬 금지를 하네스에 적는다(P1-2 (a) 경로면 해당 없음).

## 4. v3 · 안전 규칙과의 충돌

- 안전 불변식(주문 · 계좌 · 운영 경로)과의 충돌 없음 — cgc 는 사본만 읽는다. 다만 운영 엔진(`tossos-tossos-1`)이 같은 호스트에서 돌고 있으므로 메모리 상한(P3-5)을 둔다.
- v3 D1 · V6 과 충돌은 없고, 추가가 필요하다: 래퍼 밖 단계 「tree-sitter 캐시 복사」(B1)를 V6 쓸기 목록 · 허용 쓰기에 넣는다.
- v3 판정 칸 · 정답 · 표본은 그대로 재사용 가능하다. 단 P2-2 의 하네스 변경은 v3 수치 불변을 다시 돌려 보인 뒤에만.

## 5. 다음 한 걸음

Manager 가 design v4 를 B1 · P1-1 ~ P1-3 대로 고치고(문서 · `plan-cgc.md`), B1 의 오프라인 `get_language('go')` 단언을 smoke 맨 앞에 둔 뒤 r2 를 받는다.
