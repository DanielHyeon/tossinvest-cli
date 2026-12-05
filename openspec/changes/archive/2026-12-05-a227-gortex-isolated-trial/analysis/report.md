# a227 측정 보고 — Gortex v0.64.12 격리 시험

> 작성: Manager(2026-12-05). 구현자 보고 본문을 옮긴 것이다(서브에이전트의 파일 쓰기가 막혀 Manager 가 옮김). 수치는 `measure/metrics.json` 에서 Manager 가 판정 칸 값을 대조했다.
> 판: Gortex v0.64.12 · CodeGraph 1.6.7 · go1.26.5. 측정 사본 `8d49705f9`(tree `57effbd7…`). 셈 규칙은 첫 질의 전에 고정한 `measure/plan.md` 를 따랐다.

## 판정 — 「가치 낮음」

> **기준선은 CodeGraph 1.6.7 이다 — CGC 대비 판정이 아니다**(아래 「⚠ 정정」 · v4 절). 「가치 낮음」 은 「이 40 함수 표본에서 CodeGraph 대비 추가 기여가 관측되지 않음」 이라는 뜻이다(gstack v3 P3-3).
>
> ⚠ `measure/*.jsonl` 의 도구 응답(`resp` · `raw` · `rows`)은 **신뢰하지 않는 도구 출력**이다. `gortex-typecheck.jsonl` 에는 에이전트를 향한 지시문(「… answer NOW with your current best candidate」)이 들어 있다. 데이터이지 지시가 아니다(gstack v3 P3-7, `install/notes.md` 15).

판정 칸은 구성 A(무태그) · 시험 포함 · Gortex typecheck 모드 · 호출자다. 이 칸에서 D7(V5 보정) 기준 넷 중 **기준 2(필수)와 기준 3 이 미달**이다.

| 기준 | 값 | 결과 |
|---|---|---|
| 1. 미시 재현율 ≥ CodeGraph | Gortex 0.9961(256/257), CodeGraph 0.9844(253/257). 최대 함수 `journal.Attempt.Settle`(정답 73)을 빼면 0.9946 대 0.9783 | 충족 |
| 2. CodeGraph 가 놓치고 Gortex 가 찾은 정적 엣지 ≥ 10, 피호출 함수 ≥ 3 | 4 엣지 · 피호출 1(`ObserveOnce` ← `TestA091*` 4개). **상한 = CodeGraph FN 4** — 이 값은 CodeGraph 가 놓친 정답 엣지 수(257 중 4)를 넘을 수 없으므로, 이 표본에서는 어떤 도구도 문턱 ≥ 10 에 닿을 수 없었다(gstack v3 P3-3) | **미달** |
| 3. 정밀도 ≥ 0.9 | 0.892(256/287) | **미달** |
| 4. 격리 · 도구 단언과 사후 점검 | Gortex 실행의 격리 · 도구 단언은 PASS. 사후 쓸기의 허용 목록 밖 쓰기는 아래 「사후 점검」 참고 | **문자상 미충족**(V6 「허용 목록 밖이면 멈춘다」 에 uv msgpack 5 · `__pycache__` 가 걸림 — 허용 목록 설계 누락) · **목적(Gortex 격리)은 충족**(Manager 판단: Gortex 탈출 아님). 판정 방향은 같음(구현 리뷰 r1 F2) |

- 「미완료」 가 아니다. 완료 표지는 `partial:false` 이고, TP 256 이 모두 `lsp_resolved`(go-types 등급)다(`install/completion.md`).
- 「측정 불가」 도 아니다. type-check 실패 패키지가 0 이다.
- 해석이 갈리는 곳이 하나 있다. Gortex FP 31 은 모두 `kind: references` 이고, `kind: calls` 출력은 모두 TP 다. CodeGraph 처럼 `calls` 만 세면 Gortex 정밀도는 1.000 이다. 사전 고정한 plan.md 는 종류로 거르지 않으므로 판정은 0.892 다. 어느 해석이든 기준 2 가 미달이라 판정은 같다.

### 범주별 손 확인
| 도구 · 범주 | 수 | 확인 |
|---|---|---|
| Gortex FP `references`/text_matched | 9 | 지역 변수를 메서드로 오인. 예: `a110…_test.go:128` `Submit: submit`, `durability.go:612` |
| Gortex FP `references`/ast_inferred | 22 | 모두 `ExitLineSnapshot.Orderable` 필드 접근을 `Action.Orderable` 메서드로 오인. 예: `exitloop.go:1412`, `exit_snapshot.go:520` |
| Gortex FN | 1 | `cancellationOnly` 자기 재귀 호출 누락 |
| CodeGraph FN | 4 | 4 건 모두 `a091_stop_sold_nothing_test.go` 의 `a091Rig.observer` 경유 호출. 같은 모양(필드 경유 `….observer.ObserveOnce`)의 다른 파일(`adoption_manage_forward_test.go:75,170` · `a092_exit_cycle_records_only_test.go:75` · `a197_external_opposite_buy_test.go:637`)은 잡음. 원인 미확인(구현 리뷰 r1 F1) |
| CodeGraph FP | 0 | — |
| 구성 밖(분모 제외) | Gortex 19 · CodeGraph 17 | `//go:build tossos_testseams` 파일 |

## 참고 칸

| 칸 | Gortex 재현율 / 정밀도 | CodeGraph 재현율 / 정밀도 |
|---|---|---|
| 호출자 A · 시험 제외 | 0.9859 / 0.875 | 1.000 / 1.000 |
| 호출자 B(`tossos_testseams`) · 시험 포함 | 0.9926 / 0.8725 | 0.9851 / 1.000 |
| 피호출자 A | 0.9933 / 0.897 | 1.000 / 0.9933(정규화 실패를 FP 로 치면 0.9551) |

