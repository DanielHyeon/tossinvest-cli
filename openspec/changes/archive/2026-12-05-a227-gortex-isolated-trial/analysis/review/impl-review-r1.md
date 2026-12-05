# a227 구현 적대 리뷰 r1 (읽기 전용, worktree HEAD 1dc4e603f, base 8d49705f9)

## 1. 판정
- BLOCKER 0 / P1 0 / P2 0 / P3 7
- 「가치 낮음」 판정은 유지된다. 판정 칸 값을 원문에서 독립 재계산해 같은 값이 나왔다. Gortex 256/257 · 정밀도 256/287 · FP 31 · 구성 밖 19, CodeGraph 253/257 · FP 0 · 구성 밖 17, Gortex 만 찾은 엣지 4 · 피호출 1. Gortex 정답 밖 출력 31 건은 전부 호출이 아니다(표본 확인). 그래서 정답 누락 때문에 숨은 Gortex 몫도 없다. 기준 2 가 뒤집힐 길이 보이지 않는다.

## 독립 확인한 것(결함 없음)
- **정답 하네스.** 표본 40 함수의 정답 호출자를 `rg` + 둘레 `func` 줄 귀속(하네스 밖 python)으로 다시 셌다. 이름이 고유한 함수는 정답 수와 모두 같았다. 예: ObserveOnce 30=30, checkOnce 35=35, Settle 73=73, capAtSellable 4=4.
  - 차이는 셋이고 모두 설명된다.
    - 같은 이름의 다른 메서드: `RiskGuardian.IssueReduction`, candidate `Note` 등.
    - 문자열 리터럴: `console/static_test.go:1816 "BackfillTradeOutcome("`.
    - 한 줄 `func` 본문: `a091_export_test.go:13 CancellationOnlyForTest`.
  - 외부 시험 패키지(`engine_test`)는 `basePath≠ForTest` 라 대상에 들어간다. 함수 리터럴 · init · 메서드 값 · Origin 처리도 코드상 design D3 와 같다.
  - import 폐포 한계(`a191Alerts`)는 `localImpls`/`repoIfaces` 에만 있다. 호출 정답은 import 가 전제라 이 한계가 없다.
- **지표.** `truthA`(edges.jsonl static) · `gortex-typecheck.jsonl` · `codegraph.jsonl` · `funcs.jsonl` 로 재계산한 값이 metrics.json 과 같다.
  - CodeGraph callers: `dropped_non_calls` 합 0, `truncated` 0, `ambiguous_after` 1 건(ManualBuyBoard — struct/method union, TP 3/3 확인).
  - CodeGraph raw > TP 인 차이는 같은 호출자 함수의 여러 호출 자리를 하나로 센 결과다(plan 규칙). CodeGraph 쪽의 절단 · 정규화 실패 · ambiguous 로 기준 2 가 부풀거나 준 흔적은 없다.
- **Gortex FP 손 확인.** 다음 줄이 모두 필드 접근 또는 지역 변수였다.
  - `a110…_test.go:128`, `exit_identity_concurrency_test.go:185` (`Submit: submit`)
  - `durability.go:612`, `open_positions.go:149`, `strategy_dispatch_runtime.go:916` (지역 `set`)
  - `exitloop.go:1412`, `snapshot_test.go:207`, `operatorview/exit_line_test.go:104` (`.Orderable` 필드)
- **구성 밖 파일.** 표본 8 개 파일 모두 `//go:build tossos_testseams` 다.
- **사전 고정.** plan.md 는 결과와 같은 커밋(ecb88533d)에 들어갔다.
  - mtime 순서: plan.md 12:07:52 → 첫 질의 세션 `ctl-smoke` 시작 12:08:59. 그 앞 세션 `ctl-smoke1` 은 tools/list 만 했다(resp-001 만 있음).
  - 정답은 12:06:58 에 나왔다. m1(12:19) 과 final(12:29) 의 Gortex 칸 값이 같아서, 측정 뒤 metrics.py 를 고친 것은 판정 칸에 영향이 없다.
