# a226 gstack 리뷰 (2차, 읽기 전용)

대상: /home/daniel/tossos-work/a226, branch feat/a226-a197-stage-survives-a-panicking-log-sink, HEAD 5fb731eaa, base c7fec3694.
diff 원문: /tmp/claude-1000/-mnt-D-Axipient-workspace-TossOS/301659bc-5238-4fe8-bdaf-873fdfb91f01/scratchpad/a226.diff (openspec 제외 737줄).

## 판정
BLOCKER 0 · P1 0 · P2 0 · P3 3

Pre-Landing Review: 3 issues (0 critical, 3 informational)
Gate edits: 1 listed, 1 read, 0 findings (a225 시험 경로 hunk — 완화가 아니라 강화: 0 개 · 2 개 이상이면 실패)

## 발견

### P3-1 (confidence 8/10) internal/app/engine/a226_panicking_sink_test.go:153-157 (diff 줄 340-345) · 주석 다수
결함: 시험 이름과 주석에 절대 줄 번호(L163 · L155 · L172 · L114 · L79 · L121)가 박혀 있다.
`{"read failure (L163 warn)", ...}` 처럼 하위 시험 이름(= `go test -run` ID · verify 기록)의 일부다.
시나리오: 누군가 a197_external_opposite_buy.go 의 L114 위쪽을 고치면 이름 · 주석이 다른 줄을 가리키는데, 아무 시험도 실패하지 않는다.
r1 P3-2 는 같은 이유로 생산 주석의 L79 를 함수 이름으로 바꿨다(5fb731eaa). 시험 쪽은 그대로 남았다.
지금은 HEAD 기준으로도 맞다(편집이 그 줄들보다 아래라 밀리지 않음 — 확인함).
수리 한 줄: 이름을 갈래로 쓴다(「read failure (warn)」 등), 주석의 L114 · L79 · L121 은 「runExternalBuyStage 처리기」 · 「recordGivebackMarks 처리기 · 본문」으로 바꾼다.

### P3-2 (confidence 9/10) internal/app/engine/a226_panicking_sink_test.go:4
결함: 머리 주석 「증거 탐침 a226_evidence_probe_test.go 의 (a)~(d) 를 정식 시험으로 옮김」이 가리키는 파일은 ddc4494c5 에서 지워져 트리에 없다.
design.md 「시험」 절도 같은 파일을 현재형으로 가리킨다.
수리 한 줄: 「탐침(42f1b6116 에 추가 · ddc4494c5 에서 삭제, 원문 analysis/probe.txt)」으로 바꾼다.

### P3-3 (confidence 8/10) tools/a140-breakout-signal-shadow/main.go:45 — a226 diff 밖(점검 5의 일반성)
결함: issues.md 13 은 같은 함정(활성 change 경로 고정)을 `_test.go` 에서만 셌다. 시험이 아닌 도구 기본값에 같은 함정이 하나 살아 있다.
`const defaultLedgerDir = "openspec/changes/a140-breakout-signals-are-measured-in-shadow/analysis/shadow-ledger"`
a140 은 이미 archive 됐다: `openspec/changes/a140-…` 는 없고 `openspec/changes/archive/2026-10-22-a140-…` 만 있다. 같은 도구의 `a203_replay.go:47` 은 archive 경로를 쓴다.
시나리오: 기본값으로 a140 도구를 돌리면 ledger 가 없는 경로를 읽거나, `--out` 기본값으로 `openspec/changes/a140-…/` 유령 활성 디렉터리를 만든다(쓰기 경로는 안 돌려 봤다).
아직 활성인 a087 · a128 도구 기본값(`tools/a087-market-sell-probe/main.go:45`, `tools/a128-*/main.go`)은 archive 되면 같은 처지가 된다.
수리 한 줄: issues.md 13 에 「시험 밖 도구 기본값」 줄을 더한다(a140 은 지금 낡음, a087 · a128 은 archive 때 낡음). 수리는 별도 change.

## 점검 항목별 결과

