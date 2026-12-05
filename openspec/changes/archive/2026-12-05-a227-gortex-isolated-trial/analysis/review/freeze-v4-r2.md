# a227 v5(W1 ~ W9) freeze 적대 리뷰 r2 — 최종 라운드 (읽기 전용)

대상: `/home/daniel/tossos-work/a227` HEAD `3bfdf9d47`. 범위: design 「v4 — CGC 기준선 확장」 D8 ~ D11 과 그것을 덮는 「v4 freeze r1 처분」 W1 ~ W9, tasks 6, `analysis/review/freeze-v4-r1.md`, `_harness/metrics.py`, `measure/plan.md`, `report.md`.
방법: 설치된 cgc 0.6.13 소스(`~/.local/share/uv/tools/codegraphcontext/lib/python3.14/site-packages/codegraphcontext/`, 아래 경로는 이 기준 상대)를 읽음. **cgc 실행 0, `codegraphcontext` 모듈 import 0, `~/.codegraphcontext` 안 파일 열기 0**, docker · redis 조작 0, 설치 · 다운로드 0.
실험은 모두 scratchpad 안 `bwrap --unshare-all`(네트워크 없음) 에서 cgc venv python(`-I`, `env -i`)으로 `kuzu` · `tree_sitter` · `tree_sitter_language_pack` 만 import 해 돌림. 호스트 문법 캐시(`~/.cache/tree-sitter-language-pack/v1.28.1/`)는 **읽어서 scratchpad 로 복사만** 함. 측정 사본은 `git archive 8d49705f9…` 를 scratchpad 에 풂.

## 1. 판정

**BLOCKER 0 · P1 3 · P2 6 · P3 10.**
W3(읽기 경로 · Cypher)는 실측으로 맞다. 그러나 셋이 남는다.
- W1 대로 캐시를 복사하면 지금 umask(0002)에서 문법 로드가 **결정적으로 실패**한다(N1).
- W6 축 B 는 이 표본에서 **어떤 도구도 넘을 수 없다**(상한 4 엣지 · 피호출 1). 결과표는 측정 전에 이미 정해져 있다(N2).
- W2.2 의 「정답 FuncDecl 수(funcs.jsonl)」 를 글자 그대로 세면, 정상 색인에서도 「미완료」 가 난다(N3).

셋 다 문서 수리로 닫힌다. 아래 수리 문구를 그대로 옮기면 재리뷰 없이 진행할 수 있게 썼다.

## 2. r1 처분 대조

| r1 | 처분 | 판정 | 근거 |
|---|---|---|---|
| B1 문법 다운로드 | W1 | **부분** | 방향(복사 · 오프라인 단언 · 네트워크로 풀지 않음)은 맞다. 다만 복사 절차에 권한이 빠져 smoke 가 반드시 멈춘다 → N1(P1) |
| P1-1 완료 판정 | W2 | **부분** | W2.1 · W2.3 · W2.4 는 맞다. W2.2 의 셈 정의가 모호해 오판이 난다 → N3(P1). 실패 방향 문제 → N4(P2) |
| P1-2 질의 면 · 등급 | W3 | **해소** | 3절 실측. 남은 것은 P3(N10 · N11 · N12) |
| P1-3 두 축 | W6 | **부분** | 축 A 는 질문에 답한다. 축 B 는 공집합 판정이다 → N2(P1). 축 A 이분법 → N8(P2) |
| P2-1 DB 경로 변수 | W4 | **부분** | `CGC_RUNTIME_DB_PATH` 는 맞다. 그러나 그 단언으로 쓴 로그 줄이 기본 실행에서 출력되지 않는다 → N5(P2) |
| P2-2 패키지 밖 61 | W5 | **부분** | 범주 · 5 % 문턱은 들어갔다. 편향 민감도가 없고, 라벨 · 수치가 사실과 다르다 → N7(P2) · N15(P3). prefix 떼기 실패 경로가 문턱을 우회한다 → N9(P2) |
| P2-3 판 · 설정 표기 | W8 | 해소 | — |
| P2-4 셈법 짝 | W3.1 | 해소 | 민감도 하나가 중복이다 → N10(P3) |
| P2-5 공유 영역 인질 | W7 | **부분** | 구조 단언이 1차가 된 것은 맞다. 그러나 `pgrep` 패턴이 실제 cgc 프로세스를 못 잡아 2차 대조가 공집합이 된다 → N6(P2) |
| P3-1 python 심링크 | W7 | 해소 | `--symlink <실제> <중간>` 은 bwrap 인자 순서(SRC DEST)와 맞다 |
| P3-2 base 경로 | W9 | 해소 | D8 130행 원문은 남아 있지만 W 우선 조항이 덮는다 |
| P3-3 사본 쓰기 인용 | W9 | 해소 | — |
| P3-4 git 상향 탐색 | W4 | 해소 | `GIT_CEILING_DIRECTORIES=$ISO/cgc/snap` 이면 `$ISO/cgc/snap/TossOS/.git` 만 보고 멈춤 |
| P3-5 방어 env · cwd | W4 | 해소 | 4절. 버퍼 풀 크기 위험 → N18(P3) |
| P3-6 WORKFLOW 예외 | W7 | 해소 | — |
| P3-7 질의 잠금 | W9 | 해소 | W3 읽기 전용 경로로 해당 없음 |