- **callgraph 모드는 typecheck 와 결과가 같다.** 질의 130 중 126 이 같고 4 는 순서만 다르다. 바이너리에서 `callgraph` 문자열은 도움말 한 곳뿐이고, x/tools callgraph · ssa 는 들어 있지 않다. 이 판에서 그 플래그는 관측된 효과가 없다.
- **구현(인터페이스 5, 정답 110).** Gortex 는 110/110 에 정답 밖 9 를 더 냈다. 손 확인한 `official.Client` · `execgw.Issuer` · `ManualBuyBoard` · `httpapi.Stream` 은 메서드 서명이 달라 구현이 아니다(이름만 맞춘 것으로 보임). CodeGraph 는 109/110(`obs_test.failingPublisher` 누락)에 **정답 밖 4**(`ReductionIssuer` 2 — `a146CountingGuardian` · `a157EscalationCounter`, `ExitAlerter` 2 — `a159Alerts` · `a191Alerts`)를 더 냈다. `a191Alerts` 는 아래 하네스 결함에 해당하고(Gortex 도 같은 둘을 냄), 나머지 셋은 손 확인하지 않았다(gstack v3 P3-5).
- **하네스 결함 하나.** `a191Alerts` 는 `ExitAlerter` 를 구조적으로 구현하는데 정답에서 빠졌다. 그 시험 패키지가 engine 을 import 하지 않기 때문이다. 구현 칸에만 영향이 있고 판정 칸과는 무관하다. 「구현 수 상위 3」 인터페이스 선정(41 · 28 · 20, 동점 4)도 같은 한계 아래에 있다(구현 리뷰 r1 F6).

## 비용

| 항목 | Gortex(embedded MCP, 래퍼 안) | CodeGraph |
|---|---|---|
| 받은 것 | tar 61,361,041 B → 바이너리 327,928,792 B | 이미 설치됨 |
| 사전 준비 | GOCACHE 예열 19.8 s + 12.7 s(`install/smoke.txt`). `$ISO/gocache` 1,581,053,164 B(`du -sb`, 2026-12-05 20:20 — 예열 시점이 아니라 세션들 뒤 값, `measure/raw-index.txt` 「비용 원값」) | `make sdd-infra`(오프라인) |
| 색인 | `[gortex] indexed` 까지 192.1 s · 224.8 s(자체 보고 99.8 s · 124.1 s), 세션마다 다시 함 | `make sdd-sync` 30.94 s(`time -v`, `measure/raw-index.txt` 「비용 원값」) |
| 최대 RSS | 6.98 GB · 6.96 GB | 2.32 GB |
| 디스크 | 세션 중 `$ISO` 전체 최대 5,650,673,093 B · 5,705,673,408 B(증가분 아님 — `diskguard.log`, `measure/raw-index.txt` 「비용 원값」). 옛 「세션 중 +3.31 GB」 는 출처가 기록되지 않아 뺐다. 영구 ≈ 0 | `.codegraph` 262 MB |
| 질의 지연 중앙값 | 9 ms(질의 종류를 섞은 중앙값, 호출자만 14 ms) | 91 ms(질의마다 CLI 프로세스, 호출자만 93 ms) |

- 질의 지연은 도구 사이에 비교할 수 없다. Gortex 는 떠 있는 MCP 세션의 응답 시간이고, CodeGraph 는 질의마다 CLI 프로세스를 띄운 시간이다(gstack v3 P3-4).

## 격리 · 사후 점검(design D1 · D2 · V2 · V6)

- **격리 단언 PASS.**
  - IP 리터럴 연결은 ENETUNREACH 였다.
  - 연결 가능한 소켓 0, PID 5.
  - 양성 대조 A ~ D 는 모두 탐지됐다. docker 요청은 `_ping` 1 회뿐이었다.
  - 노출 도구 14 와 쓰기 효과 도구 71 의 교집합은 0 이다. 숨긴 `write_file` · `tools_search` 를 부르면 거절됐다.
- **멈춤 조건 해당 없음:** 체크섬은 두 출처가 일치했다. tar 판정 PASS(첫 FAIL 은 판정 스크립트의 로캘 정렬 결함, `LC_ALL=C` 로 다시 쟀음). `$ISO` 최대 9,924,874,660 B 로 10 GB 미만이다. `~/.claude*` · `~/.codex` · `~/.codegraph` 와 primary checkout 은 사전 · 사후가 같다. 단 primary checkout 은 `git status --porcelain --ignored` 해시 해상도다(무시 디렉터리 내부 미포함 — 쓸기도 `/mnt/D` 는 다른 파일시스템이라 안 봄, `install/notes.md` 16, gstack v3 P3-10).
- **허용 목록 밖 쓰기 — a227 단계의 부산물이고, Gortex 실행이 아니다.**
  - `make sdd-infra` 가 `~/.cache/uv/interpreter-v4/…/*.msgpack` 5 개를 만들었고, `make sdd-sync` 가 worktree `tools/sdd/__pycache__/` 를 만들었다. 둘 다 Manager 가 지시한 3.4 의 저장소 표준 도구 부산물이다. design V6 허용 목록에서 빠진 것은 **설계 누락**이다. 파일은 지웠고 sha256 은 `install/post.txt` 에 있다.
  - 쓸기 뒤 `go vet` 를 GOCACHE 지정 없이 돌려 `~/.cache/go-build` 에 썼다(캐시, 되돌리지 않음).
  - **Manager 판단:** 기준 4 의 목적(Gortex 가 격리를 벗어나는지)은 위 격리 단언이 증명한다. 목록 밖 쓰기는 래퍼 밖 Manager 지시 단계에서 생겼고 해가 없는 캐시 · 바이트코드다. 판정을 바꾸지 않는다.
  - 12:18 ~ 12:25 의 `~/.cache/go-build` 59.6 GB → 1.3 GB 감소는 **사용자 승인 디스크 정리(Manager 의 `go clean -cache`)** 다. 구현자 보고의 「주체 미확인」 을 Manager 가 확인했다.

## 위험 · 관측

