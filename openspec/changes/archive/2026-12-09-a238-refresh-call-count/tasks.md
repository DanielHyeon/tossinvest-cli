# a238 tasks

> 착수 2026-12-09(base `d645ccde4`, 브랜치 `test/a238-refresh-call-count`, worktree `/home/daniel/tossos-work/a238`).
> 사용자 「후속 시험 전용 change로 승인. 이름 `a238-refresh-call-count`, 생산 코드 0줄」(2026-12-09 03:38). 시험 전용 change.

## 1. 계약

- [x] 1.1 Manager: proposal · tasks, 생산 함수 AST 산출물 `analysis/ast-evidence/Hints.work.ast.json` · `Hints.Run.ast.json`(base `d645ccde4`). 기억 recall(Hindsight `tossos-dev-episodes` · ai-memory) — a229 · a235 · a236 종결 교훈(⑤ 는 required 0 이어도 review.md 의 「Function Logic Map: not-applicable」 표지 필요 · 새 파일만 더한 change 는 `--record-landing` 불가 · 게이트 ② 는 미완료 체크박스를 셈).
- [x] 1.2 Story `STORY-TOS-a238` 등록(a237 선례 — FEAT-TOS-001 · `_registry.yaml`), tracker 재생성 + `--check`, strict validate. — `docs/pm/portfolio/stories/STORY-TOS-a238.yaml`(FEAT-TOS-001 · `_registry.yaml`, found_by = a237 외부 리뷰 E1 · 사용자 승인 2026-12-09 03:38), `generate_master_tracker.py --check` rc 0, `openspec validate a238-refresh-call-count --strict` valid.

## 2. RED

- [x] 2.1 결정적 RED(Acceptance 1): 사본(git 밖, 실제 저장소 아님 단언)에서 세 변형(계수 앞 이중 호출 · 계수 뒤 이중 호출 · 토픽 바꿔 넘김) → a237 시험은 통과, 새 시험은 수 · 토픽 문구로 실패. 하네스는 `analysis/harness/` 에 커밋(a237 `copy_harness.py` 방식 + 메모리 상한), 결과 `analysis/red.out.txt`. — `analysis/harness/copy_harness.py`(원본은 `__file__` → `git rev-parse --show-toplevel`, 사본 `/tmp/claude-1000/a238-red/<변형>-<pid>`, fail-closed git 밖 단언, `go test` 는 `systemd-run --user --scope --quiet -p MemoryMax=6G -p MemorySwapMax=0 -p OOMPolicy=continue` 안, 자기 대상만 finally 제거). `red.out.txt` r2(새 시험 sha `bae2961e…`, `-count=50`): none 앞뒤 a237 50/50 · 새 50/50 PASS, (가) extra-before-count · (나) extra-after-count 각각 a237 PASS 50/50 · 새 FAIL 50/50 `refresh calls = 6, want exactly 3`, (다) wrong-topic a237 PASS 50/50 · 새 FAIL 50/50 `refresh topics = map[share-holdings:3] …`, 「timed out」 0 · INCOMPLETE 0. r1(`88d67d634`) 수치 같음.

## 3. GREEN

- [x] 3.1 새 시험(가짜 refresh 호출 정확히 3 · 토픽마다 정확히 1). 새 파일 `internal/filldetect/a238_refresh_call_count_test.go` 의 새 함수. 한글 주석(왜 그 시점의 호출 수가 최종인지). — `TestLiveSSEStreamCallsRefreshExactlyOncePerActionableTopic`(기존 함수 본문 0 줄 변경). 동기화: `Listen` 반환(이후 Observe 없음, 전제 단언 Events 4 · Coalesced 0) → `Refreshes >= 3`(hints.go 236 은 216 꺼냄 · 232 호출 뒤 — 큐 빔) → ctx 취소 → `Run` 반환(182 `wg.Wait()`) 뒤 `count()` · `seen()` 읽음. 이유 · 한계는 `review.md` 「구현 선택」.
- [x] 3.2 Acceptance 2 · 3 실행 원문 `analysis/verify.out.txt`(`-count=200` · `-race -count=50` · 패키지 무태그 · `tossos_testseams` · `check_analysis.py` · 생산 Go diff 0). — r2(새 시험 sha `bae2961e…`): `-count=200` PASS 200/0(rc 0), `-race -count=50` PASS 50/0 · DATA RACE 0(rc 0), 패키지 무태그 · `tossos_testseams` ok(rc 0), gofmt · vet 깨끗, `check_analysis.py` 첫 실행 rc 1(`base-commit.txt` 없음) → 문서화된 base `d645ccde4` 로 기록 뒤 rc 0(required 0, 「evidence complete or diff-proven exempt」), strict valid, 생산 Go diff 빈 출력.

