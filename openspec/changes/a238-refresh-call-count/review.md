# a238 review

## 범위 · 면제 (2026-12-09, 구현자)

- **Function Logic Map: not-applicable** — 기존 Go 함수 본문 변경 0. Go diff 는 새 파일 `internal/filldetect/a238_refresh_call_count_test.go`(새 함수 `TestLiveSSEStreamCallsRefreshExactlyOncePerActionableTopic`) 하나뿐이고, `hints_test.go`(`blockingRefresh` · `waitFor`) · `a237_live_sse_exact_count_test.go`(`a237Frames`) · `hints.go` · `listen.go` 는 읽기만 함. gate ⑤ `check_analysis.py` 실측은 `analysis/verify.out.txt`.
- 생산 코드 diff 0(`git diff d645ccde4 --stat -- '*.go' ':!*_test.go'` 빈 출력, `analysis/verify.out.txt`).
- 변이 원장 · 다중 적대 리뷰: `not-applicable — 시험 전용, 게이트 판정 불변`(비례 원칙). Acceptance 1 의 세 변형(`analysis/red.out.txt`)이 새 단언의 반증을 겸함.

## 구현 선택 — 동기화 지점(왜 읽는 순간의 호출 수가 최종인가)

브리프 제안(스트림 끝 → `Refreshes == 3` 대기 → ctx 취소 → `Run` 반환 대기)을 따르되 앞에 한 단계를 더함. 줄 번호는 base `d645ccde4` 의 `internal/filldetect/hints.go` · `internal/push/listen.go`.

1. **`Listen` 반환을 기다림** — 스트림 끝의 logf(listen.go 123-131)에서 청취 ctx 를 취소하면 백오프 select 가 `ctx.Done()`(134-136)으로 끝나 `ListenWithRetry` 가 돌아옴. `Observe` 의 유일한 호출자가 청취기이고 `parseStream` 은 프레임마다 `Observe` 를 동기 호출하므로, 이 뒤로 새 `Observe` 는 없음. 여기서 전제 단언 `Events == 4 · Coalesced == 0`(리뷰 A1 처분)을 둠.
2. **`h.Stats().Refreshes >= 3` 을 기다림** — `Refreshes++`(236)는 큐에서 꺼낸(216) 뒤 호출(232) 다음에 옴. 3 이면 세 토픽 작업자가 각자 신호를 꺼내 호출 자리를 지났다는 뜻이고, 큐(용량 1, 252-260)에는 남은 신호가 없음 → 다음 단계의 취소가 큐 신호와 `ctx.Done` 사이의 무작위 select(213-217)를 만들지 않음. `refresh.count()` 로 기다리지 않은 이유: (가) 변형에서 작업자 둘만으로 3 에 닿아 셋째 작업자가 취소와 경합 → 실패가 비결정적이 됨.
3. **ctx 취소 → `Run` 반환을 기다림** — `Run` 은 토픽 작업자 전부의 `wg.Wait()`(182) 뒤에 돌아오므로, 「계수 뒤 한 번 더 부르는」 (나) 변형의 여분 호출까지 끝난 값을 읽음.

넷째 호출이 올 수 없는 이유: `Observe` 가 더는 없고(1), 큐는 비었고(2), `work` 고루틴은 모두 끝남(3). `time.Sleep` 대기 없음(`waitFor` 는 조건 폴링).
한계(시험 주석에도 적음): `work` 자기 고루틴의 **무조건** 호출에만 해당 — 잔여 A2.

## RED 실측 (`analysis/red.out.txt`, 하네스 `analysis/harness/copy_harness.py`)

사본은 `/tmp/claude-1000/a238-red/<변형>-<pid>`(뿌리 · 대상이 git 밖임을 「not a git repository」 문구로만 통과시키는 fail-closed 단언), `go test` 는 `systemd-run --user --scope --quiet -p MemoryMax=6G -p MemorySwapMax=0 -p OOMPolicy=continue` 안에서, `-count=50`. 원본 sha 재확인 True · 사본 제거 True(매 판).

