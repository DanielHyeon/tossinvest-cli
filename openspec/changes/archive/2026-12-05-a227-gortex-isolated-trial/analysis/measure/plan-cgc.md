# a227 v4 측정 계획 — CGC 질의 면 · 셈 규칙 · 완료 판정 (CGC 첫 질의 전에 고정, 2026-12-05)

지위: v3 `plan.md` 와 같다(design W3). design v6 의 W3 · X2 · X3 · X5 · X6 을 구현 수준으로 옮긴 것이고, 판정 기준 자체는 바꾸지 않는다.
이 파일을 커밋한 시점: cgc 실행 0 · CGC 질의 0. Kùzu DB 는 아직 없다. 측정 사본 `$ISO/cgc/snap/TossOS`(git archive `8d49705f9842212ed862791999d2a059a04e6ae4`)만 만들었다.
Gortex · CodeGraph 수치는 이미 공개돼 있다(design D11 · W6 이 기록한 그대로).

## 0. 판정 문장(X2)

- 보고서 머리 한 줄: **「이 측정은 Gortex 와 CGC 의 우열만 판정한다. 대체 여부는 판정하지 않는다.」**
- 질문(W8 표기): 「CGC 0.6.13(2026-12-03 설치, 주체 미확인) · 기본 설정 · tree-sitter 모드 대신 Gortex v0.64.12 typecheck 를 쓸 만큼 Gortex 가 나은가」.
- 축 B 는 판정에서 뺀다(X2 원문): 판정 칸에서 CodeGraph 1.6.7 미탐 정적 정답 엣지 = 4(피호출 1, `ObserveOnce`, metrics.json `codegraph|callers|A|tests` fn=4). 어떤 도구도 ≥ 10 · ≥ 3 에 닿을 수 없으므로 이 표본에서 슬롯 기여는 판별되지 않는다. 보고에는 「CodeGraph 미탐 4 중 찾은 수」 만 낸다(Gortex 4/4 · CGC x/4).

## 1. 판정 칸과 A1 · A2 · A3 (W6 축 A · X2 · X3 · X5)

- 판정 칸: 구성 (A) 무태그 + 시험 포함, 관계 호출자. Gortex = v0.64.12 typecheck `get_callers` 기본 출력(references 포함) — 재현율 0.9961 = 256/257, 정밀도 0.892 = 256/287(이미 측정).
  CGC = 「에이전트가 보는 면」 `CALLS ∪ HEURISTIC_CALLS`(W3.1).
- **A1:** CGC 가 놓치고 Gortex 가 찾은 정적 정답 호출자 엣지 ≥ 10 **그리고** 그 엣지의 서로 다른 피호출 함수 ≥ 3. (metrics.json `axisA.cgc.gortex_only_edges` · `distinct_callees`)
- **A2:** Gortex 판정 칸 정밀도 0.892 ≥ CGC 판정 칸 정밀도(W3 셈법 — `not_in_package`(범주 이름 `no_answer_range`) · 구성 밖 · 동적 · 참조 출력은 분모 제외).
- **A3:** 셋 모두 — CGC 측정 「완료」(§4), `norm_fail` 비율 ≤ 5 %(§3), 격리 구조 단언 통과(W7). 그리고 CGC 판정 칸 정밀도가 None(TP + FP = 0)이 아님(X5 · r2 N13 — None 이면 A3 실패).
- **결과표(X2 = r2 N2 수리 2 글자 그대로):**

  | 축 A | 결과 |
  |---|---|
  | 나음(A1 ∧ A2 ∧ A3) | 「Gortex 가 CGC 보다 나음. 단 대체 · 무대체 은퇴 · 보류는 이 측정이 가르지 못함(슬롯 기여 판별 불가) — 비용 · 위험과 함께 사용자 결정」 |
  | 혼재(A1 ∧ ¬A2 ∧ A3) | 「Gortex 가 정적 엣지를 N 개 더 찾지만 정밀도는 CGC 가 높음(Δ) — 우열 판정 안 함, 사용자 결정」 |
  | 나음 아님(¬A1 ∧ A3) | 「CGC 대비 Gortex 의 재현 이득이 문턱 미만 — 대체 이득 없음」 |
  | 측정 불가(¬A3) | 「측정 불가」 |

## 2. 질의 면 · 읽기 경로 (W3.2 · W3.3 · X8)