## 3. 확인한 것(결함 아님 — 실측 · 소스)

### W3 읽기 경로(실측, kuzu 0.11.3, bwrap 안)
cgc 와 같은 모양의 스키마를 만들었다: `CREATE REL TABLE GROUP CALLS/HEURISTIC_CALLS (FROM Function TO Function, FROM File TO Function, FROM Variable TO Function, …)` — `core/database_embedded_kuzu.py` 의 `_initialize_schema` 가 `use_group=True` 로 이렇게 만든다. 결과:
- `kuzu.Database(p, read_only=True, buffer_pool_size=…)` 로 열린다. 쓰기는 `Cannot execute write operations in a read-only database!` 로 거절된다. 비정상 종료로 `.wal` 이 남은 DB 도 read_only 로 열리고 행이 다 보인다.
- W3.3 질의 원문(`MATCH (c)-[r:CALLS|HEURISTIC_CALLS]->(t:Function) WHERE t.path=$p AND t.line_number=$l RETURN label(c), c.name, c.path, c.line_number, r.line_number, label(r), r.resolution_tier, r.confidence, r.confidence_label`)이 binder 오류 없이 돈다.
  - `label(r)` 는 그룹 이름 `CALLS` / `HEURISTIC_CALLS` 를 준다(하위 표 이름이 아님).
  - File 호출자의 `c.line_number` 는 `null` 이다(오류 아님).
  - 호출자 라벨로 `Function` · `File` · `Variable` 이 섞여 나온다.
- 속성 이름은 스키마와 맞다. Function: `path` · `line_number`. CALLS: `line_number` · `resolution_tier` · `confidence` · `confidence_label`.

### 대상 노드 선택(path + line)
- 경로: 저장 경로는 `_normalize_path` = `Path(p).resolve().as_posix()` 다(`tools/indexing/persistence/writer.py:43-50`, `add_file_to_graph` 320행, 함수 행 `row["path"] = file_path_str` 462행). 래퍼 안 절대 · resolve 된 경로다. `/home/daniel/a227-gortex` 는 심링크 성분이 없다(`readlink -f` 동일).
- 줄: `line_number = func_node.start_point[0] + 1` 이다(`tools/languages/go.py:308`, 1 기준, `func` 키워드 줄 — 앞 주석 미포함). 정답 `start` = `fset.Position(d.Pos()).Line`(`_harness/answers.go:302`)도 같은 줄이다.
- 노드 키: Function 은 `name, path, line_number, occurrence_index` 로 uid 를 만든다(`database_embedded_kuzu.py:775-777`). 같은 파일에 같은 이름의 메서드가 여럿 있어도 노드가 갈라진다.
- **cgc 와 같은 질의로 데운 실측:**
  - 방법: cgc 의 `GO_QUERIES['functions']`(`go.py:9-20`)를 같은 tree-sitter-go(1.28.1 번들)로 돌려, `_find_functions` 의 「이름 있는 함수 노드」 규칙으로 정의 줄 집합을 냈다.
  - 결과: base 의 `.go` 2,706 개 전부에서 ERROR 노드 0 이다. 정답이 있는 2,450 파일 **전부**에서 정의 줄 집합이 정답과 **같다**(정답 쪽은 N3 의 올바른 정의).
  - 따라서 판정 칸 표본 40 의 (path, line) 선택은 노드를 정확히 1 개 고른다. 단 이것은 파서 단계까지의 예측이다(쓰기 단계 유실은 W2.2 가 잡는다).
- 인터페이스 메서드는 Function 노드가 되지 않는다. writer 의 `item_mappings` 는 `functions` 목록만 Function 으로 쓰고(`writer.py:410-427`), `_find_interfaces` 의 `methods` 는 쓰이지 않는다.

