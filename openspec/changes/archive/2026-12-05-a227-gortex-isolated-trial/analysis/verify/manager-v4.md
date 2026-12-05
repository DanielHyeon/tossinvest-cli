# a227 v4 Manager 확인 (2026-12-05)

## 1. CGC 판정 칸 독립 재계산
`verify/recompute_cgc.py` 는 `metrics.py` 를 쓰지 않고, 정답 `answers/A/{edges,funcs,impls}.jsonl` · `packages.json` · base `.go` 목록과 `measure/cgc.jsonl` 만으로 셈한다.
저장소 안 입력(`measure/` · `_harness/cgc_prefix.txt`)은 스크립트 위치(`__file__`)에서 유도하고, 저장소 밖 입력(정답 A · `base-go-files.txt`)은 인자로 받는다(기본값은 `$ISO` 경로).
- 정규화: 호출 줄(없으면 정의 줄)을 감싸는 가장 안쪽 FuncDecl 로 맞춘다.
- FP 에서 빼는 설명: `metrics.py` `classify` 와 같은 규칙으로 dynamic · ref 만 뺀다.
  - dynamic: 정답 dynamic 엣지의 피호출은 인터페이스 메서드 키(I.M)다. `impls.jsonl` 로 I 를 구현한 타입 T 마다 구체 키 T.M 으로 펼친다.
  - ref: 정답 ref 엣지(피호출이 구체 함수 키).
  - funcvalue: `metrics.py` 가 쓰지 않으므로 FP 에서 빼지 않는다. 그것으로도 설명되는 FP 수와, 뺐을 때 정밀도만 따로 찍는다.
- 매핑 안 된 행(정밀도 분모 밖)은 범주로 가른다: `outside_snapshot`(사본 접두사 아님) · `non_go` · `out_of_config` · `no_answer_range` · `in_file_no_range`(정답 범위 있는 파일이지만 감싸는 함수 없음) · `other`.

gstack v4 P3-7 수정 전(d28a35d1d 의 스크립트)과 달라진 것:
- 전에는 dynamic 엣지를 인터페이스 키(I.M)로 모아 구체 T.M 출력과 절대 맞지 않았다(설명이 작동하지 않음). 펼침을 넣었다.
  확인: 정답 전체에서 dynamic 펼침 10,301 건 중 실제 함수 키 7,958 건. 표본 40 함수로 펼친 dynamic 정답 엣지는 0 건, ref 0 건, funcvalue 0 건이다.
  그래서 **판정 칸 값은 바뀌지 않는다**(설명 0 건 — `metrics.py` per-function.tsv 판정 칸 dynamic 0 · ref 0 과 같음).
- 전에는 매핑 안 된 32 행을 한 덩어리로 셌다. 범주로 가르니 32 행 모두 `out_of_config`(구성 A 밖 시험 파일 10 개, 예: `internal/strategycoordinator/coordinator_test.go` 12 행)다.
  `metrics.py` 판정 칸 `outside` 32 · `no_answer_range` 0 과 같다.

```
sample 40 queried 40 truth 257
answer explain edges in sample: dynamic(expanded via impls) 0 ref 0 funcvalue 0
tp 233 fn 24 fp 10 explained {} unmapped_rows 32 {'out_of_config': 32}
recall 0.9066147859922179 precision 0.9588477366255144
funcvalue_also_explains_fp 0 precision_if_funcvalue_excluded 0.9588477366255144
 FP ('engine.ExitObserver.submit', 'journal.TestPrepareFailureBlocksSubmission')
 FP ('engine.ExitObserver.submit', 'protectionlifecycle.TestUnknownSubmitWithAttestedIdempotencyReusesSameOperationKey')
 FP ('engine.ExitObserver.submit', 'protectionlifecycle.registeredKR')
 FP ('execgw.Issuer.IssueReduction', 'execgw_test.TestA136IssueEntryRefusesTheBuyThatReachesTheDailyCeiling')
 FP ('execgw.Issuer.IssueReduction', 'execgw_test.TestA138IssueEntryRefusesTheEntryThatExceedsTheMaximum')
 FP ('execgw.Issuer.IssueReduction', 'execgw_test.TestAReductionBeyondTheHoldingIsRefused')
 FP ('execgw.Issuer.IssueReduction', 'execgw_test.TestAReductionIsIssuedWithNoLimitsAndNoReservation')
 FP ('protection.Controller.EntryAllowed', 'engine_test.TestTheConvergingCycleKeepsItsCreditForTheNextRead')
 FP ('protection.Controller.EntryAllowed', 'engine_test.TestTheCycleAfterAConvergenceReleasesTheBlock')
 FP ('protection.Controller.EntryAllowed', 'engine_test.TestUSIncludedSymbolWaitsUnderAccountWidePermanentReconcile')
```

결과는 `metrics.json` `cgc|callers|A|tests` 와 같다: tp 233 · fn 24 · fp 10 · 재현율 0.9066147859922179 · 정밀도 0.9588477366255144.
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
4. **2 차 쓸기 UNLISTED 31,370 건**(gstack v4 P3-3 처분 때 Manager 가 더한 판단 — 구현자가 옮겨 적음)
   - **판단:** a227 이 아니다. 3 차와 같은 범주 근거다: 경로가 cargo · rustup · uv · vscode 범주이고 a227 경로는 없다(`install/cgc-post.txt` 2 차 분류). 멈춤 조건이 아니다.

## 3. 비용 위험(관측)
index3(Kùzu 백엔드 · cgc 기본 풀)은 2:18:38 걸렸고 최대 RSS 26,698,936 KiB(≈ 27.3 GB = 25.5 GiB) 였다. 10 초 표본 중 최소 MemAvailable 은 4,353,048 KiB 로, 운영 엔진 보호 문턱 4,194,304 KiB 보다 158,744 KiB(≈ 155 MiB) 위였다(표본 기준). 운영 컨테이너는 계속 healthy 였다(Manager 관측(docker ps, 원문 미커밋)).
이 호스트에서 CGC 를 이 저장소에 다시 색인하는 것은 운영 엔진 메모리에 직접 위험하다. 재가동 · 재측정은 사람 결정 사항이다.