- `cgc analyze callers` 와 `cgc query` 의 stdout 은 쓰지 않는다(W3.2).
- 하네스 `_harness/query_cgc.py` 를 **래퍼 안**에서 `env -i` · cgc venv python `-I` 로 돌린다. import 는 `kuzu` 와 표준 라이브러리뿐이고 cgc 모듈 import 0(코드 주석 + grep 단언 + 실행 끝 `sys.modules` 출력). `kuzu.Database(<db>, read_only=True, buffer_pool_size=1 GiB)`. 질의는 순차로만 한다.
- DB 경로: `CGC_RUNTIME_DB_PATH=$ISO/cgc/db/kuzudb`(W4).
- 질의 원문(대상 `t:Function` 을 `t.path` = `/home/daniel/a227-gortex/cgc/snap/TossOS/` + 표본 `file`, `t.line_number` = 표본 `start` 로 고름):
  - 호출자(판정): `MATCH (c)-[r:CALLS|HEURISTIC_CALLS]->(t:Function) WHERE t.path = $p AND t.line_number = $l RETURN label(c), c.name, c.path, c.line_number, r.line_number, label(r), r.resolution_tier, r.confidence, r.confidence_label`
  - 피호출자(참고): 같은 열을 `(t:Function)-[r:CALLS|HEURISTIC_CALLS]->(c:Function)` 로.
  - 대상 노드 수: `MATCH (t:Function) WHERE t.path = $p AND t.line_number = $l RETURN count(t)`. 0 이면 「노드 없음」, 2 이상이면 「모호」 — 그 함수의 정답은 전부 CGC FN.

## 3. 정규화 · 셈 (W3.4 · X5 · X6 — 코드: `_harness/metrics.py`)

- 경로: 접두사 `/home/daniel/a227-gortex/cgc/snap/TossOS/` 를 뗀다(`cgc_strip`). 떼기에 실패하면 경로를 바꾸지 않고 절대경로 그대로 넘긴다 → `normalize` 맨 앞에서 `norm_fail`, 부분 집계 `strip_fail`.
- 호출 줄(호출자): `r.line_number > 0` → Function 호출자의 `c.line_number`(정의 줄) → 이름(`c.name`, 파일 안 유일 일치). 셋 다 실패하면 `norm_fail`.
  File 호출자(패키지 수준)는 호출 줄로 `<pkg>.init` 범위에 맞춘다.
- 피호출자: `(c.path, c.line_number)` 정의 위치.
- 분류 순서는 v3 `plan.md` 그대로(TP → 동적 → 참조 → 시험 제외 → FP).
- 새 범주 `no_answer_range`(X6): 계산식 `base .go − funcs.jsonl 파일 − out_of_config`. base `.go` 목록 = `git ls-tree -r --name-only 8d49705f9842212ed862791999d2a059a04e6ae4 | grep '[.]go$'`(2,706 개, `$ISO/cgc/etc/base-go-files.txt` sha256 `27795382f91db2d327b27b7ccb113f9c3c7a35d32ab8a95e5189ce35fd431459`).
  - 실측 구성 A = 61 = archive 35 + 진행 중 a087 `//go:build ignore` 2 + 패키지 안 함수 없는 파일 24(X6 내역과 같음). 구성 B 도 61. 파일 목록은 metrics.json `no_answer_range` 에 원문으로 남긴다.
  - 구성 밖과 같이 정밀도 분모에서 빼고 수를 따로 센다.
- 비 Go 호출자: CGC 열에서만 FP 로 센다(`non_go_fp`, 수를 적음). v3 열은 종전대로 `outside`.
- 민감도(판정 칸에서만 계산, 판정에는 안 씀):
  - `precision_not_in_package_as_fp` — `no_answer_range` 출력을 FP 로 넣은 정밀도(r2 N7).
  - `precision_normfail_as_fp`.
  - CGC `CALLS` 만(`cgc~calls_only`) — tier ≤ 7 과 같은 집합(r2 N10).
  - CGC `confidence_label = 'EXTRACTED'` 만(`cgc~extracted_only`).
  - Gortex `kind: calls` 만(`gortex-typecheck~calls_only`, 1.000 = 256/256).
  - 비교 짝: 사전 등록 짝(Gortex 0.892 대 CGC 판정 칸) 외에 CGC 세 변형 × Gortex 두 값(0.892 · calls 만 1.000) 전부를 표로 낸다. **어느 민감도로든 A2 가 뒤집히면 보고서 머리에 「판정이 셈법에 민감함」 을 적는다.** 판정 자체는 사전 등록 셈법으로 한다.