### W4 env 이름(소스)
- `CGC_EMBEDDED_BUFFER_POOL_MB`: `os.getenv` 로 직접 읽는다(`database_embedded_kuzu.py:102`). 정수 MiB 이고 `0` 이면 라이브러리 기본(시스템 메모리의 약 80 %)이다. 2048 은 그대로 존중된다.
- `CGC_IGNORE_PROJECT_ENV`: `should_apply_project_dotenv` 가 `os.getenv` 로 읽는다(`cli/config_manager.py` 「`CGC_IGNORE_PROJECT_ENV=1` to force skip」). `find_local_env` 의 cwd 상향 `.env` 탐색을 끈다.
- `ENABLE_AUTO_WATCH`: `DEFAULT_CONFIG` 의 키다. `load_config` 가 DEFAULT_CONFIG 키는 환경변수로 덮는다. `index_helper` 끝의 `get_config_value('ENABLE_AUTO_WATCH')` 가 `true` 일 때만 watcher 를 띄운다(`cli/cli_helpers.py:428-436`).
- `CGC_RUNTIME_DB_PATH`: `_default_global_db_path` 첫 줄 · `cli_helpers.py:170-171` 에서 확인했다. 부트스트랩은 `$HOME/.codegraphcontext/global/.cgcignore` 를 만들지만 `global/db` 는 만들지 않는다(`ensure_first_run_bootstrap` · `ensure_global_cgcignore`). 그래서 W4 의 「`global/db` 부재」 단언은 성립한다.

### W6 의 「v4 기준 1 은 A1 에 포함」
맞다. A1 이 성립하면 CGC TP ≤ 257 − 10 = 247 < 256 이다.

## 4. 새 발견

### N1 [P1] W1 복사본 캐시 디렉터리가 group-writable 이면 문법 로드가 거절된다 — 지금 umask 로는 반드시 그렇게 된다
- 위치: W1 「래퍼 밖 단계」 · 「smoke 맨 앞 단언」.
- 실측(scratchpad, bwrap, 빈 HOME):
  - `mkdir -p …/v1.28.1/bundles` 후 `manifest.json` 과 `bundles/*.tar.zst` 를 복사했다. 그러자 `get_language('go')` 가 다음을 냈다: `DownloadError: Refusing to use cache directory …/v1.28.1 because it is group- or other-writable (mode 775). Run chmod 700 … or set TREE_SITTER_LANGUAGE_PACK_CACHE_DIR`.
  - `umask` 는 `0002` 다. 호스트 원본은 `v1.28.1` 700 · `bundles` 775 다. W1 은 디렉터리를 새로 만들게 하므로 775 가 된다.
  - `v1.28.1` 만 700 으로 바꾸면(부모 775 · `bundles` 775 그대로) `OK go` 가 나왔고 `libs/libtree_sitter_go.so` 가 풀렸다.
- 영향: smoke 단언이 이것을 잡아 멈추므로 오측정은 아니다. 그러나 절차대로 하면 **매번** 멈추고, 최종 라운드라 재설계 기회가 없다.
- 수리(W1 복사 단계를 이것으로 바꾼다):
  ```
  C=$ISO/cgc/home/.cache/tree-sitter-language-pack/v1.28.1
  install -d -m 700 "$ISO/cgc/home/.cache" "$ISO/cgc/home/.cache/tree-sitter-language-pack" "$C" "$C/bundles"
  install -m 600 ~/.cache/tree-sitter-language-pack/v1.28.1/manifest.json "$C/"
  install -m 600 ~/.cache/tree-sitter-language-pack/v1.28.1/bundles/*.tar.zst "$C/bundles/"
  stat -c '%a %n' "$C" "$C/bundles" "$C/manifest.json"   # cgc-pre.txt 에 남김; $C 는 700 이어야 함
  ```
  smoke 단언에 「`stat -c %a $C` = 700」 을 더한다. 실패 문구가 `Refusing to use cache directory` 이면 권한 수리(`chmod 700 $C`)만 허용한다. 이것은 네트워크도 호스트 캐시 개방도 아니다. `TREE_SITTER_LANGUAGE_PACK_CACHE_DIR` 는 쓰지 않는다(HOME 기준 경로 하나로 둠).

