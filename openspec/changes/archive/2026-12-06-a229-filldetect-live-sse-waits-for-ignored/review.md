# a229 review

## proposal-freeze (2026-12-05) — 경량 리뷰(시험 전용: validate + Manager 셀프리뷰 + 기록)

- 분기 근거는 손으로 고르지 않고 `go run ./tools/logic-map` AST(`analysis/ast-evidence/`, base 56291c86b, source sha 시험 6d8504ca… · hints.go c33dccdc…)로 자리를 정한 뒤 그 줄을 읽음.
- 셀프리뷰 발견과 처분:
  1. `Ignored >= 1` 대기는 분류 회귀를 시한 초과로 바꿔 진단을 흐림 → `Events >= 4`(같은 잠금 구간) 채택.
  2. 같은 경합 모양 전수: 같은 파일 `waitFor` 7 자리 중 다른 고루틴 카운터를 단언하는 곳은 320 행 하나(proposal Why).
  3. 확률적 재현(-count)은 RED 로 약함 → 지연 주입 사본으로 결정적 RED(Acceptance 1)와 반증(Acceptance 2).
- 변이 원장 · 다중 적대 리뷰: `not-applicable — 시험 전용, 게이트 판정 불변(비례 원칙)`.

## 구현 리뷰 처분 (2026-12-05, Manager 결정)

### 적대 리뷰(별도 에이전트, 2026-12-05) — blocker · major 0

- 부하 실측(사본, 20코어 + CPU burner 40, `-test.cpu=1,2,4`): base 시험 4500회 중 12 FAIL(`ignored = 0, want 1`), `-race` 1500 중 4 FAIL; 수정본 4500 · 1500 FAIL 0, timed out 0.
- 보강 변이 E1(지연 + `Events >= 3`) 5/5 FAIL — PASS 를 만든 것이 Events 절임.
- minor A1 「고친 시험이 Observe 의 Events/Ignored 같은 잠금 구간(hints.go:125-129)에 기댐 — E2(구간 분할 + sleep) 5/5 FAIL」 → **처분: 기록(알려진 결합).** `Observe` 를 리팩터해 두 증가를 떼면 이 시험의 대기 조건도 다시 봐야 함. 생산 diff 0 원칙상 코드 계약 추가 안 함.
- nit A2 「green.out.txt 헤더 source-HEAD 가 미커밋 편집본을 가리키지 않음」 → **처분: 기록.** 결속은 sha f5f13ab1… 로 됨(현 HEAD 의 hints_test.go sha 일치 확인됨).

### gstack 리뷰(2026-12-05) — blocker · major 0

- gstack 축소 기록: diff 2332줄 중 코드 8줄이라 Testing specialist 만 돌림.
- minor G1 「`Events >= 4` 대기만 하고 `Events == 4` 단언 없음 — 행동 프레임 중복 전달 회귀를 못 잡음」 → **처분: 이 change 에선 안 넣음(사유 기록).** 옛 시험도 Events 를 안 봤으므로 이 change 가 만든 구멍이 아니고, 범위는 플레이크 수리이며, 넣으면 시험 함수 본문이 바뀌어 FLM · BTM · green 재측정이 따라옴. 후속 후보로 남김.
- nit G2 대기 이름 문구가 「Events++ 전 return」 회귀에서 원인을 헷갈리게 함 → 기록.
- nit G3 `analysis/harness/copy_harness.py:53-56` git 저장소 단언이 rc==0 만 거절(fail-open), mkdir 이 단언보다 먼저 → 기록(대상이 /tmp/claude-1000/a229-red 아래로만 허용, 지우는 것 없음 — 실위험 낮음).
- nit G4 기존 구멍(2 s 벽시계 시한, 실 스트림 토픽 라우팅, 고루틴 join) → 범위 밖 기록.

### Manager 독립 검증(2026-12-05)

- worktree clean, Go diff = `internal/filldetect/hints_test.go` 하나.
- `go test -count=50 -run TestListenConsumesALiveSSEStream ./internal/filldetect/` ok.
- `python3 tools/logic-map/check_analysis.py --change a229-filldetect-live-sse-waits-for-ignored` rc 0(「evidence complete or diff-proven exempt」).
- `openspec validate --strict` valid.
- 변이 원장 · 다중 적대 리뷰: `not-applicable — 시험 전용, 게이트 판정 불변(비례 원칙)`.

## 완료 게이트 (2026-12-05~06, Manager 승인 종결 gate)

- `make gate CHANGE=a229-filldetect-live-sse-waits-for-ignored` r1 — HEAD `0eb0b660b`(착지 `4c0d9d63f` · origin/main `c9f95db0c` 병합 뒤), 시작 전 loadavg 5.29(nproc 20). **rc 0, `GATE PASS: a229-filldetect-live-sse-waits-for-ignored`**, 11/11 OK, `--- FAIL` 0, 재실행 없음.
- ⑤ 원문: `base 56291c86bf8f → landed-commit 4c0d9d63f7937b40d3911911e1e2e5895d0397c7 required 1 function(s) — judged at HEAD 0eb0b660b8e5` · `evidence complete or diff-proven exempt`.
- ⑦ · ⑧ 의 `internal/filldetect`: `ok … 12.889s` · `ok … 12.920s`.
- ⑪ advisory(판정 아님): `저장소 전체 strict 5 passed, 48 failed (53 items)`.
- 원문: `analysis/gate/gate-r1.log`(sha256 `3c3035a6…f6f98b`) · `gate-r1.rc` · `gate-r1.meta` · `record-landing.log` · `sdd-sync.log`.