- `norm_fail` 비율(A3): 분자 Σ `norm_fail`(떼기 실패 포함), 분모 Σ 판정 칸 `raw_items`(중복 제거 전 항목). 5 % 초과면 측정 불가.

### v3 수치 불변 재확인(W5 · X6 — 하네스 변경 뒤, CGC 측정 전)

같은 입력(`$ISO/measure/{gortex-typecheck,gortex-callgraph,codegraph}.jsonl`)에 `--base-go` 를 켜고 다시 돌렸다(`$ISO/cgc/log/v3-invariance.txt`, 출력 `$ISO/cgc/log/v3-rerun/metrics.json` sha256 `40458362466b4494639ab273d95d22a50c618e43f5af5a83550b153217dab517`).
- 커밋된 v3 `measure/metrics.json` 의 29 키 · 모든 필드 대비 차이 **0**.
- 판정 칸: Gortex truth 257 · TP 256 · FP 31 · FN 1 · 재현율 0.9961089494163424 · 정밀도 0.89198606271777. CodeGraph truth 257 · TP 253 · FP 0 · FN 4 · 재현율 0.9844357976653697 · 정밀도 1.0. 둘 다 `norm_fail` 0 · `no_answer_range` 0.
- 새 키: `gortex-typecheck~calls_only` 정밀도 1.0(TP 256 · FP 0), `codegraph_missed` 4(피호출 1) 중 Gortex 4.
- `test_metrics.py` 12 건 PASS(v4 보강 6 건 포함). 보강 시험은 scratchpad 사본 변이 10 개로 모두 실패함을 확인했다(무변이 대조 OK).
  - 2026-12-05 정정(구현 리뷰 v4-r1 P3-6): 위 「변이 10 개」 의 목록 · 하네스는 커밋되지 않았고 남지 않았다. 대신 `_harness/mutate_metrics.py`(변이 11 + 대조)를 커밋하고 기록을 `measure/metrics-mutation-v4.txt` 에 둔다. 그 기록에서 보강 전 12 시험으로는 M3(`controls()` 자기 재귀 제외)과 M5(`axisA` A2 의 None 처리)가 살아남았고, 시험 2 건(`test_v4_controls_skip_self_recursion` · `test_v4_axisA_cgc_precision_none_is_not_a2`)을 더해 14 시험으로 11/11 CAUGHT 다. `metrics.py` 는 바꾸지 않았다(sha256 이 da95ad5da 와 같음 — 기록 머리).

## 4. 완료 판정 (X3 · X4 · X9 — 색인 직후 · 질의 전)

**「미완료」 는 환경 원인에만 쓴다(r2 N4 글자 그대로):** 문법 · 파서 초기화 실패(`Failed to initialize parser for go`, `DownloadError`), DB 경로 · 권한 · 디스크 · 버퍼 풀 오류, W2.2 집합 불일치가 파일 통째 누락(그 파일 Function 0 개)인 경우, `CALLS ∪ HEURISTIC_CALLS` 총수 0. 그 밖의 것은 CGC 측정값으로 셈한다(해당 정답 엣지는 CGC FN, 원인을 범주 손 확인에 기록): 개별 Go 파일 파싱 예외, 같은-파일 대조는 통과했는데 패키지 간 · 시험 파일 양성 대조가 빠진 경우.

1. rc 0. 요약표(Function nodes · CALLS edges · Files failed to parse)와 경고 줄을 원문으로 남긴다. Go 파싱 실패는 stderr 의 `Error parsing <…>.go with go parser` 줄 수와 `Failed to initialize parser for go` 줄 수로 센다(요약표의 파싱 실패 수는 언어를 가르지 않음, X3 · r2 N19).
2. **W2.2 집합 대조(X3 = r2 N3 수리 글자 그대로):** 파일 F 의 정답 정의 줄 집합 = `funcs.jsonl`(구성 A)에서 `file == F` 인 행의 `start` 를 중복 없이 모은 것. 단 `init` 이 참이면서 사본의 그 줄(`start`)이 `func` 로 시작하지 않는 행(= `var` 블록 의사 행)은 뺀다. CGC 쪽 = `(f:Function)` 중 `f.path` = 접두사 + F 인 `f.line_number` 집합. 개수가 아니라 집합이 같아야 한다. 코드: `metrics.py completion`(`answer_deflines` · `judgment_files`).
   - 대상 파일 = 표본 정의 파일 31 ∪ 판정 칸 정답 호출자의 호출 자리 파일 = **133** 개(정답 정의 줄 2,091). 참고: 정답 있는 파일 전체 2,450(정의 줄 21,346).
   - **리뷰 r2 예측: 133/133 · 전체 2,450/2,450 일치.**
