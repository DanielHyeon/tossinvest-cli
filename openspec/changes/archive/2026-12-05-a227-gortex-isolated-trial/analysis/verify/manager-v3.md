# Manager 독립 재계산 — v3 판정 칸(Gortex · CodeGraph)

- 2026-12-05 KST, worktree HEAD d3f81b02d. 스크립트 `verify/recompute_v3.py`(metrics.py 를 import 하지 않음 — 정답 `answers/A/{edges,funcs,impls,packages}` 와 `measure/` 원문만 읽음, `recompute_cgc.py` 와 같은 정답 · 설명 규칙).
- 칸: 호출자 · 구성 A · 시험 포함, 표본 40, 정답 정적 호출자 257.
- Gortex 매핑: 응답 `edges` 중 `to == 질의 노드` 인 엣지의 (`file_path`, `line`) 을 둘러싼 함수. 응답 뒤 꼬리 텍스트는 버리고 첫 JSON 객체만 읽음(metrics.py `first_json` 과 같은 효과).
- CodeGraph 매핑: `items` 의 (`file`, `line`) 을 둘러싼 함수.

## 결과(원문 출력)

```
sample 40 truth 257
gortex edge kinds {'calls': 267, 'references': 39}
gortex-typecheck(all kinds): queried 40 tp 256 fn 1 fp 31 explained {} unmapped {'out_of_config': 19}
  recall 0.9961089494163424 precision 0.89198606271777
  FP ('engine.ExitObserver.submit', 'engine_test.TestA110ChangingReconcileDisputesDoNotSuppressAnUncoveredAdoption')
  FP ('engine.ExitObserver.submit', 'engine_test.TestA111AutomaticallyAdoptedCommonLadderEvaluatesItsUnchangedFirstQuote')
  FP ('engine.ExitObserver.submit', 'engine_test.TestA111QuoteUseLeaseCannotBeExtendedByWallClockRollback')
  FP ('engine.ExitObserver.submit', 'engine_test.TestExitObserverConcurrentSameQuoteArmsAndMutatesOnce')
  FP ('engine.ExitObserver.submit', 'engine_test.a111ObserverForJournal')
gortex-typecheck(calls only): queried 40 tp 256 fn 1 fp 0 explained {} unmapped {'out_of_config': 11}
  recall 0.9961089494163424 precision 1.0
codegraph: queried 40 tp 253 fn 4 fp 0 explained {} unmapped {'out_of_config': 17}
  recall 0.9844357976653697 precision 1.0
```

## 대조

| 칸 | metrics.json | Manager 재계산 | 일치 |
|---|---|---|---|
| gortex-typecheck\|callers\|A\|tests | tp 256 · fn 1 · fp 31 · 정밀도 0.89198606271777 | 256 · 1 · 31 · 0.89198606271777 | 예 |
| gortex-typecheck~calls_only\|callers\|A\|tests | 256 · 1 · 0 · 1.0 | 256 · 1 · 0 · 1.0 | 예 |
| codegraph\|callers\|A\|tests | 253 · 4 · 0 · 1.0 | 253 · 4 · 0 · 1.0 | 예 |

- Gortex FP 31 은 모두 `references` 엣지 몫이다: calls 만 남기면 FP 0(엣지 종류 calls 267 · references 39, 설정 밖 19 행은 분모 밖).
- 이 재계산은 같은 정답 · 같은 원문을 다시 센 것이다. 정답 생성기(Go 하네스) 자체의 정확성은 3.1 자기 시험 · 변이(9/10, func-origin 동등 변이)로 갈음하며 여기서 다시 검증하지 않았다.