1. **서명 검증 없음.** 체크섬 두 출처가 모두 GitHub 이라 전송 무결성만 보였다.
2. **응답에 에이전트 지시문이 붙는다.** Gortex 응답 JSON 뒤에 「answer NOW …」 같은 「Session note」 가 붙는다. 하네스는 버렸지만, 에이전트 MCP 로 붙이면 도구 출력에 지시가 섞인다(프롬프트 주입 표면).
3. **기본값이 위험 쪽이다.** 설정 없이 쓰면 core preset 도구 30 개가 노출되고 json · md 까지 색인해 디스크가 7 GB 를 넘는다. 구현은 `preset: ""` 와 데이터 파일 제외로 바로잡았다(design 의 「preset 없음」 과 같은 취지).
4. **표본이 작다.** 함수 40, 정답 257 엣지다.
5. **design 과 다른 해석.** design 표본의 `execgw.ReductionIssuer` 는 없어 `engine.ReductionIssuer` 로 읽었다(V7 이 이미 정정함). 구현 수 셋째 자리 4 개 동점은 사전순으로 골랐다.
6. **안 봤음 · 미실측:** `v0.64.12` 태그 소스 재대조(승인 밖 다운로드), daemon · 증분 갱신 · 지속 색인 · 임베딩 · Go 외 언어.
7. **닫음(구현 리뷰 r1 F7 근거):** 구현 칸 `fakeBroker` 2(console · verifylive) · `a136Pages` 는 구현이 아니다 — 서명 `OrdersPageRaw(context.Context, official.OrdersFilter, string) (official.RawOrderPage, error)` 대 `execgw.OrderPager` 의 `OrdersPageRaw(ctx, OrderQuery, cursor string) (OrderPage, error)`, Gortex FP 확정. `/tmp/srcimporter*` 는 Gortex · a227 산출이 아니다 — 같은 이름 파일 2,657 개 중 가장 오래된 것이 2026-12-04 21:54 로 Gortex 다운로드(12-05 11:50)보다 앞서고, Gortex 는 래퍼 tmpfs `/tmp` · `TMPDIR=$ISO/tmp` 라 호스트 `/tmp` 에 쓸 수 없다.

## 사용자 결정 선택지

1. 채택 change 를 연다. D7 판정과 어긋나므로 별도 근거가 필요하다.
2. 보류한다. 다음 Gortex 판에서 같은 하네스 · 표본으로 다시 잰다.
3. CGC 를 대체 없이 은퇴시킨다. 슬롯은 CodeGraph 1.6.7 과 `rg` 로 둔다.

원문: `measure/`(metrics.json · per-function.tsv · categories.jsonl · plan.md), `install/`(pre · smoke · post · completion · notes). 커밋하지 않은 큰 원문은 `/home/daniel/a227-gortex/` 에 있다(경로와 sha256 은 `measure/raw-index.txt`).

## 사용자 결정 (2026-12-05)

**「1」 — 보류.** CGC 슬롯은 지금처럼 비워 둔다(`not-applicable: CGC 미가동`). 다음 Gortex 판이 나오면 같은 하네스(`analysis/_harness/`) · 같은 표본(`measure/sample.json`, 시드 `20261205`) · 같은 판정 칸 · 같은 D7 기준으로 다시 잰다. 그때는 판 고정 · 다운로드 · 설치 승인을 다시 받는다.

## ⚠ 정정 (2026-12-05, 사용자 지적 「CodegraphContext와 비교 하라고 했던건데」)

이 보고의 기준선은 **CodeGraph 1.6.7** 이다. 사용자 요청은 「codegraphcontext 대신 Gortex」, 곧 **CGC 와의 비교**였다. design D5 · D7 이 기준선을 CodeGraph 로 잡은 것은 Manager 의 설계 오류다. 그러므로 위 「가치 낮음」 은 「CodeGraph 대비 추가 이득이 작다」 는 뜻일 뿐이고, CGC 대체 여부에 대한 판정이 아니다. 위 「보류」 결정은 재질의 대상이다.
그대로 유효한 것: 정답 대비 Gortex 의 절대 수치(판정 칸 재현율 0.9961 · 정밀도 0.892), 격리 결과, 비용, 위험 관측.

---

# v4 — CGC 기준선 측정 (2026-12-05, 사용자 「1번으로 진행해」 · design v6 X1 ~ X10 · Manager 결정 Y1 · Y2)

> **이 측정은 Gortex 와 CGC 의 우열만 판정한다. 대체 여부는 판정하지 않는다.**
>
> **판정이 셈법에 민감함.** 사전 등록 셈법(Gortex 기본 출력 0.892)으로는 A2 가 거짓이라 「혼재」 다. 그러나 Gortex 를 `kind: calls` 만 세면(1.000) CGC 세 변형 모두에 대해 A2 가 참으로 뒤집혀 결과가 「나음」 이 된다(아래 「민감도」).
>
> **판정이 표본 함수 하나에도 민감함(판정에는 안 씀, gstack v4 P3-1 — `per-function.tsv` 판정 칸에서 40 함수를 하나씩 빼 재계산).** 뒤집히는 것은 둘뿐이다. `engine.Context.ExitObserver` 를 빼면 Gortex 만 찾은 엣지가 24 → 8(피호출 5)이라 A1 거짓 → 「나음 아님」. `exitpolicy.Action.Orderable` 을 빼면 Gortex 정밀도 246/255 = 0.9647058823529412, CGC 223/233 = 0.9570815450643777 이라 A2 참 → 「나음」. 나머지 38 함수는 어느 것을 빼도 「혼재」 그대로다.