### N2 [P1] W6 축 B 는 이 표본에서 어떤 도구도 충족할 수 없다 — 결과표가 측정 전에 정해져 있고, 표의 주석은 그 절반만 말한다
- 위치: W6 축 B · 「결과 → 선택지」 표 · 「첫째 칸은 도달할 수 없다」.
- 근거: 축 B 는 「CodeGraph 1.6.7 위에 더한 정적 정답 호출자 엣지 ≥ 10 · 피호출 ≥ 3」 이다. 판정 칸에서 CodeGraph 가 놓친 정적 정답 엣지는 **4 개뿐**이다. `measure/metrics.json` `codegraph|callers|A|tests`: truth 257 · tp 253 · fn 4. `categories.jsonl` FN 4 의 피호출은 모두 `ExitObserver.ObserveOnce` 다.
  - 그러므로 어떤 도구든 CodeGraph 위에 더할 수 있는 정적 정답 엣지는 **최대 4 개 · 피호출 1 개**다. 축 B 는 Gortex 뿐 아니라 **CGC 에게도 원리적으로 미달**이다.
  - 그 결과, 표 셋째 줄의 「CGC 축 B 결과로 「CGC 복구 · 유지」 와 「무대체 은퇴」 를 가르는 근거」 는 언제나 「무대체 은퇴」 쪽이다. 첫째 줄은 도달 불가이고, 도달 가능한 모든 줄이 「대체 안 함」 을 말한다.
  - CGC 측정은 표의 결론을 바꿀 수 없다(전칭 판정의 빈 표본과 같은 꼴 — 문턱이 표본 상한보다 크다).
- 「첫째 칸 도달 불가, Gortex 축 B 가 이미 미달이므로」 는 사실이지만 정직하지 않다. 이유는 Gortex 가 약해서가 아니라, 이 표본에 더할 여지가 4 엣지뿐이어서다. 이 사실을 빼면 사용자는 「CGC 를 재면 복구 · 은퇴가 갈린다」 고 읽는다.
- 수리(W6 를 이것으로 바꾼다 — CGC 측정 전에, 사용자에게 같은 문장으로 알림):
  1. **축 B 는 판정에서 뺀다.** 사유를 원문 그대로 적는다: 「판정 칸에서 CodeGraph 1.6.7 미탐 정적 정답 엣지 = 4(피호출 1, `ObserveOnce`, metrics.json `codegraph|callers|A|tests` fn=4) — 어떤 도구도 ≥ 10 · ≥ 3 에 닿을 수 없어 이 표본에서 슬롯 기여는 판별되지 않는다」. 보고에는 각 도구의 「CodeGraph 미탐 4 중 찾은 수」 만 숫자로 낸다(Gortex 4/4 · CGC x/4).
  2. **결과표는 축 A 만으로 한다**(N8 반영):

     | 축 A | 결과 |
     |---|---|
     | 나음(A1 ∧ A2 ∧ A3) | 「Gortex 가 CGC 보다 나음. 단 대체 · 무대체 은퇴 · 보류는 이 측정이 가르지 못함(슬롯 기여 판별 불가) — 비용 · 위험과 함께 사용자 결정」 |
     | 혼재(A1 ∧ ¬A2 ∧ A3) | 「Gortex 가 정적 엣지를 N 개 더 찾지만 정밀도는 CGC 가 높음(Δ) — 우열 판정 안 함, 사용자 결정」 |
     | 나음 아님(¬A1 ∧ A3) | 「CGC 대비 Gortex 의 재현 이득이 문턱 미만 — 대체 이득 없음」 |
     | 측정 불가(¬A3) | 「측정 불가」 |
  3. 보고서 머리에 한 줄을 넣는다: 「이 측정은 Gortex 와 CGC 의 우열만 판정한다. 대체 여부는 판정하지 않는다.」

### N3 [P1] W2.2 의 「정답 FuncDecl 수(funcs.jsonl)」 는 글자 그대로 세면 정상 색인을 「미완료」 로 만든다
- 위치: W2.2.
- 근거(실측, 구성 A `funcs.jsonl` 22,749 행):
  - `funcs.jsonl` 에는 FuncDecl 이 아닌 행과 중복 행이 섞여 있다.
    - `var` 블록마다 `<pkg>.init` 행이 있다(`answers.go:306-311`, `init: true`). `func init` 도 같은 키 · 같은 `init: true` 를 갖는다(`:294-302`). JSON 만으로는 둘을 가를 수 없다.
    - 다른 패키지 시험용으로 재컴파일된 변형(예: `internal/official [internal/accountbudget.test]`) 때문에 **95 파일 612 개 (file, start) 쌍이 두 번** 나온다.
  - W2.2 대상 파일은 133 개다(표본 정의 파일 31 + 판정 칸 정답 호출자 파일 122). cgc 와 같은 tree-sitter 질의 결과와 대조했다:
    - 파일별 행 수 그대로: **43 / 133 불일치**.
    - `init` 행 제외, 중복 미제거: **4 / 133 불일치**(`internal/execgw/gateway.go` 50 대 25 등 — 두 배).
    - (file, start) 중복 제거 + `var` 블록 행만 제외(`func init` 은 유지): **0 / 133 불일치**, 저장소 전체 **0 / 2,450**(정의 줄 집합까지 같음).