| 변형 | a237 시험 | 새 시험 | 실패 문구 |
|---|---|---|---|
| none(앞) | PASS 50/50 | PASS 50/50 | — |
| (가) extra-before-count | PASS 50/50 | FAIL 50/50 | `refresh calls = 6, want exactly 3 …` 50 |
| (나) extra-after-count | PASS 50/50 | FAIL 50/50 | `refresh calls = 6, want exactly 3 …` 50 |
| (다) wrong-topic(늘 `TopicHoldings`) | PASS 50/50 | FAIL 50/50 | `refresh topics = map[share-holdings:3], want exactly one call each …` 50 |
| none(뒤) | PASS 50/50 | PASS 50/50 | — |

「timed out」 0 · KILLED/INCOMPLETE 0. r1(커밋 `88d67d634` 의 같은 파일, 새 시험 sha `fb230303…`)과 r2(리뷰 처분 뒤, sha `bae2961e…`) 수치 같음. (나)는 결정적으로 잡힘(50/50).

## 4.1 gstack review (2026-12-09, 구현자)

- 범위: `git diff d645ccde4..88d67d634`(fetch 없음 — 외부 전송 금지). 전문가 둘(Testing · Maintainability) + Claude 적대 패스 1. Simplification · Red Team 은 생략 — DIFF_LINES 910 중 코드는 259 줄(나머지는 생성 tracker · 문서 · AST JSON), 비례 원칙의 경량 리뷰. Codex 외부 패스는 4.3(Manager, archive 전)으로 미룸. gate scan `listed=1 eligible=0`(새 시험 파일 추가뿐 — 완화된 게이트 0).
- Testing: NO FINDINGS. Maintainability: NO FINDINGS. 적대 패스: 막는 것 0, Low 6. 적대 패스가 직접 잰 것: 새 시험 `-race -count=30` ok, `red.out.txt` 의 sha 가 커밋된 blob 과 같음, 하네스 격리(뿌리 아래만 · 비지 않은 대상 거절 · 정확한 경로 rmtree).

| # | 지적 | 처분 |
|---|---|---|
| A1 | 시험이 자기 전제(행동 Observe 셋 · 합쳐짐 0)를 단언하지 않음 — 프레임 중복이면 깜빡임(3 · 4)으로 나타남(a237 시험은 결정적으로 잡음). | **수용 · 고침** — `Listen` 반환 직후 `Events == 4 · Coalesced == 0` 전제 단언(문구 `precondition: …`). RED r2 재실행 · 검증 재실행. |
| A2 | ctx 를 보고 건너뛰는 여분 호출(`if ctx.Err()==nil { Refresh }`)이나 WaitGroup 밖 고루틴의 호출은 결정적으로 안 잡힘. | **잔여** — 지금 `hints.go` 에 그런 모양 없음. 시험 주석에 한계를 적음. 4.2 Manager 독립 변이에서 고려 후보. |
| A3 | 하네스가 일부 반복만 끝난 실행(상한 kill · panic)을 KILLED 로 안 셈. | **수용 · 고침** — 두 시험 각각 PASS+FAIL ≠ count 면 `INCOMPLETE (KILLED_OR_PANIC)`. r2 에서 0. |
| A4 | 하네스가 중단되면 사본을 남김(rmtree 가 finally 밖), gocache 정리 없음. | **수용 · 고침** — `try/finally` 로 자기 대상 하나만 제거. gocache(`/tmp/claude-1000/a238-gocache`)는 실행 뒤 정확한 경로로 손으로 지움. |
| A5 | `not_in_git` 이 git 의 영어 문구에 기댐 — 번역된 git 에선 실행 거절. | **잔여(의도)** — fail-closed(거짓 통과 아님), a237 하네스와 같은 설계. |
| A6 | 고정 2 s 기한이 부하 큰 `-race` 전체 실행에서 빠듯할 수 있음. | **잔여** — a237 시험 · `waitFor` 와 같은 예산(a237 외부 리뷰 E5 「실시간 2초 기한」 과 같은 항목), `-race -count=50` 실측 깜빡임 0. |

- 고친 뒤 재리뷰: 두 번째 전체 gstack 패스는 돌리지 않음 — 고친 것은 새 시험의 전제 단언 하나 · 주석 · 하네스 두 곳이고, RED r2 · 검증 재실행(`analysis/verify.out.txt`)으로 대신함. 수렴(converged) 기록은 false · cycles 1.
- 생산 코드 제안 0, 기존 시험 함수 편집 0.