**관측(판정 아님, 잰 범위만 — Y2.4 · Y2.5):**
- index1 · index2 는 격리 래퍼 안에서 버퍼 풀만 비기본값 2048 MiB(`CGC_EMBEDDED_BUFFER_POOL_MB=2048`, 운영 엔진 보호용으로 고른 값)로 돌렸다. 둘 다 SIGSEGV 로 끝났다(rc 139, 1:03:29 · 1:03:53, 최대 RSS 16,008,808 KiB · 16,214,608 KiB — `time -v` 의 kbytes 는 KiB, ≈ 16.39 GB · 16.60 GB). cgc 0.6.13 의 실제 기본 풀은 이 호스트에서 4 GiB 이므로 이것은 「비기본 풀 2048 에서 2/2 크래시」 다.
- index3 는 같은 래퍼에서 풀 env 를 설정하지 않고 돌렸다(풀만 cgc 기본 — 백엔드는 세 판 모두 Kùzu 로 명시, 0.6.13 기본은 falkordb). 시작 순간 MemAvailable 24,469,760 kB 로 계산한 예상 풀은 4,294,967,296 B 다. cgc 는 실제 값을 기본 로그 수준에서 찍지 않으므로 이 값은 소스 규칙으로 계산한 것이다. 결과는 **rc 0 완료**, 2:18:38 · 최대 RSS 26,698,936 KiB(≈ 27.3 GB = 25.5 GiB) 다(`measure/cgc-index3.txt`).
- 크래시 두 판은 같은 코드 위치(`_kuzu.cpython-314-x86_64-linux-gnu.so` + `0x64ebd2`)에서 끝났다. 다른 점도 있다.
  - 잘못된 주소값이 다르다. index1 은 `segfault at 108`(null 근처 역참조), index2 는 `general protection fault` 다.
  - 직전 메모리 경로가 다르다. index1 은 끝까지 높았다(마지막 표본 15:35:53 rss 15,908,096 KiB ≈ 16.29 GB). index2 는 최대 16,214,608 KiB(≈ 16.60 GB, `time -v`) 뒤 떨어져 마지막 표본 16:45:51 에 9,109,148 KiB(≈ 9.33 GB)였다.
  - 결정성은 n = 2 로 확정되지 않았다.
- 풀 크기와 크래시의 인과는 가르지 않았다. 표본은 2048 에서 크래시 2 회, 기본(계산값 4 GiB)에서 완료 1 회뿐이고, 래퍼 밖 대조군은 없다. 참고로 cgc 의 `core/database_embedded_kuzu.py:94-100` docstring 은 LadybugDB(Kùzu 계열)가 풀 예약을 뒷받침하지 못할 때 SIGSEGV 로 죽은 사례를 적어 두었다.
- 같은 표본에서 Gortex v0.64.12 typecheck 는 `[gortex] indexed` 까지 192.1 s · 224.8 s, 최대 RSS 6.98 GB 였다(v3 비용 표).

## 축 A 판정 — 「혼재」

질문(W8 표기): 「CGC 0.6.13(2026-12-03 설치, 주체 미확인) · Kùzu 백엔드(비기본 — 0.6.13 기본은 falkordb) · 기본 버퍼 풀(index3) · tree-sitter · 격리 HOME · 격리 래퍼 안 대신 Gortex v0.64.12 typecheck 를 쓸 만큼 Gortex 가 나은가」.

| 축 A | 결과 |
|---|---|
| 나음(A1 ∧ A2 ∧ A3) | 「Gortex 가 CGC 보다 나음. 단 대체 · 무대체 은퇴 · 보류는 이 측정이 가르지 못함(슬롯 기여 판별 불가) — 비용 · 위험과 함께 사용자 결정」 |
| **혼재(A1 ∧ ¬A2 ∧ A3)** | **「Gortex 가 CGC 가 놓친 정적 정답 엣지 24 개를 찾지만(CGC 만 찾은 것 1 — TP 차 23) 정밀도는 CGC 가 높음(Δ 0.06686167390774433) — 우열 판정 안 함, 사용자 결정」 ← 이번 결과** |
| 나음 아님(¬A1 ∧ A3) | 「CGC 대비 Gortex 의 재현 이득이 문턱 미만 — 대체 이득 없음」 |
| 측정 불가(¬A3) | 「측정 불가」 |

판정 칸(구성 A · 시험 포함 · 호출자, 정답 257 엣지, `measure/metrics.json`):

| 도구 | TP | FP | FN | 재현율 | 정밀도 |
|---|---|---|---|---|---|
| Gortex v0.64.12 typecheck(기본 출력) | 256 | 31 | 1 | 0.9961089494163424 | 0.89198606271777 |
| CGC 0.6.13(`CALLS ∪ HEURISTIC_CALLS`, index3) | 233 | 10 | 24 | 0.9066147859922179 | 0.9588477366255144 |
| CodeGraph 1.6.7(참고) | 253 | 0 | 4 | 0.9844357976653697 | 1.0 |

- **A1 충족.** CGC 가 놓치고 Gortex 가 찾은 정적 정답 엣지는 24(≥ 10)이고, 피호출 함수는 6(≥ 3)이다.
  - 피호출별 수: `engine.(*Context).ExitObserver` 16, `execgw.(*Issuer).IssueReduction` 2, `journal.(*Attempt).Settle` 2, `journal.SegmentedAggregates.Note` 2, `engine.inDoubtSettle.record` 1, `journal.(*SendTracker).set` 1.
  - 반대로 CGC 만 찾은 엣지는 1 이다(`cancellationOnly` 자기 재귀 — v3 의 Gortex FN 1 건과 같은 것).
- **A2 거짓.** Gortex 0.89198606271777 < CGC 0.9588477366255144.
- **A3 충족.** 네 조건이 모두 맞다.
  1. 완료(X3 · X4, `cgc-index3.txt` §8): rc 0, Go 파싱 실패 줄 0, W2.2 집합 대조 133/133 · 2,450/2,450(리뷰 r2 예측과 같음), `CALLS` 91,697 + `HEURISTIC_CALLS` 21,937 > 0, 배관 단언 `same_pkg_direct` 있음.
  2. `norm_fail` 비율 0.0(원 항목 405). `strip_fail` · `no_answer_range` · 비 Go 호출자 FP 도 모두 0.
  3. 격리 구조 단언 PASS(`cgc-smoke.txt`, 같은 래퍼 골격).
  4. CGC 정밀도가 None 이 아님.
