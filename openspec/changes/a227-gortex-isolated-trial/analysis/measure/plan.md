# a227 측정 계획 — 질의 인자 · 셈 규칙 (도구 출력을 보기 전에 고정, 2026-12-05)

design D5 · D6 · D7(V5 보정)이 정하지 않은 세부를 **Gortex · CodeGraph 질의 결과를 보기 전에** 여기 적는다.
판정 기준(D7) 자체는 바꾸지 않는다. 이 파일을 쓴 시점: 정답 하네스(구성 A · B)와 표본만 만들었고, Gortex 는 연기 시험(색인 중)만 돌았으며 get_callers · CodeGraph 질의는 0 건이다.

## 표본 (D4 · V7)
- 지정 12(design D4 (가)) + 시드 `20261205` 무작위 28. 모집단 = 구성 (A) 정답의 High-risk 8 패키지 비시험 FuncDecl(하위 패키지 제외) 2,217 개(지정 12 포함).
  선정 코드 `_harness/main.go` `Sample`(키 정렬 → `rand.New(rand.NewSource(20261205)).Shuffle` → 앞 28). 원문 `sample.json`.
- 인터페이스 5: `execgw.OrderPager`, `engine.ReductionIssuer`(design 의 `execgw.ReductionIssuer` 는 없음 — r2 N10 처분대로 실재하는 `internal/app/engine/exitloop.go:135` 로 읽음),
  구성 (A) 정답에서 구현 타입 수 상위 3 = `obs.Publisher`(41) · `reconcile.ReconcileStore`(28) · `engine.ExitAlerter`(20).
  셋째는 20 개 동점 4 개(`engine.ExitAlerter` · `engine.PriceReader` · `engine.attestationNotifier` · `engine.positionPolicyPrices`) 중 키 사전순 첫째로 깸.

## 질의 인자
- Gortex: MCP `get_callers` `{"id": <노드 id>, "depth": 1, "limit": 1000, "format": "json"}`. `min_tier` 는 **생략**(도구 기본 — text_matched 는 resolver 확인 증거가 있으면 자동 숨김).
  이것이 판정 칸 출력이다. 참고로 같은 함수에 `min_tier: "text_matched"` 를 한 번 더 묻는다(판정에 안 씀). `exclude_tests` 는 주지 않음(false).
  노드 id 는 `get_symbol`/`search_symbols` 로 찾고, 찾지 못하면 그 함수는 「노드 없음」 으로 적고 정답 엣지는 전부 FN 이다.
  `get_call_chain`(피호출자 참고)은 `{"depth": 1, "limit": 1000}`. `find_implementations` 는 `{"id": <인터페이스 노드 id>}`.
- CodeGraph 1.6.7: `codegraph callers <이름> --json --limit 1000 -p <a227 worktree>`; `ambiguous` 이면 `-f <정의 파일>` 로 좁혀 다시 묻는다.
  `truncated` 를 기록하고, `relationships` 에 `calls` 가 있는 호출자만 센다. 호출자 파일이 `openspec/changes/a227-gortex-isolated-trial/`(사본에 없는 이 change 의 하네스)이면 빼고 수를 적는다.

## 정규화 (도구 출력 → 정답 키)
- 도구가 낸 호출자를 (저장소 상대 파일, 줄)로 받아, 정답 `funcs.jsonl` 의 함수 범위(FuncDecl `func` 줄 ~ 끝 줄, 패키지 수준 `var` 블록은 `<pkg>.init`) 중 그 줄을 담는 것으로 바꾼다.
  줄이 없으면 이름(도구가 준 심볼 이름의 마지막 성분)과 파일이 맞는 함수 하나로 바꾼다. 둘 다 안 되면 **정규화 실패** — 그 출력은 TP 가 될 수 없고(V5: 그 도구의 FN 쪽), 수를 따로 보고한다.
  정밀도에는 넣지 않되, 넣었을 때(FP 로 셀 때)의 값을 민감도로 같이 적는다.
- 출력이 사본 밖 · 비 Go 파일 · 구성 밖(태그 제외) 파일이면 「구성 밖」.

## 셈 (D6 · D7)
- 정답(판정 칸) = 구성 (A) `static` 엣지의 (호출자 키 → 피호출자 키) 쌍. 같은 쌍의 여러 호출 자리는 하나로 센다(도구는 함수 단위로 답함).
- 도구 출력 호출자 G(정규화 성공)의 분류, 위에서부터 처음 맞는 것:
  1. TP: (G → F) 가 정답에 있음.
  2. 동적: G 가 인터페이스 I 의 메서드 M 을 부르는 `dynamic` 엣지가 있고 F = T.M 이며 T(또는 *T)가 I 를 구현(정답 impls).
  3. 참조: G 에 F 를 가리키는 `ref` 엣지가 있음(메서드 값 · 함수 값).
  4. 시험 제외 칸에서만: G 가 시험 파일 → 그 칸에서 뺌.
  5. 그 밖은 FP(「기타」).
  2 · 3 과 「구성 밖」 은 정밀도 분모에서 빼고 따로 보고한다(D7).
- type-check 실패 패키지 파일의 엣지 · 출력은 정답과 두 도구 모두에서 뺀다(V5). 실패 비율이 표본 함수 패키지 또는 그 호출자 패키지 중 5 % 를 넘으면 판정은 「측정 불가」.
- 미시 재현율 = Σ TP / Σ 정답, 거시 = 함수별 재현율의 평균(정답 0 인 함수 제외). 미시 정밀도 = Σ TP / Σ (TP + FP).
  D7 기준 1 은 「최대 호출자 함수를 뺀 미시 재현율」 과 「전체 미시 재현율」 둘 다 적는다 — design 은 둘 중 무엇인지 적지 않았다(r2 N7 지적, V5 는 기준 2 만 고침).
  **둘이 다른 결론을 내면 판정을 내지 않고 Manager 에 묻는다.**
- 기준 2(V5) = CodeGraph 가 놓치고 Gortex 가 찾은 정답 엣지 수 ≥ 10 **그리고** 그 엣지의 피호출 함수가 서로 다른 것 ≥ 3.