- 영향: 구현자가 어느 쪽으로 읽느냐에 따라 같은 그래프가 「완료」 또는 「미완료(→ 측정 불가)」 가 된다. 측정 뒤 정의를 고르면 사후 조정이다.
- 수리(W2.2 를 이것으로 바꾼다):
  > 파일 F 의 정답 정의 줄 집합 = `funcs.jsonl`(구성 A)에서 `file == F` 인 행의 `start` 를 **중복 없이** 모은 것. 단 `init` 이 참이면서 사본의 그 줄(`start`)이 `func` 로 시작하지 않는 행(= `var` 블록 의사 행)은 뺀다. CGC 쪽 = `MATCH (f:Function) WHERE f.path = <W3 접두사> + F RETURN f.line_number` 의 집합. **두 집합이 같아야** 한다(개수가 아니라 집합). 셈 코드를 `query_cgc.py` 또는 `metrics.py` 에 두고, `plan-cgc.md` 에 「리뷰 r2 예측: 133/133 · 전체 2,450/2,450 일치」 를 적는다.

### N4 [P2] W2 의 「미완료」 가 환경 고장과 도구 자체의 결함을 가르지 않는다 — CGC 의 실제 약점이 「측정 불가」 로 사라질 수 있다
- 위치: W2.1(「Go 파싱 실패 0」), W2.3(양성 대조 3 개 중 「패키지 간 호출」), W6 A3.
- 근거: r1 P1-1 의 목적은 **배관 고장**(문법 부재 · DB 유실)이 「완료」 로 통과하는 것을 막는 것이었다.
  - 그런데 지금 문구는 도구 고유 동작도 「미완료 → 측정 불가」 로 바꾼다. 예: tree-sitter 가 받아들이는데 cgc 파서가 특정 파일에서 예외를 내는 경우, cgc 리졸버가 Go 의 패키지 간 한정 호출을 못 잇는 경우.
  - 그러면 「Gortex 나음」 이어야 할 결과가 「측정 불가」 가 된다. 실패가 CGC 에게 유리한 쪽으로 기운다.
  - Gortex · CodeGraph 에는 이런 「도구 결함 = 측정 불가」 조항이 없었다(비대칭).
  - 실제 위험은 낮다. 위 실측에서 ERROR 노드 0 · 정의 줄 집합 전부 일치였다. 문구는 고정해야 한다.
- 수리: W2 에 한 항을 더한다.
  > 「미완료」 는 **환경 원인**에만 쓴다: 문법 · 파서 초기화 실패(`Failed to initialize parser for go`, `DownloadError`), DB 경로 · 권한 · 디스크 · 버퍼 풀 오류, W2.2 집합 불일치가 파일 통째 누락(그 파일 Function 0 개)인 경우, `CALLS ∪ HEURISTIC_CALLS` 총수 0.
  > 그 밖의 것은 **CGC 측정값**으로 셈한다(해당 정답 엣지는 CGC FN, 원인을 범주 손 확인에 기록): 개별 Go 파일 파싱 예외, 같은-파일 대조는 통과했는데 패키지 간 · 시험 파일 양성 대조가 빠진 경우.
  > 양성 대조 셋 중 「같은 패키지 직접 호출」 하나만 배관 단언이고, 나머지 둘은 보고용이다.

### N5 [P2] W4(와 D8 134행)가 단언으로 쓴 로그 줄은 기본 실행에서 출력되지 않는다
- 위치: W4 「단언: 색인 로그의 `Initializing KùzuDB at <그 경로>` 원문」, D8 「「Using KùzuDB (explicit)」 원문」(W 가 명시적으로 지우지 않았음).
- 근거: 두 줄 모두 `info_logger` → `logging.getLogger(__name__).info` 다(`database_embedded_kuzu.py:226-229`, `core/__init__.py:179`).
  - CLI 는 import 시 `logging.basicConfig(level=logging.WARNING)` 을 한다(`cli/main.py:94`). 주석은 「root --debug flag」 를 말하지만 main 콜백에 그런 옵션은 없다(`:3570-3600`).
  - `ENABLE_APP_LOGS` 는 호출 여부만 막고 루트 수준을 올리지 않는다(`utils/debug_log.py` `_should_log`).
  - 전역 모드 문맥 출력도 「silent」 다(`cli_helpers.py:150-155`).