1. **운영 배선**: ExitOrderLog = `cmd/tossctl/engine.go:686` logger(`:220` errOut 위 JSON), GivebackLog = `exitwiring.go:369` c.Log. 둘 다 `*obs.Logger` → redact.Handler → slog JSONHandler 사슬이다.
   slog `handler.go:320-322` 은 `h.mu.Lock(); defer h.mu.Unlock(); h.w.Write(...)` 이다(Go 1.26.5). 그래서 싱크가 패닉해도 잠금이 풀리고, 회수 뒤 다음 쓰기가 막히지 않는다. 생산에서도 같은 효과다.
   - Goexit: `_ = recover()` 는 nil 을 받고 Goexit 을 멈추지 않는다. 종전과 같다(회귀 없음, 선례 전부 같은 성질).
   - `panic(nil)`: go.mod `go 1.25.0` → `*runtime.PanicNilError` 가 non-nil 로 회수된다. 기존 처리기(`if r := recover(); r != nil`, `recover() != nil`)도 그대로 발화한다.
   - 호출 자리 9 곳: 8 곳은 바로 return 이거나 switch 끝이다. 알림 꺼짐 `recordExternalBuyCritical` 은 쓰기 뒤에 취소로 이어지는데, 이는 이미 design 「남는 위험」(r1 P3-1)에 있다.
2. **선례 일관성**: `externalBuyLog` 는 `writeSellableLine` 과 모양이 같다(nil 판정 → defer recover → 인자 조립 + 쓰기). `givebackWarn` 은 nil 판정이 없지만 `obs.Logger.emit` 이 nil-safe 라 동작 차이는 없다. 주석의 a129 규칙 인용 · 「회수 안에서 다시 쓰지 않음」(sourceAgeRecovered 선례)도 일관된다.
3. **시험 유지보수**: `a226Sink` 가 새로 생긴 이유(시도 수 세기)는 주석에 있고 중복이 아니다. 가짜 시계만 쓰고 고루틴이 없다. `a226Pager.calls` 는 동기 호출이다.
   실측 결과는 아래와 같다.
   - `go test ./internal/app/engine -run 'TestA226|TestA225EvidenceOpsQueries|TestA218|TestA197|TestA129' -count=1 -race`(무태그): rc 0, ok 392.131s, DATA RACE 0.
   - `-tags tossos_testseams -run 'TestA226|TestA225EvidenceOpsQueries' -count=5`: rc 0, ok 31.642s.
   - 로그: scratchpad a226-untagged-race.log · a226-tagged-c5.log.
4. **문서 · 코드 · 시험 일치**:
   - spec 시나리오 7개는 각각 시험이 있다. 요구1 시나리오 1→시험 1, 2→시험 2, 3→시험 3, 4→시험 4. 요구2 시나리오 1→시험 5, 2→시험 8, 3→시험 6.
   - design 줄 번호는 base 기준이라고 적혀 있고, `git show c7fec3694:` 와 대조해 L114 · L141~L214 · L430 · L74/75/78/79/121/145/151/153 이 모두 맞았다.
   - issues 1~13 은 D5 · 남는 위험과 대응한다. 빠진 것은 P3-3 하나다.
5. **a225 경로 수리의 일반성**: `_test.go` 쪽은 issues 13 의 결론(활성 경로만 읽는 시험 0)을 재확인했다. 시험 밖 도구는 P3-3 이다.

## 전문가 · 적대 리뷰
- Dispatching 2 specialists: testing, maintainability.
  - testing: NO FINDINGS.
  - maintainability: P3-1 · P3-2.
- 적대 리뷰(adversarial): NO FINDINGS. 호출 자리 9 곳 열거, slog defer Unlock, redact 잠금 밖 쓰기, Goexit · panic(nil), 래치 순서, 토글 OFF = upstream 을 모두 확인했다.
- 건너뜀: security · performance · simplification · state-machines. 이 skill 규칙상으로는 대상이지만, 범위가 로그 쓰기 recover 2 곳이라 생략했다. state machine(givebackFailed 래치)은 본 리뷰와 적대 리뷰에서 직접 봤다. 생략 자체가 skill 절차와 다르다.

## 안 본 것
- openspec 의 analysis/ 산출물(ast-evidence · mutation 원장 · FLM/BTM · tdd · verify 원문)은 내용 대조를 하지 않았다(design · spec · issues 만 읽음). proposal.md · tasks.md · review.md 본문은 읽지 않았다.
- 변이는 다시 돌리지 않았다(원장 결과를 믿음). 전체 게이트 · 전체 시험도 돌리지 않았다.
- P3-3 의 a140 도구를 기본값으로 실행해 보지 않았다(추정 시나리오).
- 운영 로그 · 저널 · config 는 접근 금지라 보지 않았다.

## 저장소 상태
`git -C /home/daniel/tossos-work/a226 status --short` → 빈 출력. HEAD 5fb731eaa(시작과 같음).
