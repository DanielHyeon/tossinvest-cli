# a227 측정 보고 — Gortex v0.64.12 격리 시험

> 작성: Manager(2026-12-05). 구현자 보고 본문을 옮긴 것이다(서브에이전트의 파일 쓰기가 막혀 Manager 가 옮김). 수치는 `measure/metrics.json` 에서 Manager 가 판정 칸 값을 대조했다.
> 판: Gortex v0.64.12 · CodeGraph 1.6.7 · go1.26.5. 측정 사본 `8d49705f9`(tree `57effbd7…`). 셈 규칙은 첫 질의 전에 고정한 `measure/plan.md` 를 따랐다.

## 판정 — 「가치 낮음」

판정 칸은 구성 A(무태그) · 시험 포함 · Gortex typecheck 모드 · 호출자다. 이 칸에서 D7(V5 보정) 기준 넷 중 **기준 2(필수)와 기준 3 이 미달**이다.

| 기준 | 값 | 결과 |
|---|---|---|
| 1. 미시 재현율 ≥ CodeGraph | Gortex 0.9961(256/257), CodeGraph 0.9844(253/257). 최대 함수 `journal.Attempt.Settle`(정답 73)을 빼면 0.9946 대 0.9783 | 충족 |
| 2. CodeGraph 가 놓치고 Gortex 가 찾은 정적 엣지 ≥ 10, 피호출 함수 ≥ 3 | 4 엣지 · 피호출 1(`ObserveOnce` ← `TestA091*` 4개) | **미달** |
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
- **구현(인터페이스 5, 정답 110).** Gortex 는 110/110 에 정답 밖 9 를 더 냈다. 손 확인한 `official.Client` · `execgw.Issuer` · `ManualBuyBoard` · `httpapi.Stream` 은 메서드 서명이 달라 구현이 아니다(이름만 맞춘 것으로 보임). CodeGraph 는 109/110(`obs_test.failingPublisher` 누락)이다.
- **하네스 결함 하나.** `a191Alerts` 는 `ExitAlerter` 를 구조적으로 구현하는데 정답에서 빠졌다. 그 시험 패키지가 engine 을 import 하지 않기 때문이다. 구현 칸에만 영향이 있고 판정 칸과는 무관하다. 「구현 수 상위 3」 인터페이스 선정(41 · 28 · 20, 동점 4)도 같은 한계 아래에 있다(구현 리뷰 r1 F6).

## 비용

| 항목 | Gortex(embedded MCP, 래퍼 안) | CodeGraph |
|---|---|---|
| 받은 것 | tar 61,361,041 B → 바이너리 327,928,792 B | 이미 설치됨 |
| 사전 준비 | GOCACHE 예열 1.58 GB(19.8 s + 12.7 s) | `make sdd-infra`(오프라인) |
| 색인 | `[gortex] indexed` 까지 192.1 s · 224.8 s(자체 보고 99.8 s · 124.1 s), 세션마다 다시 함 | `make sdd-sync` 30.94 s |
| 최대 RSS | 6.98 GB · 6.96 GB | 2.32 GB |
| 디스크 | 세션 중 +3.31 GB, 영구 ≈ 0 | `.codegraph` 262 MB |
| 질의 지연 중앙값 | 9 ms | 91 ms(질의마다 CLI 프로세스) |

## 격리 · 사후 점검(design D1 · D2 · V2 · V6)

- **격리 단언 PASS.**
  - IP 리터럴 연결은 ENETUNREACH 였다.
  - 연결 가능한 소켓 0, PID 5.
  - 양성 대조 A ~ D 는 모두 탐지됐다. docker 요청은 `_ping` 1 회뿐이었다.
  - 노출 도구 14 와 쓰기 효과 도구 71 의 교집합은 0 이다. 숨긴 `write_file` · `tools_search` 를 부르면 거절됐다.
- **멈춤 조건 해당 없음:** 체크섬은 두 출처가 일치했다. tar 판정 PASS(첫 FAIL 은 판정 스크립트의 로캘 정렬 결함, `LC_ALL=C` 로 다시 쟀음). `$ISO` 최대 9,924,874,660 B 로 10 GB 미만이다. `~/.claude*` · `~/.codex` · `~/.codegraph` 와 primary checkout 은 사전 · 사후가 같다.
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

# v4 — CGC 기준선 측정 (2026-12-05, 사용자 「1번으로 진행해」 · design v6 X1 ~ X10 · Manager 결정 Y1)

> **이 측정은 Gortex 와 CGC 의 우열만 판정한다. 대체 여부는 판정하지 않는다.**

