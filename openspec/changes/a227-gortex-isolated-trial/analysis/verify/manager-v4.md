# a227 v4 Manager 확인 (2026-12-05)

## 1. CGC 판정 칸 독립 재계산
`verify/recompute_cgc.py` 는 `metrics.py` 를 쓰지 않고, 정답 `answers/A/{edges,funcs}.jsonl` 과 `measure/cgc.jsonl` 만으로 셈한다.
- 정규화: 호출 줄을 감싸는 가장 안쪽 FuncDecl 로 맞춘다.
- FP 처리: 동적 · funcvalue · 참조 정답으로 설명되는 출력은 FP 에서 뺀다(v3 규칙과 같음).

```
sample 40 queried 40 truth 257
tp 233 fn 24 fp 10 explained 0 unmapped_rows 32
recall 0.9066147859922179 precision 0.9588477366255144
 FP ('engine.ExitObserver.submit', 'protectionlifecycle.TestUnknownSubmitWithAttestedIdempotencyReusesSameOperationKey')
 FP ('engine.ExitObserver.submit', 'protectionlifecycle.registeredKR')
 FP ('engine.ExitObserver.submit', 'journal.TestPrepareFailureBlocksSubmission')
 FP ('execgw.Issuer.IssueReduction', 'execgw_test.TestA138IssueEntryRefusesTheEntryThatExceedsTheMaximum')
 FP ('execgw.Issuer.IssueReduction', 'execgw_test.TestAReductionIsIssuedWithNoLimitsAndNoReservation')
 FP ('execgw.Issuer.IssueReduction', 'execgw_test.TestAReductionBeyondTheHoldingIsRefused')
 FP ('execgw.Issuer.IssueReduction', 'execgw_test.TestA136IssueEntryRefusesTheBuyThatReachesTheDailyCeiling')
 FP ('protection.Controller.EntryAllowed', 'engine_test.TestTheCycleAfterAConvergenceReleasesTheBlock')
 FP ('protection.Controller.EntryAllowed', 'engine_test.TestTheConvergingCycleKeepsItsCreditForTheNextRead')
 FP ('protection.Controller.EntryAllowed', 'engine_test.TestUSIncludedSymbolWaitsUnderAccountWidePermanentReconcile')
```

결과는 `metrics.json` `cgc|callers|A|tests` 와 같다: tp 233 · fn 24 · fp 10 · 재현율 0.9066147859922179 · 정밀도 0.9588477366255144.
- 사본 밖 · 정답 범위 밖 출력 32 행은 정밀도 분모에서 뺐다. `metrics.py` 의 `out_of_config` · `no_answer_range` 처리와 같은 방향이다. 다만 Manager 스크립트는 그 32 행을 범주로 가르지 않았다.
- FP 10 건은 손으로 봤다. 모두 이름이 같은 다른 수신자나 시험 가짜 함수로 이은 것이다(예: `ExitObserver.submit` ← `protectionlifecycle.registeredKR`).

## 2. 구현자가 확인을 요청한 세 건 — Manager 판단
1. **호스트 문법 캐시 `libs/libtree_sitter_java_orchard.so`(17:25:27 생성)**
   - **판단:** a227 이 쓴 것이 아니다. 근거는 넷이다.
     - cgc 래퍼(`etc/cgc-sandbox.sh` 28-36 행)는 호스트 `~/.cache` 를 바인드하지 않는다. 쓰기 가능한 곳은 `$ISO/cgc/{home,db*,snap,cwd,log}` 뿐이고, 래퍼는 `--remount-ro /` 다.
     - 이 캐시 디렉터리 자체가 2026-12-03 21:24(다른 세션의 cgc 0.6.13 설치 시각)에 만들어졌다.
     - css · html · js · ts 문법이 12-03 에 받아져 있다.
     - java 는 측정 사본에 없는 언어다.
   - **쓴 주체:** 미확인이다(다른 세션). 멈춤 조건이 아니다.
2. **X4.2 Function 노드 수 차 421(DB 25,623 대 요약표 25,202)**
   - **판단:** 수용한다. 421 은 Python 파일마다 생기는 합성 `<module>` 함수 수이고 모두 `.py` 다. 요약표는 이것을 빼고 센다(`tools/indexing/pipeline.py:68-76`).
   - X4.2 의 목적은 「읽은 DB 가 색인한 DB 와 같은가」 를 보는 것이다. 셈 정의 차이 말고는 일치하므로 그 목적을 충족한다.
3. **3 차 쓸기 UNLISTED 169,718 건(그중 `~/.cache/rustdesk-build` 169,382)**
   - **판단:** 분류는 구현자가 했다. Manager 는 경로 범주만 봤다. a227 래퍼 밖 단계는 python3 · git · install · find · du · stat · bwrap 뿐이고, RustDesk 빌드는 다른 세션이다. 멈춤 조건이 아니다.

## 3. 비용 위험(관측)
index3(cgc 기본 풀)은 2:18:38 걸렸고 최대 RSS 26,698,936 kB 였다. 최소 MemAvailable 은 4,353,048 kB 로, 운영 엔진 보호 문턱 4,194,304 kB 보다 158,744 kB 위였다. 운영 컨테이너는 계속 healthy 였다.
이 호스트에서 CGC 를 이 저장소에 다시 색인하는 것은 운영 엔진 메모리에 직접 위험하다. 재가동 · 재측정은 사람 결정 사항이다.
