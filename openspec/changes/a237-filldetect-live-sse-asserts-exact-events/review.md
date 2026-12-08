# a237 review

## 범위 · 면제 (2026-12-08, 구현자)

- **Function Logic Map: not-applicable** — 기존 Go 함수 본문 변경 0. Go diff 는 새 파일 `internal/filldetect/a237_live_sse_exact_count_test.go`(새 함수 `TestListenObservesExactlyTheFramesOfALiveSSEStream` · 새 패키지 변수 `a237Frames`) 하나뿐이고, `internal/filldetect/hints_test.go` 의 `TestListenConsumesALiveSSEStream` 은 손대지 않음. gate ⑤ `check_analysis.py` 실측 「required 0 function(s)」(`analysis/verify.out.txt` [5]).
- 생산 코드 diff 0(`git diff --stat d4370ab21 -- . ':!*_test.go' ':!openspec' ':!docs'` 빈 출력, `analysis/verify.out.txt` [7]).
- 변이 원장 · 다중 적대 리뷰: `not-applicable — 시험 전용, 게이트 판정 불변`(비례 원칙). Acceptance 1 의 두 변형(`analysis/red.out.txt`)이 새 단언의 반증을 겸함.

## 구현 선택 — 새 함수 · 스트림 끝 동기화

- 기존 함수 편집 대신 새 파일 · 새 함수: 옛 함수 본문을 고치면 gate ⑤ 가 FLM 번들을 요구함. 옛 시험은 그대로 두어 「고치기 전 시험은 같은 사본에서 통과」(Acceptance 1)를 같은 실행에서 보여 줌.
- 옛 시험처럼 서버가 `<-r.Context().Done()` 에서 막히면 「Events >= 4 대기 직후 단언」 은 중복 프레임이 단언 **뒤에** 도착하는 타이밍을 놓침(dup-frame 변형을 맨 뒤에 둔 이유가 그 타이밍임). 새 시험은 서버가 넷을 보낸 뒤 처리기를 끝내 스트림을 닫고, `push.WithLogger` 로 받는 재연결 직전 logf(`internal/push/listen.go` 123-131 — Listen 반환마다 정확히 한 번)에서 Stats 를 떠 둠. 그 시점에는 `parseStream` 이 모든 프레임의 `Observe` 를 동기 호출로 마친 뒤(listen.go 192 `handler(ev)`, 227 EOF flush)이므로 그 연결이 남긴 최종 수임 — 무조건 sleep 없음.
- 다섯째 프레임이 올 수 없는 이유: 프레임의 출처는 서버 처리기의 고정 목록 넷(`a237_live_sse_exact_count_test.go` 22-27, 45-48)뿐이고, 같은 프레임을 다시 받는 유일한 길은 `ListenWithRetry` 의 재연결(listen.go 133-143, 2 s 백오프 뒤 `continue` → 새 `Listen`)임. 새 시험은 logf 안에서 청취 ctx 를 취소하므로 백오프 select 가 `ctx.Done()`(listen.go 134-136)으로 끝나 재연결이 없음. graceful(`connection-close`) 경로(123-126, 백오프 없이 즉시 재연결)는 서버가 그 프레임을 보내지 않으므로 타지 않음.
- refresh 정확히 3: 행동 프레임 셋은 서로 다른 토픽이고 큐(용량 1, hints.go 252-260)가 비어 있으므로 셋 다 들어감(hints.go 134-135). `Observe` 하나는 큐에 최대 한 번 넣으므로 Events = 4 · Ignored = 1 단언 뒤에는 넷째 refresh 의 길이 없고, `Refreshes >= 3` 대기 뒤 읽은 값이 최종임.

## RED 실측 기록

- r1(버려짐, 출력은 덮어씀): 기대값을 `len(a237Frames)` 로 썼더니 dup-frame 변형이 서버 목록과 기대값을 **같이** 늘려 수 단언이 안 걸림 — 10 중 9 가 `refreshes = 4, want exactly 3` 으로, 1 이 PASS. 기대값을 리터럴 4 로 고침(시험 주석에 이유).
- r2(`analysis/red.out.txt`, 새 시험 sha `1df5d29c…`): [none] 옛 10/10 · 새 10/10 PASS, [dup-frame] · [observe-double] 옛 10/10 PASS · 새 10/10 `events = 5, want exactly 4 — a frame was delivered or counted more than once (or lost)`, 「timed out」 0.
