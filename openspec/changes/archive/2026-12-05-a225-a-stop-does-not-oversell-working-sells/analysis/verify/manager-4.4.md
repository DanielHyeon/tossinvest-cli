# a225 4.4 Manager 독립 검증 (2026-12-05)

판정: **PASS** — HEAD `bd1585279`(base origin/main `1f1a82fa0`, a221 병합 포함).

## 직접 실행 (Manager, 잘리지 않은 출력 · `rtk proxy`)
- `go test ./internal/app/engine/ -run '^(TestA225|TestA129|TestA090|TestA091|TestA163|TestA197|TestA221|TestA087|TestA092)' -count=1 -v` → rc 0, `--- PASS` 262 · `--- FAIL` 0 (TestA225 34)
- 같은 명령 `-tags tossos_testseams` → rc 0, PASS 264 · FAIL 0 (TestA225 34)
- `go test -race ./internal/app/engine/ -run '^(TestA225|TestA129)' -count=1` → rc 0, DATA RACE 0 (r1 수리 뒤 첫 race 실행)
- `openspec validate a225-… --strict` → valid (650e31efc 뒤)

## 직접 읽음
- 생산 diff(`exitloop.go` · `exit_order_log.go` · `exitwiring.go`): 상한 자리 = `applyFloor` 뒤 · 주문 줄 · `IssueReduction` 앞 한 곳(D6). 거절 갈래는 `sellableCapOpens` → 대기열 넣기만(D1, 브로커 호출 0).
  `applyFloor` 는 넷째 반환값 `applies` 만 추가 — 수량 · capped 값은 모든 갈래에서 HEAD 와 같음. 단계 호출은 a197 뒤 · 로거 조기 반환 앞(D2). 판독기는 생산 배선이 `c.Official` 로 덮음.
- r1 P1-1 · P2-1 수리: submit 경로 줄은 `sellableLines` 대기열에만, `runSellableStage` 의 첫 defer `flushSellableLines` 가 줄마다 recover(`writeSellableLine`) 로 씀. defer LIFO — 패닉 처리기(대기열 넣기)가 먼저, flush 가 나중.
- spec 5.0 (a)(b) diff(`spec-5.0a/b-modified-vs-main.diff`): (a) a225 예외 문장 · 7판 줄 · 끝 공백 줄만, (b) 지시한 두 구절만.

## 리뷰 처분
- 구현 적대 리뷰 r1(`analysis/review/impl-adversarial-r1.md`): BLOCKER 0 · P1 1 · P2 1 · P3 4 → P1-1 · P2-1 · P3-2 수리(3edf89c6a, 변이 R1 · R2 CAUGHT), P3-1 · P3-3 · P3-4 issues · operations 공시.
- gstack review(`analysis/review/gstack-review.md`): BLOCKER/P1/P2 0 · P3 4 → P3-A 수리(9f7ce8a90, 변이 G1 CAUGHT), P3-B design D7 정정(650e31efc, Manager), P3-C · P3-D 시험 추가.

## 미실행 · 남은 것
- 전체 `go test ./...` · `make gate` 는 Manager 가 돌리지 않음(완료 게이트에서). 영향 패키지 43(무태그 · 태그)은 구현자 기록(`bd1585279`).
- `check_analysis` rc 1 은 병합된 a221 함수 7 — 5.1 `--record-landing` 대상(a225 번들 4 통과).
- 기존 변이 29 는 r1 · gstack 수리 뒤 재실행 안 함(수리는 새 파일 · 1줄, anchor 단일 일치는 구현자 확인).
