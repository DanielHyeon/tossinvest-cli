# Branch Test Map: `newOfficialMock`

편집 뒤 본문은 분기가 없음(`ast.json` branches 0) — B1 은 return 한 줄의 기본 경로임.

| Branch | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|
| B1 | rig mock 이 금지 조합(TOP_GAINERS × realtime)에 400 — 그 회차는 rankings gap, 판단 0; 기본 순위는 그대로 응답 | `TestA188RigRefusesTheForbiddenRankingDuration`, `TestA188DefaultCycleBytesUnchanged` | 금지 조합 처리 제거 변이로 확인(`../../mutation-3.1-r1.txt` M9) | yes(`../../tdd/green-2.4.txt`) |
