# Branch Test Map: `TestListenConsumesALiveSSEStream`

편집 전(base `56291c86b`, 283-324) 갈래. RED 원문은 task 2.2 의 `../../red.out.txt`.

| Branch | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|
| B1 | ResponseWriter 가 Flusher 아님 → `t.Error` + return | `TestListenConsumesALiveSSEStream`(httptest 는 항상 Flusher — 닿지 않는 방어 갈래) | no | no |
| B2 | 프레임 4 개 전송 | `TestListenConsumesALiveSSEStream` | no | no |
| B3 | `Ignored != 1` → FAIL | `TestListenConsumesALiveSSEStream` · 사본 넷째 프레임 앞 지연 | no | no |