- **남은 단서 둘.**
  - X4.2 「DB Function 수 = 요약표 Function nodes」 는 글자상 맞지 않는다(25,623 대 25,202). 차 421 은 cgc 가 Python 파일마다 만드는 합성 `<module>` 함수이고, 요약표는 그것을 뺀다(`tools/indexing/pipeline.py:68-76`). DB 실측 `<module>` 은 421 개이고 전부 `.py` 다. 그래서 셈 정의 차이로 읽었다. **Manager 판단: 수용** — 셈 정의 차이 말고는 일치하므로 「읽은 DB = 색인한 DB」 라는 X4.2 의 목적을 충족한다(`verify/manager-v4.md` §2.2).
  - 보고용 양성 대조 `cross_pkg` · `test_file` 은 CGC 에 없다. r2 N4 에 따라 CGC FN 으로 셌다.
- **CodeGraph 미탐 4 중 찾은 수(X2):** Gortex 4/4 · CGC 4/4(`TestA091*` → `ObserveOnce` 4 건). 축 B 는 X2 에 따라 판정에서 뺐다.
- **앞선 「측정 불가」 의 성격(리뷰 v4-r1 P2, Y2.5).** index1 · index2 만으로 낸 직전 판정 「측정 불가」 는 다음 경로로 나왔다: 도구 측 실패 → CGC 출력 0 → 정밀도 None(TP + FP = 0) → X5 · N13 → A3 실패.
  - 같은 출력 0 을 r2 N4 대로 FN 으로 셌다면 A1 은 자명하게 충족됐다(Gortex 만 찾은 엣지 256 · 피호출 40).
  - 즉 도구 결함이 「측정 불가」 로 바뀌면 그 도구에 유리하게 기운다. 이것은 r2 N4 가 경고한 것과 같은 모양의 비대칭이고, N13 경로로 남아 있다.
  - 이번 index3 결과는 이 경로를 거치지 않는다.

### 민감도(X5 — 판정 칸, 판정에는 안 씀)

| CGC 변형 | CGC TP · FP · FN | CGC 재현율 | CGC 정밀도 | A1(Gortex 만 · 피호출) | A2 대 Gortex 0.892 | A2 대 Gortex `calls` 만 1.000 |
|---|---|---|---|---|---|---|
| 기본 `CALLS ∪ HEURISTIC_CALLS`(사전 등록) | 233 · 10 · 24 | 0.9066147859922179 | 0.9588477366255144 | 24 · 6 충족 | 거짓 | **참** |
| `CALLS` 만(tier ≤ 7) | 183 · 6 · 74 | 0.7120622568093385 | 0.9682539682539683 | 74 · 19 충족 | 거짓 | **참** |
| `EXTRACTED` 만 | 47 · 0 · 210 | 0.1828793774319066 | 1.0 | 210 · 21 충족 | 거짓 | **참**(1.0 ≥ 1.0) |

- CGC 판정 칸에서 `precision_not_in_package_as_fp` · `precision_normfail_as_fp` 는 기본 정밀도와 같다(`no_answer_range` 0 · `norm_fail` 0).
- Gortex FP 31 은 모두 `kind: references` 다(v3). `calls` 만 세면 Gortex 정밀도는 1.0(256/256)이고, 그때 A2 는 세 변형 모두에서 참이다. 사전 등록 셈법은 종류로 거르지 않으므로 판정은 「혼재」 다.
- CGC 분모 제외: 구성 밖 32. 모두 `//go:build tossos_testseams` 파일이다(예: `a150_exit_protection_test.go` · `strategycoordinator/coordinator_test.go` · `a218_trailing_floor_internal_test.go`).

### 범주별 손 확인(CGC 판정 칸 — 범주마다 3 건, 측정 사본에서 줄을 읽음)

**CGC FP 10.** 내역은 IssueReduction 4(CALLS/INFERRED) · submit 3(HEURISTIC 2 · CALLS 1) · EntryAllowed 3(HEURISTIC 2 · CALLS 1)이다. 확인한 셋은 모두 **이름은 같고 대상이 다른** 연결이었다.
1. `journal/durability_test.go:563` `submit(a)`: 지역 클로저(544 행 `submit := func(a *Attempt)`)인데 `engine.ExitObserver.submit` 으로 이었다(CALLS/INFERRED).
2. `execgw/a136_daily_buy_test.go:47` `rig.guardian.IssueReduction(…)`: 실제 대상은 `execgw.(*RiskGuardian).IssueReduction`(`riskguardian.go:587`)인데 `(*Issuer).IssueReduction` 으로 이었다.
3. `engine/a083_block_releases_itself_test.go:81` `h.tracker.EntryAllowed("kr", …)`: 실제 대상은 `reconcile.(*Tracker).EntryAllowed`(`mismatch.go:1345`)인데 서명이 다른 `protection.(*Controller).EntryAllowed()` 로 이었다(HEURISTIC/AMBIGUOUS).

**CGC FN 24.** FN 24 중 16 이 `(*Context).ExitObserver` 이고, 이 이름은 타입 `engine.ExitObserver` 와 겹친다. 확인한 셋:
1. `cmd/tossctl/engine.go:677` `ectx.ExitObserver(…)`: 그 줄에서 나가는 CGC 호출 관계가 0 건이다. 원인은 확인하지 않았다. 색인 stdout 의 「Skipped 2550 unresolved call relationship(s): ambiguous_function_target」 과의 관계도 확인하지 않았다.
2. `engine/exitloop.go:1816` 과 3. `engine/a197_external_opposite_buy.go:187` 의 `(&execgw.Issuer{…}).IssueReduction(…)`(두 줄에 걸친 호출): CGC 는 같은 이름의 시험 가짜 `a111_flat_exit_observation_test.go:71` 의 `IssueReduction` 으로 이었다(CALLS/INFERRED). 대상이 틀려 정답 쪽은 FN 이 됐다.

**구성 밖 32(분모 제외):** `tossos_testseams` 태그 파일(위).