- **표본 재현.** `go run . sample -seed 20261205` 결과가 sample.json rows 와 같다(True, 모집단 2217).
- **하네스 자기 시험(커밋본).** 격리 GOCACHE 로 다시 돌렸다. `ok … _harness 2.714s`.
- **격리.**
  - 양성 대조 A 는 같은 `sandbox.sh` + 같은 `assert-isolation.sh` 로 돌았다. 다른 점은 `--ro-bind docker.sock` 하나다. 출력에 isolation-3 와 같은 단언 집합(`policy-mounts` 포함)이 있어서, 마지막 스크립트 판으로 돈 것이다.
  - 래퍼에 `--unshare-all` · `--remount-ro /` · 정책 파일 둘 `--ro-bind` 가 있다. 저장소 사본과 `$ISO/etc` 원본은 11 개 파일 모두 바이트가 같다.
  - Gortex 두 세션 모두 같은 sandbox.sh(mtime 11:55:17, 세션 전)로 돌았다.
  - sweep-s1(stamp 11:50:08 ~ 12:33:24)이 Gortex 실행 전 구간(11:57 ~ 12:24)을 덮는다.
- **Session note.** 원문에 있다. `/home/daniel/a227-gortex/measure/gortex-typecheck.jsonl`(130 응답 중 2), `log/ctl-smoke/resp-q0103.json` · `resp-q0107.json` 등. 인용: "You likely have enough — answer NOW with your current best candidate".
- **design 과 다르게 한 것.** `preset: ""` 는 노출만 바꾼다. 데이터 확장자 exclude 는 `.go` · `go.mod` · `go.sum` 을 건드리지 않는다. 동점 처리는 구현 칸에만 영향이 있다. 셋 다 판정 칸 무관.

## 2. 발견

### F1 P3 — CodeGraph FN 원인 서술이 반례에 막힘
- `analysis/report.md:27`
- 결함: 원인을 「필드를 거친 수신자(`r.observer.ObserveOnce`)를 못 따라감」 으로 일반화했다.
- 시나리오: 채택 결정에서 이 문장을 CodeGraph 의 체계적 결함으로 읽을 수 있다.
- 근거: CodeGraph 는 같은 `engine_test` 패키지 안의 같은 모양 호출을 잡았다.
  - `adoption_manage_forward_test.go:75,170` (`h.observer.ObserveOnce`)
  - `a092_exit_cycle_records_only_test.go:75`
  - `a197_external_opposite_buy_test.go:637` (`f.s.observer.ObserveOnce`)
  - 놓친 4 건은 모두 `a091_stop_sold_nothing_test.go`(`a091Rig` 경유)에 있다. 원인은 미확인이다.
- 수리: 「`a091_stop_sold_nothing_test.go` 의 `a091Rig.observer` 경유 4 건, 같은 모양의 다른 파일은 잡음, 원인 미확인」 으로 고친다.

### F2 P3 — 기준 4 의 문자 판정이 비어 있음
- `analysis/report.md:15`
- 결함: 결과 칸이 「Manager 판단: Gortex 탈출 아님」 뿐이다. 충족 · 미달을 적지 않았다.
- 시나리오: design V6(`design.md:102`)의 「허용 목록 밖이면 멈춘다」 가 문자 그대로 걸렸다(uv msgpack 5 · `__pycache__`). D7 기준 4 는 문자상 미충족인데 표가 판정을 흐린다. 판정 방향은 같다.
- 수리: 「문자상 미충족(V6 허용 목록 설계 누락) · 목적(Gortex 격리)은 충족」 을 둘 다 적는다.

### F3 P3 — V6 단계별 쓸기를 끝에 몰아서 함(이탈 미기재)
- `design.md:102` 대 `analysis/install/notes.md:15`(이탈 목록에 없음)
- 결함: 쓸기 셋이 모두 측정이 끝난 뒤 한꺼번에 돌았다. 그래서 멈춤 조건이 측정 전에 걸릴 수 없었다.
- 근거: `ls -l --time-style=full-iso /home/daniel/a227-gortex/post/`
  - `sweep-s1.txt 12:33:24`
  - `sweep-s4.txt 12:33:33`
  - stamp `s4-codegraph 12:24:58`
  - metrics 산출 `final/ 12:29:56`