- 영향: 단언이 원리적으로 실패한다. 구현자가 멈추거나, cgc 내부 로깅을 바꾸는 우회(cgc 모듈 import · 패치)로 간다.
- 수리(W4 단언을 이것으로 바꾸고, D8 134행의 로그 줄 단언은 폐기한다고 명시):
  1. 색인 뒤 `$ISO/cgc/db/kuzudb` 가 존재하고 크기 > 0 이다(`stat` 원문).
  2. `query_cgc.py` 가 **그 경로**를 read_only 로 열어 `MATCH (f:File) RETURN count(f)` > 0 이고, `MATCH (f:Function) RETURN count(f)` 가 색인 요약표 「Function nodes」 와 같다.
  3. `$ISO/cgc/home/.codegraphcontext/global/db` 가 부재한다.
  4. stderr 에 `Database Configuration Error` · `Failed to initialize KùzuDB` 가 0 줄이다(WARNING 이상은 출력됨).

### N6 [P2] W7 의 `pgrep` 패턴은 실제로 뜬 cgc 프로세스를 하나도 잡지 못한다(공집합 대조)
- 위치: W7 「`pgrep -af '^(/[^ ]*/)?(cgc|codegraphcontext)( |$)'`」.
- 근거:
  - `~/.local/bin/cgc` → `…/uv/tools/codegraphcontext/bin/cgc` 는 `#!…/bin/python3` shebang Python 스크립트다(`file` 실측). 그래서 실행 중 cmdline 첫 토큰은 `…/bin/python3` 이고 `cgc` 는 둘째 토큰이다.
  - 실측: scratchpad 에 shebang 스크립트 `cgc` 를 만들어 `cgc index x` 로 띄웠다. W7 패턴은 `(no match)`, `(^|/)(cgc|codegraphcontext)( |$)` 는 그것을 잡았다.
  - 다른 세션의 `cgc mcp start` 도 같은 모양이므로, 2차 대조의 「그 시각에 살아 있던 cgc 프로세스」 가 늘 비어 「설명 안 됨」 판정을 오도한다.
- 수리: 패턴을 `pgrep -af '(^|[ /])(cgc|codegraphcontext)( |$)'` 로 바꾼다. 단언 스크립트는 V2 처럼 **양성 대조**를 한 번 돈다: scratchpad 의 `#!/usr/bin/python3` + `time.sleep(5)` 스크립트 `cgc` 를 띄워 잡히는지 기록하고, 자기 셸 · pgrep 줄은 pid 로 뺀다. cmdline 은 여전히 남기지 않는다(pid · comm · etimes 만).

### N7 [P2] W5 의 `not_in_package` 제외는 실제로는 CGC 에게만 작용한다 — W3.1 「에이전트가 보는 면」 원칙과 어긋나는데 민감도가 없다
- 위치: W5.
- 근거:
  - v3 판정 칸에서 Gortex · CodeGraph 의 `norm_fail` 은 0 이었다(metrics.json `excluded_from_precision`). 이 61 파일에서 나온 출력이 없었으므로 규칙은 대칭이지만 효과는 CGC 쪽에만 있다.
  - 61 중 33 은 `_` · `.` 디렉터리의 **생산 함수 변이 사본**이다. cgc 는 이름 해소로 이것들을 호출자로 잇는다. 에이전트는 그 출력을 그대로 보게 되고, 어떤 빌드에도 없는 호출자라 후보로서 잡음이다.
  - Gortex 의 references 오인 31 건은 같은 원칙으로 FP 로 셌다. 그러니 이 제외만 상한 · 민감도 없이 분모에서 빠지면 A2 가 셈법으로 갈릴 수 있다.
- 수리(W5 에 더함): 판정은 W5 대로 하되, `precision_not_in_package_as_fp`(not_in_package 출력을 FP 로 넣은 정밀도)를 같이 낸다. 이 값으로 A2 가 뒤집히면 W3.1 과 같은 「판정이 셈법에 민감함」 을 보고서 머리에 적는다. not_in_package 출력 수 · 파일 목록도 원문으로 남긴다.