### 참고 칸(CGC, index3)

| 칸 | CGC 재현율 / 정밀도 | Gortex | CodeGraph |
|---|---|---|---|
| 호출자 A · 시험 제외 | 0.9295774647887324 / 1.0 | 0.9859 / 0.875 | 1.000 / 1.000 |
| 호출자 B(`tossos_testseams`) · 시험 포함 | 0.9070631970260223 / 0.9277566539923955 | 0.9926 / 0.8725 | 0.9851 / 1.000 |
| 피호출자 A · 시험 포함 | 0.9463087248322147 / 0.7877094972067039 | 0.9933 / 0.897 | 1.000 / 0.9933 |

## 격리 · 공유 영역 (W7 · X7 · V6) — 통과(호스트 문법 캐시 변화 1 건 — Manager 판단: a227 이 쓴 것 아님, `verify/manager-v4.md` §2.1)

- smoke 단언은 전부 PASS 다(`install/cgc-smoke.txt`): 오프라인 `get_language('go')` · 캐시 700 · IP 리터럴 연결 실패 · 소켓 0 · PID 5 · `~/.codegraphcontext` · `~/.cache` 부재 · `--remount-ro` EROFS.
- index3 래퍼가 smoke 판과 다른 곳은 둘뿐이다: DB 디렉터리 선택(db · db2 · db3)과 풀 env 생략 선택(`cgc-index3.txt` §1 diff 원문). 래퍼 안 env 전체를 덤프했고(§3), `CGC_EMBEDDED_BUFFER_POOL_MB` 는 없다.
- 공유 영역 `~/.codegraphcontext` 메타데이터(56 항목, 내용 열기 0)는 사전 · 세 색인 전후 · 사후 네 번 모두 같다(sha256 `94ce06db…`). 점검 시점마다 다른 세션의 cgc 프로세스는 0 이었고, pgrep 양성 대조는 DETECTED 다.
- 사본 대 `git archive` 차이 0(세 번). 격리 문법 캐시 사본만 쓰였고, 새 다운로드는 0 이다.
- **⚠ 호스트 문법 캐시:** `~/.cache/tree-sitter-language-pack/v1.28.1/libs/libtree_sitter_java_orchard.so` 가 index3 실행 창 안(17:25:27)에 새로 생겼다.
  - cgc 가 쓰지 않았다고 본 근거: 래퍼는 호스트 `~/.cache` 를 바인드하지 않는다. 격리 사본 libs/ 에는 java 가 없고 mtime 은 14:33:26 그대로다. 측정 사본에는 `.java` 가 없다.
  - 같은 때 `~/.config/relate/telemetry-spool-….jsonl`(17:25:02)이 생겼다. 주체는 미확인이다(`install/cgc-post.txt` 3 차).
  - **Manager 판단(`verify/manager-v4.md` §2.1): a227 이 쓴 것이 아니다**(래퍼 바인드 · 캐시 디렉터리 생성 시각 12-03 · 12-03 에 받은 문법 · 측정 사본에 java 없음). 쓴 주체는 미확인(다른 세션)이고 멈춤 조건이 아니다.
  - 한계: 실행 중 프로세스 회계(누가 그 순간 파일을 열었나)는 없다. 근거는 바인드 구조와 시각뿐이다.
- V6 쓸기 UNLISTED 분류의 확인 주체는 차수마다 다르다.
  - 1 차 418: Manager 확인(Y1.5).
  - 2 차 31,370: 구현자 분류 + 구현 리뷰 v4-r1 표본 확인 + **Manager 판단: a227 아님** — 3 차와 같은 범주 근거(cargo · rustup · uv · vscode, a227 경로 없음)(`verify/manager-v4.md` §2.4).
  - 3 차 추가 169,718(그중 169,382 가 다른 세션의 `~/.cache/rustdesk-build`): 구현자 분류 + **Manager 판단: a227 아님**, Manager 는 경로 범주만 봄(`verify/manager-v4.md` §2.3).
  - 쓸기는 각 실행이 끝난 뒤에만 돌았다(P3-7).
- 운영 엔진 보호용 메모리 감시(MemAvailable < 4 GiB → cgc TERM)는 세 판 모두 발동하지 않았다. 판마다 덮은 범위가 다르다.
  - index1: 14:32 ~ 15:04 는 감시가 없었다.
  - index2: 시작 직후부터 덮었다.
  - index3: 0 초부터 10 초 간격으로 덮었다.
  - 표본 중 최소 MemAvailable(표본 사이 최저점은 놓칠 수 있음): index2 10,918,416 KiB, **index3 4,353,048 KiB(10 초 표본 중 최소 — 문턱보다 158,744 KiB ≈ 155 MiB 위, 19:17:35)**. index3 표본 최대 RSS 26,640,680 KiB 는 `time -v` 최대 26,698,936 KiB 보다 작다.

## 비용