## 4. 리뷰 · 종결

- [x] 4.1 gstack review → 처분, `review.md`(「Function Logic Map: not-applicable」 표지 포함). 변이 원장 · 다중 적대 리뷰 `not-applicable — 시험 전용, 게이트 판정 불변`. — Testing · Maintainability NO FINDINGS, 적대 패스 Low 6: 수용 · 고침 3(A1 전제 단언 · A3 부분 kill 판정 · A4 finally), 잔여 3(A2 ctx 조건부 · WaitGroup 밖 호출 미커버, A5 git 영어 문구 의존, A6 2 s 기한), 생산 제안 0. Codex 외부 패스는 4.3.
- [x] 4.2 Manager 독립 검증(독립 변이 · 반복 실행). — 대상 `addfd409d`. 독립 변이 8(`analysis/harness/manager_mutate.py`, 사본 · 메모리 상한 · 대조군 앞뒤 50/50): CAUGHT 7(g1 호출 없이 계수 · g2 한 토픽 둘 + 다른 토픽 0 · g3 한 토픽만 여분 · g5 ctx 조건부 여분 200/200 · g6 WaitGroup 밖 여분 200/200 · g7 큐 이중 삽입 200/200 · g8 호출 앞 여분) · SURVIVED 1(g4 두 토픽 맞바꿈 — 패키지 전체도 통과, 생산 `Detector.Refresh` 가 토픽 인자를 버리므로 잔여). 반복: `-count=200` 200/0 · `-race -count=50` 50/0 DATA RACE 0 · 패키지 둘 ok · 생산 Go diff 0. `review.md` 「4.2」, 원문 `analysis/manager-mutation.out.txt` · `manager-repeat.out.txt`.
- [x] 4.3 외부 리뷰 1회(Codex, **archive 전**) → 처분을 `review.md` 에. — 2026-12-09 07:34 KST, 대상 `a5597cc8d`, 읽기 전용 · 파일 다섯 · rc 0 · 84초. 지적 5(Medium 2 · Low 3) 전부 잔여 · 기록: X1 토픽 배선 맞바꿈(= 4.2 g4), X2 cancel 이 남은 큐를 버림(g9 를 더해 실측 CAUGHT 0/200, 구조상 비결정은 맞음), X3 로그 종료 신호 · X4 2초 기한 · X5 실패 경로 join. 병합을 막는 것 0, 시험 · 생산 변경 0. 원문 `analysis/review/`.
- [x] 4.4 종결(사용자 승인 범위): 완료 게이트 → archive(`--skip-specs`) → Story 경로 · PM sync → push.
  — 종결 준비(2026-12-09): origin/main `d645ccde4` 기준 0 뒤(`git fetch origin` 뒤 `rev-list --count HEAD..origin/main` = 0) · ⑤ required 0(`check_analysis.py` rc 0, 「evidence complete or diff-proven exempt」) · 착지 기록 불가(`--record-landing` rc 1, 「no landing recorded — no `revision: current` evidence pins a landing for this change」 — 고정 번들 0, a235 · a236 · a237 선례와 같음). 게이트 ② 가 이 줄도 세므로 여기서 체크(a237 4.3 선례) — 게이트 · archive · push 결과는 이 체크 뒤 커밋에 기록. CI 없음(워크플로는 의도적으로 꺼져 있음).
  — 결과: 게이트 r1 `GATE_RC=0`(HEAD `fbdcbfa67`, 11단계 전부 OK, 재실행 없음 — `review.md` 「완료 게이트」) → `openspec archive … --skip-specs -y` rc 0(`openspec/specs/` 변경 0) → Story 경로 archive 로 · PM `--check` rc 0 · `openspec validate --all` 52 passed · 0 failed(strict 4/52, advisory). 하네스 둘(`copy_harness.py` · `manager_mutate.py`)은 `__file__` → `git rev-parse --show-toplevel` 로 원본을 유도 — 새 경로에서 실제 재실행은 안 함.

main 병합은 archive 뒤 Manager 가 한다(직전에 「새로 시작한 작업 있나」 확인) — 게이트 밖이라 체크박스 없이 적음. CI 없음(워크플로는 의도적으로 꺼져 있음).