### N8 [P2] 축 A 의 「나음 / 나음 아님」 이분법은 득실 혼재를 「대체 이득 없음」 으로 만든다
- 위치: W6 축 A 결과 · 표 셋째 줄.
- 근거: 이분법이면 A1 이 크게 성립하고(Gortex 가 수십 엣지를 더 찾음) CGC 정밀도가 0.892 를 조금 넘는 경우, 결과가 「대체 이득 없음」 이 된다. 정밀도 분모는 300 안팎이라 0.01 차이는 3 엣지 수준이다. 질문(「CGC 대신 Gortex」)에 대해 득실이 갈린 결과를 한쪽 결론으로 말하게 된다.
- 수리: N2 표의 「혼재」 줄(A1 ∧ ¬A2)로 닫는다. 「혼재」 에서는 Gortex 추가 TP 수와 정밀도 차를 그대로 보고하고 우열 판정을 내지 않는다.

### N9 [P2] 경로 접두사 떼기 실패가 「정규화 실패」 가 아니라 「구성 밖」 으로 빠져 5 % 문턱을 우회할 수 있다
- 위치: W3.4(「떼기 실패 수를 따로 센다」) · W5(「`norm_fail` > 5 % 이면 측정 불가」), `_harness/metrics.py` `normalize` 72-73행.
- 근거:
  - `normalize` 는 `file is None`, `.go` 가 아닌 파일, `external*`/`builtin*` 을 `"outside"` 로 돌려준다. `outside` 는 정밀도 분모에서 빠지고 `norm_fail` 에도 안 들어간다.
  - 접두사 떼기에 실패한 출력을 `file=None` 이나 절대경로 그대로 넘기면 이 경로를 탄다. 절대경로는 `by_file` 에 없으므로 `norm_fail` 이 되지만, None 이면 `outside` 다.
  - 그러면 r1 P2-2 가 막으려던 「하네스 결함이 정밀도를 정함」 이 다시 열린다.
- 수리(W3.4 에 한 줄): 「접두사 떼기 실패 출력은 경로를 바꾸지 않고 원래 절대경로 그대로 metrics 에 넘긴다(→ `norm_fail`). 떼기 실패 수는 `norm_fail` 의 부분 집계로 따로 적는다. 5 % 문턱의 분자는 `norm_fail` 전체(떼기 실패 포함), 분모는 판정 칸 `raw_items` 합이다.」 시험(`test_metrics.py`)에 「사본 밖 절대경로 → norm_fail」 한 건을 더한다.

### P3
- **N10 민감도 중복.** W3.1 의 「CGC `CALLS` 만」 과 「`resolution_tier ≤ 7` 만」 은 같은 집합이다. writer 는 tier ≥ 8 만 `HEURISTIC_CALLS` 로 쓰고 나머지(tier 없음 → −1 포함)는 `CALLS` 다(`writer.py` `relationship_label_for_row`). 둘째를 `confidence_label = 'EXTRACTED'`(tier 1 · 2 · 5 · 6, `tools/indexing/resolution/calls.py:31-49`)로 바꾼다.
- **N11 호출 줄 0.** writer 는 빠진 호출 줄을 `0` 으로 채운다(`writer.py` sanitize 「`line_number` … = 0」). W3.4 에 대체 순서를 적는다: `r.line_number > 0` 이면 그것, 아니면 Function 호출자의 `c.line_number`(정의 줄), 그것도 없으면 이름. 셋 다 실패하면 `norm_fail`.
- **N12 `query_cgc.py` 실행 조건.** `env -i`, `python -I`, `kuzu` 만 import(`codegraphcontext` import 금지를 코드 주석과 grep 단언으로), `buffer_pool_size` 명시(예: 1 GiB — 0 이면 시스템 메모리 약 80 % 예약).
- **N13 CGC 정밀도 None.** 판정 칸 TP + FP = 0 이면 `precision` 이 None 이다(`metrics.py` `cell`). A2 를 「CGC 정밀도 None 이면 측정 불가」 로 정한다.
- **N14 5 % 문턱 분모.** N9 처럼 「분자 Σ norm_fail(떼기 실패 포함) / 분모 Σ raw_items(판정 칸)」 로 적는다. 중복 제거 전 항목 기준이다.
- **N15 W5 사실 정정.**
  - 「`openspec/changes/archive/**` 37」 은 실제로 archive 35 + 진행 중 `a087-…/analysis/intents-price-null/{census,flow}.go` 2 다(`//go:build ignore`).
  - 「함수 없는 파일 24」 는 `go list` 패키지 **안**의 파일이다(`internal/console/templates*.go`, `internal/domain/models.go` 등 — FuncDecl · `var` 블록 없음). 「패키지 밖」 이 아니다.
  - 계산식(`base .go − funcs.jsonl 파일 − out_of_config`)은 그대로 쓰되, 범주 이름을 `no_answer_range`(정답 범위 없는 파일)로 하거나 설명을 고친다.