- 수리: notes 「design 과 다르게 한 것」 에 「쓸기는 단계별이 아니라 12:33 한 번(s1 이 전 구간을 덮음)」 을 추가한다.

### F4 P3 — 자기 시험 기록과 커밋된 시험 파일의 판이 다름
- `analysis/_harness/harness_test.go`(mtime 12:37:10) 대 `analysis/measure/harness-selftest.txt:1`(실행 12:27:19), 변이 12:29:02
- 결함: 시험 파일이 기록 뒤, 커밋 9 초 전에 바뀌었다. 바뀐 내용은 기록에 없다.
- 근거:
  - 시험 이름 집합은 같다.
  - 내가 커밋본을 다시 돌린 결과: `ok … _harness 2.714s`.
  - 변이 결과는 커밋본으로 다시 재지 않았다.
- 수리: 커밋본으로 `go test -v` 와 `mutate.sh` 를 다시 돌려 기록을 갈아 끼운다.

### F5 P3 — tasks.md 체크 미갱신
- `tasks.md:11,16-28,32`
- 결함: 1.2 · 2.1 ~ 2.5 · 3.1 ~ 3.5 · 4.1 이 `[ ]` 다. 커밋(d2a217252 · af1a63bf6 · ecb88533d · 1dc4e603f)은 완료를 주장한다.
- 수리: 종결 전에 체크하고 tracker 를 다시 만든다(관례: 돌리고 → 적고 → 체크).

### F6 P3 — 구현 정답의 import 폐포 한계가 인터페이스 선정에도 닿을 수 있음
- `analysis/_harness/answers.go` `localImpls`/`repoIfaces`, `design.md:52`
- 결함: 인터페이스 패키지를 import 하지 않는 시험 패키지의 구현 타입은 세지 않는다(보고된 `a191Alerts`).
- 시나리오: 「구현 수 상위 3」 순위(plan 의 41 · 28 · 20, 동점 4)가 달라질 수 있다.
- 영향: 참고 칸뿐이다. 판정 칸 무관.
- 수리: report 41 행에 「상위 3 선정도 같은 한계 아래」 한 줄을 더한다.

### F7 P3 — 「안 봤음」 두 항목은 이제 닫을 수 있음
- `analysis/report.md:75`
- fakeBroker 2 · a136Pages: 구현이 아니다. Gortex FP 확정.
  - fakeBroker 두 개(console · verifylive)와 a136Pages 의 서명: `OrdersPageRaw(context.Context, official.OrdersFilter, string) (official.RawOrderPage, error)`
  - `execgw.OrderPager` 의 서명: `OrdersPageRaw(ctx, OrderQuery, cursor string) (OrderPage, error)`
- `/tmp/srcimporter*`: Gortex 나 a227 이 만든 것이 아니다.
  - 같은 이름 파일이 2,657 개 있고, 가장 오래된 것은 2026-12-04 21:54 다. Gortex 다운로드(12-05 11:50)보다 앞서므로 상주 호스트 생산자로 본다.
  - Gortex 는 래퍼 tmpfs `/tmp` · `TMPDIR=$ISO/tmp` 라 호스트 `/tmp` 에 쓸 수 없다.
- 수리: 「안 봤음」 에서 빼고 위 근거를 적는다.

## 3. 안 봤음
- v0.64.12 태그 소스 대조(다운로드 금지).
- Gortex 재실행으로 하는 격리 재현.
- callees · implementations · B 칸의 독립 재계산. 판정 칸(A · 시험 포함 · 호출자 · typecheck)과 기준 2 만 다시 셌다.
- 이름이 겹치는 함수(submit · set · Note · record · EntryAllowed · IssueReduction)의 정답은 rg 로 대조하지 못했다(이름 충돌). go/types 정답과 손 확인한 FP 줄만 봤다.
- pre.txt 전체 대조.
- GOCACHE 예열의 `-trimpath` 인용(V7).
- evidence.md · freeze 리뷰 본문.

## 상태
`git -C /home/daniel/tossos-work/a227 status --short` → 빈 출력. 내가 쓴 것은 scratchpad 와 그 안의 GOCACHE 뿐이다.