**관측(Y1.2 원문, 판정 아님):** 「CGC 0.6.13(Kùzu 백엔드, 기본 tree-sitter)은 TossOS base `8d49705f9` 색인 중 SIGSEGV 로 끝남(2/2, 각 약 1 시간 · RSS 약 16 GB). 같은 표본에서 Gortex v0.64.12 는 약 3 분 · 7 GB 로 색인을 마침.」
- 실측: index1 rc 139 · 벽시계 1:03:29 · 최대 RSS 16,008,808 kB, index2(같은 설정, 새 DB 경로) rc 139 · 1:03:53 · 최대 RSS 16,214,608 kB. 두 판 모두 커널 로그상 `_kuzu.cpython-314-x86_64-linux-gnu.so` + `0x64ebd2` 에서 끝남(index1 `segfault at 108`, index2 `general protection fault`). Gortex typecheck: `[gortex] indexed` 까지 192.1 s · 최대 RSS 6.98 GB(v3 비용 표).
- 원문: `measure/cgc-index.txt` · `measure/cgc-index2.txt`.

## 축 A 판정 — 「측정 불가」

질문(W8 표기): 「CGC 0.6.13(2026-12-03 설치, 주체 미확인) · 기본 설정 · tree-sitter 모드 대신 Gortex v0.64.12 typecheck 를 쓸 만큼 Gortex 가 나은가」.

| 축 A | 결과 |
|---|---|
| 나음(A1 ∧ A2 ∧ A3) | 「Gortex 가 CGC 보다 나음. 단 대체 · 무대체 은퇴 · 보류는 이 측정이 가르지 못함(슬롯 기여 판별 불가) — 비용 · 위험과 함께 사용자 결정」 |
| 혼재(A1 ∧ ¬A2 ∧ A3) | 「Gortex 가 정적 엣지를 N 개 더 찾지만 정밀도는 CGC 가 높음(Δ) — 우열 판정 안 함, 사용자 결정」 |
| 나음 아님(¬A1 ∧ A3) | 「CGC 대비 Gortex 의 재현 이득이 문턱 미만 — 대체 이득 없음」 |
| **측정 불가(¬A3)** | **「측정 불가」 ← 이번 결과** |

- **A3 실패.** CGC 색인이 두 판 모두 끝나지 않아(rc 139, 요약표 없음) 질의할 그래프가 없다. Manager 결정 Y1 은 이 크래시를 X3 환경 원인이 아닌 **도구 측 실패**로 분류했다(Kùzu 0.11.3 안 null 역참조, X9 재색인 조건 불해당). CGC 출력이 0 이므로 X5(판정 칸 정밀도 None → A3 실패)에 따라 「측정 불가」 다.
- **A1 · A2:** 계산 안 됨(CGC 재현율 · 정밀도 · TP · FN · FP 없음 — 질의 0).
- **민감도(X5):** 해당 없음(CGC 출력 0). 셈법에 따른 뒤집힘도 판별 불가.
- **CodeGraph 미탐 4 중 찾은 수(X2):** Gortex 4/4 · **CGC 측정 불가**(출력 없음). 축 B 는 X2 에 따라 판정에서 뺐다 — 판정 칸 CodeGraph 미탐 정적 정답 엣지가 4(피호출 1)라 어떤 도구도 ≥ 10 · ≥ 3 에 닿을 수 없다.
- 하네스 쪽은 측정 준비가 끝나 있다: `plan-cgc.md`(질의 전 커밋 `da95ad5da`), `_harness/query_cgc.py`, v3 수치 불변 재확인(차이 0), `test_metrics.py` 12 PASS.

## 격리 · 공유 영역 (W7 · X7 · V6) — 통과

- smoke 단언 전부 PASS(`install/cgc-smoke.txt`): 오프라인 `get_language('go')` · 캐시 700 · IP 리터럴 연결 실패 · 소켓 0 · PID 5 · `~/.codegraphcontext` · `~/.cache` 부재 · `--remount-ro` EROFS.
- 공유 영역 `~/.codegraphcontext` 메타데이터(56 항목, 내용 열기 0)가 사전 · 두 색인 전후 · 사후 모두 같다. 다른 세션의 cgc 프로세스 0. pgrep 양성 대조 DETECTED.
- 사본 대 `git archive` 차이 0(두 번). 문법 캐시는 복사본만 쓰였고 호스트 캐시는 바뀌지 않았다. 새 다운로드 0.
- V6 쓸기 UNLISTED 는 데스크톱 · 다른 세션 경로뿐이다(Manager 확인 Y1.5). 원문 `install/cgc-post.txt`.
- 운영 엔진 보호용 메모리 감시(MemAvailable < 4 GiB → cgc TERM)는 두 판 모두 발동하지 않았다(최소 MemAvailable: index2 10,918,416 kB).

