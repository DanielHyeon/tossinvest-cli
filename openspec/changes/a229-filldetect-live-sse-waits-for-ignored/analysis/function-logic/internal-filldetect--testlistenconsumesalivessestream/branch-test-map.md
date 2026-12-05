# Branch Test Map: `TestListenConsumesALiveSSEStream`

편집 뒤(현재 AST, 283-330) 갈래. 편집 전 표는 커밋 `8258bf00c` 의 이 파일.
RED 원문(편집 전 시험): `../../red.out.txt`([1] 무변이 사본 5/5 PASS · [2] 넷째 프레임 앞 50 ms 지연 5/5 FAIL 「ignored = 0, want 1」).
GREEN 원문(편집 뒤 시험): `../../green.out.txt`([1] 무변이 사본 5/5 PASS · [2] 같은 50 ms 지연 5/5 PASS ·
[3] 반증 — web-push → pending-order-refresh 5/5 FAIL 「ignored = 0, want 1」, 「timed out」 0) · `../../verify.out.txt`(-count=200 · -race -count=50).

| Branch | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|
| B1 | ResponseWriter 가 Flusher 아님 → `t.Error` + return | `TestListenConsumesALiveSSEStream`(httptest 는 항상 Flusher — 닿지 않는 방어 갈래, a229 가 바꾸지 않음) | no | no |
| B2 | 프레임 4 개 전송 | `TestListenConsumesALiveSSEStream` | — | pass — 모든 실행이 지남 |
| (반환 325) | 새 대기 술어 `Refreshes >= 3 && Events >= 4` — 넷째 프레임 관측까지 기다림 | 사본 넷째 프레임 앞 50 ms 지연 | — | pass — 5/5 PASS(편집 전 같은 지연은 5/5 FAIL) |
| B3 | `Ignored != 1` → FAIL | `TestListenConsumesALiveSSEStream` · 사본 지연 · 반증 사본 | yes — 편집 전 시험이 지연 사본에서 5/5 「ignored = 0, want 1」 | pass — 지연 5/5 PASS · `-count=200`; 반증 사본은 5/5 같은 문구로 FAIL(시한 초과 아님) |