3. `CALLS ∪ HEURISTIC_CALLS` 총수 > 0.
4. 양성 대조 엣지 3 개(아래, `$ISO/cgc/etc/controls.json`). **「같은 패키지 직접 호출」 하나만 배관 단언이고 나머지 둘은 보고용이다(X3).** 코드: `metrics.py controls`(선정) · `query_cgc.py controls`(존재 확인 — 대상 노드 (path, line) 의 호출자 중 호출자 파일이 같고 호출 줄 또는 호출자 정의 줄이 같은 행).
5. 파일 수 대조(참고): 분모 「`.go` 2,706(cgc 무시 규칙 적용 뒤 제외 0, 리뷰 실측)」 대 그래프의 `.go` File 노드 수.
6. DB 단언(X4 = r2 N5 수리 1 ~ 4): `$ISO/cgc/db/kuzudb` 존재 · 크기 > 0(`stat` 원문); `query_cgc.py stats` 가 그 경로를 read_only 로 열어 File 수 > 0 이고 Function 수 = 요약표 「Function nodes」; `$ISO/cgc/home/.codegraphcontext/global/db` 부재; stderr 에 `Database Configuration Error` · `Failed to initialize KùzuDB` 0 줄.
7. 버퍼 풀(X9): 색인 중 Kùzu `Buffer manager exception` 이 나면 환경 원인이다. 한 번에 한해 `CGC_EMBEDDED_BUFFER_POOL_MB=4096` 으로 다시 색인하고 두 판을 모두 기록한다. 그 이상은 올리지 않는다.

### 양성 대조 엣지 3 개 (정답에서 질의 전에 고정 — `metrics.py controls`)

선정 규칙: 판정 칸(구성 A · 시험 포함) 정적 정답 호출 자리를 (피호출 키, 호출자 키, 파일, 줄) 사전순으로 훑어 처음 맞는 것. 공통으로 호출자가 init 이 아니고 자기 재귀가 아니다(재귀는 v3 Gortex FN 1 건의 원인 — 도구 특성이라 배관 단언에 부적합). 처음 돌린 선정은 자기 재귀(`cancellationOnly` → `cancellationOnly`)를 골랐고, 그것을 보고 재귀 제외를 더했다(CGC 출력을 보기 전이다).

| 이름 | 지위 | 호출자 → 피호출 | 호출 자리 | 피호출 정의 |
|---|---|---|---|---|
| `same_pkg_direct` | **배관 단언** | `engine.classifyZero` → `engine.cancellationOnly`(같은 패키지 · 메서드 아닌 함수) | `internal/app/engine/exit_stop_sold_nothing.go:55` | 같은 파일 71행 |
| `cross_pkg` | 보고용 | `tossctl.engineRuntime` → `engine.(*Context).ExitObserver` | `cmd/tossctl/engine.go:677` | `internal/app/engine/exitwiring.go:319` |
| `test_file` | 보고용 | `engine_test.TestA090R17TheEngineAssemblyPassesTheDedicatedLoggerThrough` → `engine.(*Context).ExitObserver` | `internal/app/engine/a090_unobserved_position_test.go:1177` | `internal/app/engine/exitwiring.go:319` |

## 5. 비용 (D10)

색인 벽시계 · 최대 RSS(`/usr/bin/time -v` 를 래퍼 **안**에서 `cgc index` 에 씌움) · DB 디스크(`du -sb $ISO/cgc/db`) · 질의 지연 중앙값(`query_cgc.py` 의 `elapsed_s`, 한 프로세스 안 질의만 — 프로세스 기동 제외)을 Gortex · CodeGraph 와 같은 표에 낸다.