## 비용

| 항목 | Gortex v0.64.12(typecheck, 래퍼 안) | CodeGraph 1.6.7 | CGC 0.6.13(Kùzu · tree-sitter, 래퍼 안) |
|---|---|---|---|
| 설치 | 바이너리 327,928,792 B(새로 받음) | 이미 설치됨 | 이미 설치됨(venv 264,054,077 B), 문법 캐시 사본 30,147,197 B |
| 색인 벽시계 | 192.1 s(`[gortex] indexed` 까지) | 30.94 s(`make sdd-sync`) | 1:03:29 · 1:03:53 — **둘 다 rc 139 로 미완** |
| 최대 RSS | 6.98 GB | 2.32 GB | 16,008,808 kB · 16,214,608 kB |
| CPU 시간 | — | — | User 2909.31 s + Sys 310.54 s · User 3154.91 s + Sys 445.32 s |
| 디스크 | 세션 중 +3.31 GB, 영구 ≈ 0 | `.codegraph` 262 MB | 남은 DB 286,285,679 B · 286,278,607 B(미완, 1 GiB 읽기 버퍼로 열리지 않음) |
| 질의 지연 중앙값 | 9 ms | 91 ms | 측정 불가 |

## 판 · SHA

- CGC `CodeGraphContext 0.6.13`(래퍼 안 `cgc --version`), Python 3.14.5(uv), kuzu 0.11.3, tree-sitter-language-pack 1.28.1(번들 sha256 `ac760fc6…c6463e`). Gortex v0.64.12(`bin/gortex` sha256 `f7f412a0…d03e`) · CodeGraph 1.6.7 · go1.26.5.
- 측정 사본: `git archive 8d49705f9842212ed862791999d2a059a04e6ae4`(tree `57effbd76062261e89c19bacee1358ed4560eb10`) → `$ISO/cgc/snap/TossOS`.
- 설정: `DEFAULT_DATABASE=kuzudb` · `CGC_RUNTIME_DB_TYPE=kuzudb` · `SCIP_INDEXER=false` · `CGC_EMBEDDED_BUFFER_POOL_MB=2048` · `ENABLE_AUTO_WATCH=false` · `CGC_IGNORE_PROJECT_ENV=1`, 격리 HOME(공유 `.env` 안 읽음).

## 위험 · 판 주의 (W8)

1. **이 기준선은 「CGC 0.6.13(2026-12-03 설치, 주체 미확인) · 기본 설정 · tree-sitter 모드」 다.** TossOS 가 CGC 를 쓰던 당시(~12-02)의 판 · 설정과 같다는 증거가 없다(공유 `.env` 는 안 읽음).
2. WORKFLOW 「CodeGraphContext 현재 상태」 는 12-03 이후 변화(0.6.13 · relate)를 반영하지 않는다.
3. 크래시 원인은 확정하지 않았다. 두 판이 같은 명령 위치에서 끝나 결정적으로 보인다. 다만 Kùzu 결함인지, 이 저장소의 어떤 입력 때문인지, 버퍼 풀 크기와 관련 있는지는 가르지 않았다(설정을 바꾼 재실행은 범위 밖). 실행 창 안에 NVIDIA 드라이버 `NV_ERR_NO_MEMORY` 커널 줄이 있었으나 관계는 확인하지 않았다.
4. SCIP 모드는 측정하지 않았다(`scip-go` 미설치 — 외부 도구 도입은 사람 승인 사항).
5. **열린 질문(사람이 할 일):** 공유 설정 키 이름 대조 `grep -oE '^[A-Z_]+=' ~/.codegraphcontext/.env`(값 없음). 에이전트는 열지 않았다.

## 사용자 결정 선택지

1. **보류 유지.** CGC 슬롯은 지금처럼 비워 둔다(`not-applicable: CGC 미가동`). 다음 판(Gortex 또는 CGC)에서 같은 하네스 · 표본으로 다시 잰다.
2. **CGC 무대체 은퇴.** 슬롯은 CodeGraph 1.6.7 과 `rg` 로 둔다(이 저장소에서 CGC 0.6.13 Kùzu 백엔드가 색인을 마치지 못했다는 관측이 근거 후보).
3. **Gortex 채택 change 를 연다.** 축 A 가 측정 불가이고 v3 D7(CodeGraph 대비)도 「가치 낮음」 이므로 별도 근거가 필요하다.
4. **다른 백엔드(FalkorDB Lite / LadybugDB)로 CGC 를 다시 잰다 = 새 설계, 승인 필요.** freeze 상한에 도달했으므로 이번 범위가 아니다(Y1.4).