| 항목 | Gortex v0.64.12(typecheck, 래퍼 안) | CodeGraph 1.6.7 | CGC 0.6.13(Kùzu · tree-sitter, 래퍼 안) |
|---|---|---|---|
| 설치 | 바이너리 327,928,792 B(새로 받음) | 이미 설치됨 | 이미 설치됨(venv `du -sb` 264,054,077 B), 문법 캐시 사본 23,741,029 B(bundle 23,711,048 + manifest 29,981) + 풀린 libs/ 6,406,168 B = 격리 캐시 디렉터리 `du -sb` 30,147,197 B(원줄 `install/cgc-post.txt` 「P3-4」) |
| 색인 대상 | 데이터 파일 제외 설정 | 저장소 | 28,674 파일(.go 2,706 · .md 15,577 · .json 7,161 · .txt 2,315 · .py 421 등 — cgc 기본 무시 규칙만) |
| 색인 벽시계 | 192.1 s · 224.8 s(`[gortex] indexed` 까지), GOCACHE 예열 32.5 s 별도 | 30.94 s(`make sdd-sync`) | **index3(기본 풀) 2:18:38 완료**. 비기본 풀 2048: 1:03:29 · 1:03:53, 둘 다 rc 139 미완 |
| 최대 RSS | 6.98 GB · 6.96 GB | 2.32 GB | index3 26,698,936 KiB(≈ 27.3 GB = 25.5 GiB). index1 · 2: 16,008,808 KiB · 16,214,608 KiB(≈ 16.39 · 16.60 GB) |
| CPU 시간 | — | — | index3 User 5818.68 s + Sys 604.77 s. index1 · 2: User 2909.31 s + Sys 310.54 s · User 3154.91 s + Sys 445.32 s |
| 디스크 | 세션 중 `$ISO` 전체 최대 5,705,673,408 B(v3 비용 표 — 옛 「+3.31 GB」 는 출처 미기록이라 뺌), 영구 ≈ 0 | `.codegraph` 262 MB | index3 DB 344,649,728 B. 미완 DB 286,285,679 B · 286,278,607 B(db 만 1 GiB 읽기 버퍼로 열어 봤고 안 열림, db2 는 시도 안 함) |
| 질의 지연 중앙값 | 9 ms(호출자만 14 ms) | 91 ms(질의마다 CLI 프로세스, 호출자만 93 ms) | 13.7 ms(`elapsed_s` 중앙값 0.0137, 최대 0.0304, 호출자 · 피호출자 섞은 질의 80, 호출자만 22.65 ms · 피호출자만 6.6 ms, 한 프로세스, 읽기 버퍼 1 GiB — X8 그대로 충분) |

- **질의 지연은 도구 사이에 비교할 수 없다.** CGC 값은 하네스(`query_cgc.py`)가 Kùzu 를 직접 읽은 시간이다(cgc CLI · MCP 경로 아님). 대상 노드 조회는 빼고 쟀다. CodeGraph 는 질의마다 CLI 프로세스를 띄운 시간이고, Gortex 는 떠 있는 MCP 세션(`mcpdrive`)의 tools/call 응답 시간이다(`query_gortex.py`). 측정 경로가 셋 다 다르다.
- 색인 비용도 색인 대상 범위가 다르다: Gortex 는 데이터 파일 제외 설정, CGC 는 `.md` 15,577 · `.json` 7,161 · `.txt` 2,315 까지 색인했다.
- RSS 단위: `time -v` 의 kbytes 는 KiB 다. v3 칸의 Gortex 6.98 GB · 6.96 GB 는 원값 6,980,832 · 6,961,628 KiB(`install/smoke.txt`)를 10^6 으로 나눈 값이라 같은 셈이면 CGC index3 는 26.70 이다. 실제 GB 로는 Gortex ≈ 7.15 GB, CGC ≈ 27.3 GB 다(비율은 같음).

## 판 · SHA

- 판:
  - CGC `CodeGraphContext 0.6.13`(래퍼 안 `cgc --version`), Python 3.14.5(uv), kuzu 0.11.3, tree-sitter-language-pack 1.28.1(번들 sha256 `ac760fc6…c6463e`).
  - Gortex v0.64.12(`bin/gortex` sha256 `f7f412a0…d03e`) · CodeGraph 1.6.7 · go1.26.5.
- 측정 사본: `git archive 8d49705f9842212ed862791999d2a059a04e6ae4`(tree `57effbd76062261e89c19bacee1358ed4560eb10`) → `$ISO/cgc/snap/TossOS`.
- 설정:
  - 세 판 모두 Kùzu 백엔드(비기본 — 0.6.13 기본은 falkordb) · 기본 버퍼 풀(index3) / 버퍼 풀 2048(index1·2) · tree-sitter · 격리 HOME. 0.6.13 기본 백엔드는 falkordb 다(`cli/config_manager.py:86-87`, Unix 에서는 FalkorDB Lite — `core/__init__.py` docstring).
  - index3: `DEFAULT_DATABASE=kuzudb` · `CGC_RUNTIME_DB_TYPE=kuzudb` · `SCIP_INDEXER=false` · `ENABLE_AUTO_WATCH=false` · `CGC_IGNORE_PROJECT_ENV=1` · `CGC_RUNTIME_DB_PATH=$ISO/cgc/db3/kuzudb`, `CGC_EMBEDDED_BUFFER_POOL_MB` 없음, 격리 HOME(공유 `.env` 안 읽음).
  - index1 · index2: 같은 설정에 `CGC_EMBEDDED_BUFFER_POOL_MB=2048` 이 더해졌다. 다만 이 값은 래퍼 기본값과 호출 셸에 변수가 없었다는 데서 나온 추정이다(래퍼 안 env 덤프 없음 — `cgc-index2.txt` 미증명 2).
- 원문:
  - `measure/cgc.jsonl`(질의 80, sha256 `bba0c7aa…d1edcd`).
  - `measure/metrics.json`(sha256 `436de32b…2fd87`) · `per-function.tsv` · `categories.jsonl`. v3 칸은 v3-rerun 과 같다. 바뀐 것은 `codegraph_missed` 에 `found_by_cgc*` 두 필드가 더해진 것뿐이다.
  - `measure/cgc-index{,2,3}.txt`.

## 위험 · 판 주의 (W8)