- **N16 비 Go 호출자.** `normalize` 는 `.go` 가 아닌 호출자를 `outside`(분모 제외)로 보낸다. CGC 에서 Go 대상의 비 Go 호출자는 정의상 오류다. 언어 필터가 있어 드물 것이다(`calls.py:2101-2113`, `:3036`). CGC 열에서만 「비 Go 호출자 → FP」 로 세고 수를 적는다. v3 열은 해당 0 이라 불변이다.
- **N17 tasks 동기.** tasks 6.2 · 6.3 은 「(D8)」 만 가리킨다. W1(캐시 복사 · sha256 → `cgc-pre.txt`) · W4(env · cwd) · W7(구조 단언 · pgrep 양성 대조) · N1 · N5 를 6.2 · 6.3 항목 문장에 넣는다.
- **N18 버퍼 풀 2048 MiB.** 색인 중 Kùzu `Buffer manager exception` 이 나면 환경 원인(N4)이다. 「한 번에 한해 4096 으로 다시 색인, 두 판 모두 기록」 을 미리 적는다(사후 조정 방지). 운영 엔진과 메모리를 같이 쓰므로 이 이상 올리지 않는다.
- **N19 W2.1 증거 출처.** 요약표 「Files failed to parse」 는 언어를 가르지 않는다(`cli_helpers.py:116-118`). Go 파싱 실패는 stderr 의 `Error parsing <…>.go with go parser` 줄(ERROR 수준이라 출력됨, `graph_builder.py` `parse_file`)과 `Failed to initialize parser for go`(WARNING)로 센다.

## 5. 질문별 답

- **W6 두 축이 사용자 질문에 답하는가:** 축 A 는 답한다(「CGC 대신 Gortex」 = 둘의 우열). 축 B 는 공집합 판정이다(N2). 「첫째 칸 도달 불가」 주석은 사실이지만 불완전하다. 축 B 는 Gortex 만이 아니라 CGC 에게도 원리적으로 미달이므로 표의 모든 도달 가능한 줄이 미리 정해져 있다.
- **W3 읽기 경로:** 된다(3절 실측). `label(r)` 는 그룹 이름이고 다중 라벨 패턴이 동작하며, 속성 이름과 (path · 1 기준 `func` 줄) 선택이 정답과 맞다.
- **W2 함수 수 동등:** 올바른 정의(N3)면 저장소 전체 2,450/2,450 이 같다고 예측된다. `func init` 여럿 · `func _` · 제네릭 수신자는 이 저장소의 관련 133 파일에 `func init` 0 · `func _` 0 이라 영향이 없다(저장소 전체 `func init(` 10 파일). 글자 그대로의 정의는 가짜 「미완료」 를 내고, 실패 방향도 CGC 쪽으로 기운다(N4).
- **W4 env:** 세 이름 모두 실재하고 주장대로 동작한다. DB 경로 단언에 쓴 로그 줄만 출력되지 않는다(N5).
- **W5:** 규칙은 v3 와 대칭이지만 효과는 CGC 에게만 있고 민감도가 없다(N7). 라벨 · 수치가 일부 틀렸다(N15).

## 6. 남은 위험 · 안 본 것

- 3절의 「정의 줄 집합 일치」 는 cgc 의 **파서 질의**를 같은 문법으로 재현한 예측이다. cgc 의 writer · 리졸버는 돌리지 않았다(cgc 실행 금지). 쓰기 단계 유실(`_is_binder_exception → continue`)은 W2.2(N3 정의)가 실측에서 잡는다.
- 변이 사본(`_codex-r2` 등)에서 CGC 가 실제로 몇 개의 호출자를 낼지는 재지 않았다(N7 민감도로 보고).
- 버퍼 풀 2048 MiB 로 색인이 끝나는지는 미실측이다(N18).
- 호스트 문법 번들의 출처는 여전히 미확인이다(W1 위험 그대로). 이 리뷰는 그 번들을 scratchpad 로 복사해 읽기만 했고, 호스트 캐시는 바꾸지 않았다.