1. **이 기준선은 「CGC 0.6.13(2026-12-03 설치, 주체 미확인) · Kùzu 백엔드(비기본 — 0.6.13 기본은 falkordb) · 기본 버퍼 풀(index3) / 버퍼 풀 2048(index1·2) · tree-sitter · 격리 HOME · 격리 래퍼 안」 이다.** 기본 백엔드 FalkorDB(Lite)는 재지 않았다(Y1.4 범위 밖). 엣지 추출은 쓰기(writer) 전에 파서 · 해소기(resolver)가 하므로 엣지는 백엔드와 무관할 개연성이 있지만, 이것은 측정하지 않았다. 비용 · 크래시 관측은 Kùzu 판에만 해당한다. TossOS 가 CGC 를 쓰던 당시(~12-02)의 판 · 설정과 같다는 증거는 없다(공유 `.env` 는 안 읽음).
2. WORKFLOW 「CodeGraphContext 현재 상태」 는 12-03 이후 변화(0.6.13 · relate)를 반영하지 않는다.
3. **운영 호스트 메모리.**
   - Kùzu 백엔드 · 기본 버퍼 풀(index3) CGC 색인은 2 시간 넘게 돌며 최대 RSS 26,698,936 KiB(≈ 27.3 GB = 25.5 GiB)를 썼다. 그동안 MemAvailable 은 운영 엔진 보호 문턱(4 GiB)보다 표본 기준 155 MiB 위까지 내려갔다(10 초 표본 중 최소 — 표본 사이 최저점은 놓칠 수 있음). FalkorDB(Lite) 판의 비용은 재지 않았다. 같은 호스트에서 다시 색인하는 것(재가동 · 재측정)은 운영 엔진 메모리에 직접 위험하다.
   - 비기본 풀 2048 에서는 2/2 크래시가 났다. 크래시 원인(Kùzu 결함 · 입력 · 풀 크기)은 가르지 않았다.
   - 세 판의 실행 창 모두에 NVIDIA 드라이버 `NV_ERR_NO_MEMORY` 커널 줄이 있었다(index1 41 · index2 10 · index3 121 줄). 관계는 확인하지 않았다.
4. SCIP 모드는 측정하지 않았다(`scip-go` 미설치 — 외부 도구 도입은 사람 승인 사항).
5. CGC FP · FN 손 확인 표본(각 3)은 모두 이름 기반 연결(같은 이름 · 다른 수신자, 시험 가짜)이었다. 표본이 작아 전체 원인 분포를 말하지는 못한다.
6. **열린 질문(사람이 할 일):** 공유 설정 키 이름 대조 `grep -oE '^[A-Z_]+=' ~/.codegraphcontext/.env`(값 없음), 그리고 `DEFAULT_DATABASE` 값 확인 — TossOS 가 쓰던 CGC 의 백엔드가 falkordb 인지 kuzudb 인지(선택지 2 의 「현 설정」 이 무엇인지 정함). 에이전트는 열지 않았다.

## 사용자 결정 선택지

1. **보류 유지.** CGC 슬롯은 지금처럼 비워 둔다(`not-applicable: CGC 미가동`). 다음 판(Gortex 또는 CGC)에서 같은 하네스 · 표본으로 다시 잰다.
2. **CGC 를 현 설정(= 이번에 잰 「Kùzu 백엔드(비기본 — 0.6.13 기본은 falkordb) · 기본 버퍼 풀(index3) · tree-sitter · 격리 HOME」)으로 다시 가동한다.** TossOS 가 쓰던 당시 백엔드는 확인되지 않았다(위험 6).
   - 근거 후보: 판정 칸 정밀도 0.9588 > Gortex 0.892.
   - 대가: 재현율 0.9066 < Gortex 0.9961. 색인 2:18:38 · RSS 26,698,936 KiB ≈ 27.3 GB(위험 3). 비기본 풀 2048 에서는 2/2 크래시.
3. **Gortex 채택 change 를 연다.**
   - 근거 후보: CGC 가 놓친 정적 정답 엣지 24 개(피호출 6)를 찾음(CGC 만 찾은 것 1 — TP 차 23), `calls` 만 셀 때 정밀도 1.0, 작은 색인 비용(192.1 s · 6.98 GB — 단 색인 대상 범위가 다름: Gortex 는 데이터 파일 제외, CGC 는 `.md` · `.json` · `.txt` 포함).
   - 대가: v3 D7(CodeGraph 대비)은 「가치 낮음」 이었고, 사전 등록 셈법의 A2 는 거짓이다. 별도 근거가 필요하다.
4. **CGC 를 대체 없이 은퇴시킨다.** 슬롯은 CodeGraph 1.6.7 과 `rg` 로 둔다(이 측정은 슬롯 기여를 판별하지 못함 — X2).

## 사용자 결정 (2026-12-05, v4 뒤) — CGC 무대체 은퇴

- Manager 가 채팅에서 물은 목록의 「1. CGC 를 대체 없이 은퇴(권장)」 에 사용자 「1번으로 진행해, 디렉터리 삭제도 승인」. 이 목록의 1 은 위 「사용자 결정 선택지」 의 **4** 와 같다(번호가 다름에 주의).
- 뜻: SDD 4단계 CodeGraphContext 슬롯을 없앤다. 슬롯은 CodeGraph 1.6.7 과 `rg` 로 둔다. Gortex 는 채택하지 않는다.
- Manager 가 든 근거: 이 호스트에서 CGC 색인 1 회 2:18:38 · RSS ≈ 27.3 GB(운영 엔진 보호선 위 155 MiB 까지 내려감), 판정 칸 재현율 CGC 0.907 < CodeGraph 0.984, Gortex 대 CGC 축 A 는 「혼재」 이고 표본 함수 하나를 빼면 뒤집힘(근거가 약함).
- 실행은 a227 범위 밖이다: TossOS 문서 · spec · 도구에서 CGC 를 걷어내는 일은 별도 change(a228)로 한다. 호스트의 cgc 설치 · `~/.codegraphcontext` · redis 는 다른 프로젝트와 공유하므로 a228 범위에서도 건드리지 않는다.
- `/home/daniel/a227-gortex`(4.1 GB)는 승인대로 2026-12-05 삭제했다(`rm -rf` rc 0, 디렉터리 없음 확인). 그래서 `verify/recompute_cgc.py` · `verify/recompute_v3.py` · `_harness/metrics.py` 의 기본 입력(정답 `answers/A` · base 목록)이 이제 없다 — 커밋된 원문(`measure/`)과 결과 기록은 남지만 **재계산은 재현할 수 없다**(정답을 다시 만들려면 사본 8d49705f9 에서 Go 하네스를 다시 돌려야 함).
